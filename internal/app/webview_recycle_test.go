package app

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bailicode/baili-desk/internal/winui"
)

func TestHandleRecycleSleepAuthHeadersAndThemeAllowlist(t *testing.T) {
	a := &App{recycleToken: "secret-token-123"}

	// Missing/wrong token must be rejected with 403.
	reqBad := httptest.NewRequest(http.MethodGet, "/__sleep?t=wrong&theme=light", nil)
	recBad := httptest.NewRecorder()
	a.handleRecycleSleep(recBad, reqBad)
	if recBad.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for invalid token, got %d", recBad.Code)
	}

	// Valid token with light theme.
	reqLight := httptest.NewRequest(http.MethodGet, "/__sleep?t=secret-token-123&theme=light", nil)
	recLight := httptest.NewRecorder()
	a.handleRecycleSleep(recLight, reqLight)
	if recLight.Code != http.StatusOK {
		t.Fatalf("expected 200 for valid token, got %d", recLight.Code)
	}
	if csp := recLight.Header().Get("Content-Security-Policy"); !strings.Contains(csp, "default-src 'none'") {
		t.Fatalf("unexpected CSP header: %q", csp)
	}
	if !strings.Contains(recLight.Body.String(), "#f8fafc") {
		t.Fatalf("expected light background #f8fafc, got %q", recLight.Body.String())
	}

	// Malicious theme value must fall back strictly to dark #0f172a (no CSS injection).
	reqInject := httptest.NewRequest(http.MethodGet, "/__sleep?t=secret-token-123&theme=red%3Bbackground-image%3Aurl(x)", nil)
	recInject := httptest.NewRecorder()
	a.handleRecycleSleep(recInject, reqInject)
	if recInject.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recInject.Code)
	}
	body := recInject.Body.String()
	if !strings.Contains(body, "#0f172a") || strings.Contains(body, "url(") {
		t.Fatalf("theme allowlist failed: %q", body)
	}
}

func TestWakeWebViewQueueAndConsume(t *testing.T) {
	reloaded := 0
	a := &App{
		recycleReloadFn: func() { reloaded++ },
	}
	a.webviewSleeping.Store(true)

	a.QueueThemeWhileSleeping("light")
	if reloaded != 0 {
		t.Fatal("QueueThemeWhileSleeping must not reload/wake the hidden window")
	}

	a.WakeWebView("todo", "")
	if reloaded != 1 {
		t.Fatalf("expected 1 reload when waking sleeping webview, got %d", reloaded)
	}
	if a.IsWebViewSleeping() {
		t.Fatal("expected IsWebViewSleeping() to be false after WakeWebView")
	}

	acts := a.ConsumePendingWakeActions()
	if acts.NavigateView != "todo" || acts.Theme != "light" {
		t.Fatalf("unexpected pending wake actions: %+v", acts)
	}

	// Second consume must be empty (one-shot drain).
	acts2 := a.ConsumePendingWakeActions()
	if acts2.NavigateView != "" || acts2.Theme != "" {
		t.Fatalf("expected empty wake actions after drain, got %+v", acts2)
	}
}

func TestRecycleRendererRejectsInvalidOrUnsafeModes(t *testing.T) {
	a := &App{}
	a.setWindowVisibleState(true)
	if a.RecycleRenderer("sleep", "dark") {
		t.Fatal("sleep recycle must be rejected when window is visible")
	}
	if a.RecycleRenderer("unknown", "dark") {
		t.Fatal("invalid recycle mode must be rejected")
	}
}

func TestSleepWakeWatcherDetectsExternalShowWindow(t *testing.T) {
	var externalVisible atomic.Bool
	var reloaded atomic.Int32
	done := make(chan struct{}, 1)

	a := &App{
		sleepWatchInterval: 15 * time.Millisecond,
		captureWinStateFn: func() winui.MainWindowSnapshot {
			return winui.MainWindowSnapshot{
				Valid:   true,
				Visible: externalVisible.Load(),
				Iconic:  false,
			}
		},
		recycleReloadFn: func() {
			reloaded.Add(1)
			select {
			case done <- struct{}{}:
			default:
			}
		},
	}
	defer a.stopSleepWakeWatcher()
	defer a.stopMemoryTimers()

	a.setWindowVisibleState(false)
	a.webviewSleeping.Store(true)
	a.startSleepWakeWatcher()

	time.Sleep(45 * time.Millisecond)
	if reloaded.Load() != 0 {
		t.Fatal("watcher must not wake while window remains hidden")
	}

	// Simulate external single-instance ShowWindow(SW_RESTORE).
	externalVisible.Store(true)
	select {
	case <-done:
	case <-time.After(1 * time.Second):
		t.Fatal("watcher failed to wake sleeping webview after window became visible")
	}
	if reloaded.Load() != 1 {
		t.Fatalf("expected exactly 1 reload, got %d", reloaded.Load())
	}
	if a.IsWebViewSleeping() {
		t.Fatal("expected IsWebViewSleeping() == false after external wake")
	}
	time.Sleep(30 * time.Millisecond)
	if !a.isWindowVisible() {
		t.Fatal("expected isWindowVisible() == true after external wake")
	}
}

func TestSetTraySleepStateFailClosedAndAllowed(t *testing.T) {
	a := &App{}
	if a.traySleepEligible.Load() {
		t.Fatal("traySleepEligible must default to false (fail-closed)")
	}
	if got := a.getTraySleepTheme(); got != "dark" {
		t.Fatalf("expected default theme dark, got %q", got)
	}
	a.SetTraySleepState(true, "light")
	if !a.traySleepEligible.Load() {
		t.Fatal("expected traySleepEligible to become true")
	}
	if got := a.getTraySleepTheme(); got != "light" {
		t.Fatalf("expected theme light, got %q", got)
	}
	a.SetTraySleepState(false, "invalid-value")
	if a.traySleepEligible.Load() {
		t.Fatal("expected traySleepEligible to return to false")
	}
	if got := a.getTraySleepTheme(); got != "dark" {
		t.Fatalf("expected sanitized fallback theme dark, got %q", got)
	}
}
