package app

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"net"
	"net/http"
	"runtime"
	"strings"
	"time"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/bailicode/baili-desk/internal/winui"
)

const (
	recycleFallbackDelay = 1500 * time.Millisecond
	recycleReloadDelay   = 150 * time.Millisecond
	recycleSleepTrimWait = 1200 * time.Millisecond
	trayHideFallbackWait = 30 * time.Second
	sleepWakePollDefault = 300 * time.Millisecond
)

// WakeActions carries tray-originated actions queued while the WebView2 renderer
// was parked on the cross-origin /__sleep page.
type WakeActions struct {
	NavigateView string `json:"navigateView"`
	Theme        string `json:"theme"`
}

func (a *App) ensureRecycleServer() (string, error) {
	a.recycleMu.Lock()
	defer a.recycleMu.Unlock()
	if a.recycleServer != nil && a.recycleURLBase != "" && a.recycleToken != "" {
		return a.recycleURLBase, nil
	}
	var tok [16]byte
	if _, err := rand.Read(tok[:]); err != nil {
		return "", err
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	a.recycleToken = hex.EncodeToString(tok[:])
	a.recycleURLBase = "http://" + ln.Addr().String()

	mux := http.NewServeMux()
	mux.HandleFunc("/__sleep", a.handleRecycleSleep)
	srv := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 3 * time.Second,
		WriteTimeout:      3 * time.Second,
		IdleTimeout:       10 * time.Second,
	}
	a.recycleServer = srv
	go func() {
		_ = srv.Serve(ln)
	}()
	return a.recycleURLBase, nil
}

func recycleThemeBG(theme string) string {
	if strings.EqualFold(strings.TrimSpace(theme), "light") {
		return "#f8fafc"
	}
	return "#0f172a"
}

func (a *App) handleRecycleSleep(w http.ResponseWriter, r *http.Request) {
	a.recycleMu.Lock()
	expected := a.recycleToken
	a.recycleMu.Unlock()
	got := r.URL.Query().Get("t")
	if expected == "" || len(got) != len(expected) || subtle.ConstantTimeCompare([]byte(got), []byte(expected)) != 1 {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}

	bg := recycleThemeBG(r.URL.Query().Get("theme"))
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'")
	_, _ = fmt.Fprintf(w, "<!doctype html><html><head><meta charset=\"utf-8\"><style>html,body{margin:0;height:100%%;background:%s}</style></head><body></body></html>", bg)
	if fl, ok := w.(http.Flusher); ok {
		fl.Flush()
	}

	if r.URL.Query().Get("m") == "reset" {
		a.recycleMu.Lock()
		if a.recycleResetFallback != nil {
			a.recycleResetFallback.Stop()
			a.recycleResetFallback = nil
		}
		a.recycleMu.Unlock()

		// Wait briefly so Chromium finishes tearing down the old Renderer PID
		// before reloading back into the Wails app origin.
		time.AfterFunc(recycleReloadDelay, func() {
			if a.recycleReloadFn != nil {
				if a.webviewSleeping.CompareAndSwap(true, false) {
					a.recycleReloadFn()
				}
				return
			}
			ctx := a.wailsCtx()
			if ctx == nil {
				return
			}
			if a.webviewSleeping.CompareAndSwap(true, false) {
				wailsruntime.WindowReloadApp(ctx)
			}
		})
	}
}

func (a *App) stopSleepWakeWatcher() {
	a.recycleMu.Lock()
	ch := a.sleepWatchStop
	a.sleepWatchStop = nil
	a.recycleMu.Unlock()
	if ch != nil {
		close(ch)
	}
}

// startSleepWakeWatcher polls main-window visibility ONLY while parked on the
// cross-origin /__sleep page (zero JS, no visibilitychange listener) so external
// Win32 restores (e.g. double-clicking BailiDesk.exe -> singleinstance -> ShowWindow)
// automatically reload the Dashboard instead of showing a blank page.
func (a *App) startSleepWakeWatcher() {
	a.stopSleepWakeWatcher()
	stopCh := make(chan struct{})
	interval := a.sleepWatchInterval
	if interval <= 0 {
		interval = sleepWakePollDefault
	}
	capture := a.captureWinStateFn
	if capture == nil {
		capture = winui.CaptureMainWindowState
	}
	a.recycleMu.Lock()
	a.sleepWatchStop = stopCh
	a.recycleMu.Unlock()

	rootCtx := a.rootContext()
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-stopCh:
				return
			case <-rootCtx.Done():
				return
			case <-ticker.C:
				if !a.webviewSleeping.Load() {
					return
				}
				if st := capture(); st.Valid && st.Visible && !st.Iconic {
					a.WakeWebView("", "")
					a.NotifyWindowVisible(true)
					return
				}
			}
		}
	}()
}

func (a *App) stopRecycleServer() {
	a.stopSleepWakeWatcher()
	a.recycleMu.Lock()
	if a.recycleResetFallback != nil {
		a.recycleResetFallback.Stop()
		a.recycleResetFallback = nil
	}
	srv := a.recycleServer
	a.recycleServer = nil
	a.recycleURLBase = ""
	a.recycleMu.Unlock()
	if srv != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		_ = srv.Shutdown(ctx)
		cancel()
	}
}

// RecycleRenderer triggers a Windows-only cross-origin navigation to /__sleep
// so Chromium Site Isolation destroys the bloated Renderer PID.
//   - mode "reset": bounces straight back via WindowReloadApp (~350ms, theme-matched).
//   - mode "sleep": parks on /__sleep while hidden in tray until WakeWebView() runs.
func (a *App) RecycleRenderer(mode string, theme string) bool {
	if runtime.GOOS != "windows" {
		return false
	}
	if mode != "reset" && mode != "sleep" {
		return false
	}
	if a.IsHealthLockActive() {
		return false
	}
	if mode == "sleep" && a.isWindowVisible() {
		return false
	}
	ctx := a.wailsCtx()
	if ctx == nil {
		return false
	}
	base, err := a.ensureRecycleServer()
	if err != nil {
		a.log.Warn().Err(err).Msg("启动渲染进程回收端点失败")
		return false
	}
	a.recycleMu.Lock()
	tok := a.recycleToken
	if a.recycleResetFallback != nil {
		a.recycleResetFallback.Stop()
		a.recycleResetFallback = nil
	}
	a.recycleMu.Unlock()

	normalizedTheme := "dark"
	if strings.EqualFold(strings.TrimSpace(theme), "light") {
		normalizedTheme = "light"
	}
	targetURL := fmt.Sprintf("%s/__sleep?t=%s&m=%s&theme=%s", base, tok, mode, normalizedTheme)

	a.webviewSleeping.Store(true)
	if a.recycleExecJSFn != nil {
		a.recycleExecJSFn(fmt.Sprintf("window.location.replace(%q)", targetURL))
	} else {
		wailsruntime.WindowExecJS(ctx, fmt.Sprintf("window.location.replace(%q)", targetURL))
	}

	if mode == "reset" {
		a.recycleMu.Lock()
		a.recycleResetFallback = time.AfterFunc(recycleFallbackDelay, func() {
			if a.webviewSleeping.CompareAndSwap(true, false) {
				if a.recycleReloadFn != nil {
					a.recycleReloadFn()
				} else if wctx := a.wailsCtx(); wctx != nil {
					wailsruntime.WindowReloadApp(wctx)
				}
			}
		})
		a.recycleMu.Unlock()
	} else {
		a.startSleepWakeWatcher()
		time.AfterFunc(recycleSleepTrimWait, func() {
			if !a.isWindowVisible() {
				a.TriggerMemoryTrim(true)
			}
		})
	}
	return true
}

// SetTraySleepState syncs the frontend safety guards (no unsaved note draft,
// no dirty tabs, no playing audio, no active health lock) and resolved theme
// to Go so NotifyWindowVisible(false) can trigger /__sleep reliably even when
// Wails v2 WindowHide() skips WebView2 visibilitychange.
func (a *App) SetTraySleepState(eligible bool, theme string) {
	a.traySleepEligible.Store(eligible)
	normalized := "dark"
	if strings.EqualFold(strings.TrimSpace(theme), "light") {
		normalized = "light"
	}
	a.recycleMu.Lock()
	a.traySleepTheme = normalized
	a.recycleMu.Unlock()
}

func (a *App) getTraySleepTheme() string {
	a.recycleMu.Lock()
	t := a.traySleepTheme
	a.recycleMu.Unlock()
	if t == "light" {
		return "light"
	}
	return "dark"
}

// IsWebViewSleeping reports whether the renderer is parked on the cross-origin
// /__sleep page or mid-reset.
func (a *App) IsWebViewSleeping() bool {
	return a.webviewSleeping.Load()
}

// WakeWebView wakes a sleeping WebView2 renderer (reloading the app origin) and
// queues any tray-originated navigation/theme actions so they are never dropped.
// If the renderer is already awake, queued actions are emitted immediately.
func (a *App) WakeWebView(pendingView string, pendingTheme string) {
	a.pendingWakeMu.Lock()
	if strings.TrimSpace(pendingView) != "" {
		a.pendingWakeView = strings.TrimSpace(pendingView)
	}
	if strings.TrimSpace(pendingTheme) != "" {
		a.pendingWakeTheme = strings.TrimSpace(pendingTheme)
	}
	a.pendingWakeMu.Unlock()

	if a.webviewSleeping.CompareAndSwap(true, false) {
		a.stopSleepWakeWatcher()
		a.recycleMu.Lock()
		if a.recycleResetFallback != nil {
			a.recycleResetFallback.Stop()
			a.recycleResetFallback = nil
		}
		a.recycleMu.Unlock()

		if a.recycleReloadFn != nil {
			a.recycleReloadFn()
			return
		}
		if ctx := a.wailsCtx(); ctx != nil {
			wailsruntime.WindowReloadApp(ctx)
		}
		return
	}

	// Renderer is already active: drain and emit immediately.
	acts := a.ConsumePendingWakeActions()
	ctx := a.wailsCtx()
	if ctx == nil {
		return
	}
	if acts.Theme != "" {
		wailsruntime.EventsEmit(ctx, "tray:theme", acts.Theme)
	}
	if acts.NavigateView != "" {
		wailsruntime.EventsEmit(ctx, "tray:navigate", acts.NavigateView)
	}
}

// QueueThemeWhileSleeping records a theme change triggered from the tray while
// the WebView2 renderer is sleeping without waking or reloading the hidden window.
func (a *App) QueueThemeWhileSleeping(theme string) {
	theme = strings.TrimSpace(theme)
	if theme == "" {
		return
	}
	if a.webviewSleeping.Load() {
		a.pendingWakeMu.Lock()
		a.pendingWakeTheme = theme
		a.pendingWakeMu.Unlock()
		return
	}
	if ctx := a.wailsCtx(); ctx != nil {
		wailsruntime.EventsEmit(ctx, "tray:theme", theme)
	}
}

// ConsumePendingWakeActions confirms the frontend is live and returns any tray
// actions queued while the renderer was sleeping/restarting.
func (a *App) ConsumePendingWakeActions() WakeActions {
	a.webviewSleeping.Store(false)
	a.stopSleepWakeWatcher()
	a.pendingWakeMu.Lock()
	defer a.pendingWakeMu.Unlock()
	acts := WakeActions{
		NavigateView: a.pendingWakeView,
		Theme:        a.pendingWakeTheme,
	}
	a.pendingWakeView = ""
	a.pendingWakeTheme = ""
	return acts
}

// safeEmit suppresses non-critical EventsEmit calls while the renderer is parked
// on /__sleep (which has no window.wails runtime).
func (a *App) safeEmit(event string, data ...interface{}) {
	if a.webviewSleeping.Load() {
		return
	}
	ctx := a.wailsCtx()
	if ctx == nil {
		return
	}
	wailsruntime.EventsEmit(ctx, event, data...)
}
