package app

import (
	"runtime"
	"runtime/debug"
	"strings"
	"time"

	"github.com/bailicode/baili-desk/internal/httpx"
	"github.com/bailicode/baili-desk/internal/telemetry"
	"github.com/bailicode/baili-desk/internal/winui"
)

const (
	memTrimMinInterval     = 15 * time.Second
	memDeepTrimMinInterval = 20 * time.Second
	memTreeTrimMinInterval = 15 * time.Second
	memTreeTrimDelay       = 1500 * time.Millisecond
	memStartupTrimDelay    = 20 * time.Second
)

func (a *App) currentActiveView() string {
	a.activeViewMu.RLock()
	defer a.activeViewMu.RUnlock()
	return a.activeView
}

func (a *App) isWindowVisible() bool {
	a.activeViewMu.RLock()
	defer a.activeViewMu.RUnlock()
	if !a.windowVisibleSet {
		return true
	}
	return a.windowVisible
}

func (a *App) setWindowVisibleState(visible bool) {
	a.activeViewMu.Lock()
	a.windowVisible = visible
	a.windowVisibleSet = true
	a.activeViewMu.Unlock()
}

func (a *App) runTrimSelf() {
	if a.trimSelfFn != nil {
		a.trimSelfFn()
		return
	}
	winui.TrimProcessWorkingSet()
}

func (a *App) runTrimTree() {
	if a.trimTreeFn != nil {
		_ = a.trimTreeFn()
		return
	}
	winui.TrimAppProcessTree()
}

func (a *App) scheduleStartupMemoryTrim() {
	a.memTrimMu.Lock()
	defer a.memTrimMu.Unlock()
	if a.startupTrimTimer != nil {
		a.startupTrimTimer.Stop()
	}
	a.startupTrimTimer = time.AfterFunc(memStartupTrimDelay, func() {
		a.memTrimMu.Lock()
		a.startupTrimTimer = nil
		a.memTrimMu.Unlock()
		if a.ts != nil && !strings.HasPrefix(a.currentActiveView(), "trend-") {
			a.ts.ReleaseSnapshot()
		}
		a.TriggerMemoryTrim(true)
	})
}

func (a *App) scheduleProcessTreeTrim() {
	if a.isWindowVisible() {
		return
	}
	now := time.Now()
	a.memTrimMu.Lock()
	if a.treeTrimTimer != nil {
		a.memTrimMu.Unlock()
		return
	}
	if !a.lastTreeTrimAt.IsZero() && now.Sub(a.lastTreeTrimAt) < memTreeTrimMinInterval {
		a.memTrimMu.Unlock()
		return
	}
	a.treeTrimTimer = time.AfterFunc(memTreeTrimDelay, func() {
		a.memTrimMu.Lock()
		a.treeTrimTimer = nil
		a.memTrimMu.Unlock()
		// Re-check visibility when the delayed timer fires so restoring the
		// window aborts working-set eviction and avoids foreground page-fault jank.
		if a.isWindowVisible() {
			return
		}
		a.memTrimMu.Lock()
		a.lastTreeTrimAt = time.Now()
		a.memTrimMu.Unlock()
		a.runTrimTree()
	})
	a.memTrimMu.Unlock()
}

func (a *App) stopMemoryTimers() {
	a.memTrimMu.Lock()
	if a.startupTrimTimer != nil {
		a.startupTrimTimer.Stop()
		a.startupTrimTimer = nil
	}
	if a.treeTrimTimer != nil {
		a.treeTrimTimer.Stop()
		a.treeTrimTimer = nil
	}
	if a.hideTrimTimer != nil {
		a.hideTrimTimer.Stop()
		a.hideTrimTimer = nil
	}
	a.memTrimMu.Unlock()
}

// NotifyWindowVisible informs backend services (TelemetryHub and HealthService)
// whether the main window is currently visible so background loops can throttle.
// When hidden in tray, it also arms a Go-side fallback trim timer in case the
// renderer visibilitychange callback is delayed or missed.
func (a *App) NotifyWindowVisible(visible bool) {
	a.setWindowVisibleState(visible)
	a.memTrimMu.Lock()
	if visible {
		if a.hideTrimTimer != nil {
			a.hideTrimTimer.Stop()
			a.hideTrimTimer = nil
		}
		a.stopSleepWakeWatcher()
	} else if a.hideTrimTimer == nil {
		a.hideTrimTimer = time.AfterFunc(trayHideFallbackWait, func() {
			a.memTrimMu.Lock()
			a.hideTrimTimer = nil
			a.memTrimMu.Unlock()
			if a.isWindowVisible() {
				return
			}
			// Wails v2 WindowHide() calls Win32 SW_HIDE without PutIsVisible(false),
			// so WebView2 visibilitychange never fires. Drive /__sleep from Go once
			// frontend guards report tray-sleep eligibility.
			if a.traySleepEligible.Load() && !a.IsHealthLockActive() {
				if a.RecycleRenderer("sleep", a.getTraySleepTheme()) {
					return
				}
			}
			a.TriggerMemoryTrim(true)
		})
	}
	a.memTrimMu.Unlock()
	if a.telemetryHub != nil {
		a.telemetryHub.SetWindowVisible(visible)
	}
	if a.healthSvc != nil {
		a.healthSvc.SetWindowVisible(visible)
	}
}

// SetActiveView informs the Go backend which tab view is active and whether the
// main window is visible. Used to gate GPU/process/traffic detail sampling and
// suppress idle IPC broadcasts while hidden in tray.
func (a *App) SetActiveView(viewKey string, windowVisible bool) {
	trimmed := strings.TrimSpace(viewKey)
	a.activeViewMu.Lock()
	a.activeView = trimmed
	a.windowVisible = windowVisible
	a.windowVisibleSet = true
	a.activeViewMu.Unlock()

	if a.telemetryHub != nil {
		var detailMask telemetry.Cap
		switch trimmed {
		case "system-gpu":
			detailMask = telemetry.CapGPUDetail
		case "system-processes":
			detailMask = telemetry.CapProcDetail
		case "system-traffic":
			detailMask = telemetry.CapTrafficDetail
		}
		a.telemetryHub.ReplaceCaps(
			telemetry.CapGPUDetail|telemetry.CapProcDetail|telemetry.CapTrafficDetail,
			detailMask,
		)
		a.telemetryHub.SetWindowVisible(windowVisible)
	}
	if a.healthSvc != nil {
		a.healthSvc.SetWindowVisible(windowVisible)
	}
}

// ReleaseModuleMemory releases backend caches or inactive monitor archives when
// frontend tabs are closed ("close") or hibernated ("hibernate").
// Working-set eviction is strictly deferred until the window is hidden in tray.
func (a *App) ReleaseModuleMemory(viewKeys []string, reason string) {
	isClose := reason == "close"
	for _, raw := range viewKeys {
		k := strings.TrimSpace(raw)
		switch {
		case k == "system-gpu":
			if isClose && a.gpu != nil {
				a.gpu.ClearMonitorArchive()
				a.gpu.ReleaseSensors()
				if a.telemetryHub != nil {
					a.telemetryHub.SetCap(telemetry.CapGPUMonitor, false)
				}
			}
		case k == "system-processes":
			if isClose && a.procs != nil {
				a.procs.ClearMonitorHistory()
				if a.telemetryHub != nil {
					a.telemetryHub.SetCap(telemetry.CapProcMonitor, false)
				}
			}
		case k == "system-ports":
			if isClose && a.ports != nil {
				a.ports.ClearCache()
			}
		case k == "system-traffic":
			if a.traffic != nil {
				a.traffic.TrimInactiveHistory()
			}
		case strings.HasPrefix(k, "ainews-"):
			if a.aiNews != nil {
				a.aiNews.ClearMemCache()
			}
		case k == "invest-market":
			if a.stockMarket != nil {
				a.stockMarket.ClearMemCache()
			}
		case k == "trend-all-inactive":
			if a.ts != nil {
				a.ts.ReleaseSnapshot()
			}
			a.dashTrendMu.Lock()
			a.dashTrendValid = false
			a.dashTrendCache = DashboardTrend{}
			a.dashTrendMu.Unlock()
		case k == "music-all-inactive":
			if isClose {
				a.closeIdleMusicStreamProxy()
			}
		}
	}
	if a.isWindowVisible() {
		// Foreground tab close/hibernate: drop idle sockets, shrink SQLite pool,
		// and return Go heap slack (<2ms) without emptying active WebView2 working sets.
		httpx.CloseIdleConnections()
		if a.store != nil {
			a.store.ShrinkMemory()
		}
		now := time.Now()
		runGC := false
		a.memTrimMu.Lock()
		if a.lastTrimAt.IsZero() || now.Sub(a.lastTrimAt) >= memTrimMinInterval {
			a.lastTrimAt = now
			runGC = true
		}
		a.memTrimMu.Unlock()
		if runGC {
			runtime.GC()
			debug.FreeOSMemory()
		}
		return
	}
	a.TriggerMemoryTrim(false)
	a.scheduleProcessTreeTrim()
}

// TriggerMemoryTrim releases idle HTTP connections, shrinks SQLite caches,
// frees Go heap slack, and (only while hidden in tray) trims OS working sets.
func (a *App) TriggerMemoryTrim(deep bool) {
	now := time.Now()
	a.memTrimMu.Lock()
	if deep {
		if !a.lastDeepTrimAt.IsZero() && now.Sub(a.lastDeepTrimAt) < memDeepTrimMinInterval {
			a.memTrimMu.Unlock()
			return
		}
		a.lastDeepTrimAt = now
		a.lastTrimAt = now
	} else {
		if !a.lastTrimAt.IsZero() && now.Sub(a.lastTrimAt) < memTrimMinInterval {
			a.memTrimMu.Unlock()
			return
		}
		a.lastTrimAt = now
	}
	a.memTrimMu.Unlock()

	httpx.CloseIdleConnections()
	if a.store != nil {
		a.store.ShrinkMemory()
	}
	if a.traffic != nil {
		a.traffic.TrimInactiveHistory()
	}
	runtime.GC()
	debug.FreeOSMemory()
	if a.isWindowVisible() {
		return
	}
	if deep {
		a.memTrimMu.Lock()
		a.lastTreeTrimAt = time.Now()
		a.memTrimMu.Unlock()
		a.runTrimTree()
	} else {
		a.runTrimSelf()
	}
}
