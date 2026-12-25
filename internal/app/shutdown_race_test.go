package app

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/rs/zerolog"

	"github.com/bailicode/baili-desk/internal/config"
	"github.com/bailicode/baili-desk/internal/modules"
	"github.com/bailicode/baili-desk/internal/store"
)

func TestShutdownCancelsBlockingBackgroundWorkQuickly(t *testing.T) {
	started := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		<-r.Context().Done()
	}))
	defer srv.Close()

	appCtx, appCancel := context.WithCancel(context.Background())
	a := &App{
		cfg:       config.Default(),
		log:       zerolog.Nop(),
		appCtx:    appCtx,
		appCancel: appCancel,
	}
	a.goBackground(func(ctx context.Context) {
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL, nil)
		_, _ = srv.Client().Do(req)
	})

	<-started
	done := make(chan struct{})
	go func() {
		a.Shutdown(context.Background())
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(1 * time.Second):
		t.Fatal("Shutdown blocked longer than 1s on cancellable background HTTP call")
	}
}

func TestConcurrentSettingsDashboardAndTimersNoRace(t *testing.T) {
	dir := t.TempDir()
	st, err := store.Open(filepath.Join(dir, "wb.db"), store.DefaultKeyProvider)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	cfg := config.Default()
	cfg.ConfigFilePath = filepath.Join(dir, "config.yaml")
	appCtx, appCancel := context.WithCancel(context.Background())
	a := &App{
		cfg:       cfg,
		store:     st,
		log:       zerolog.Nop(),
		modules:   modules.Default(),
		appCtx:    appCtx,
		appCancel: appCancel,
	}

	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < 10; j++ {
				_ = a.GetDashboard()
				s := a.GetSettings()
				s.AutoRefreshMinutes = (id + j) % 3
				_ = a.SaveSettings(s)
				a.startAutoRefresh()
				a.stopAutoRefresh()
			}
		}(i)
	}
	wg.Wait()
	a.Shutdown(context.Background())
}
