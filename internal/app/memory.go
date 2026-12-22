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
		a.lastTreeTrimAt = time.Now()
		a.memTrimMu.Unlock()
		winui.TrimAppProcessTree()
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
	a.memTrimMu.Unlock()
}

// NotifyWindowVisible informs backend services (TelemetryHub and HealthService)
// whether the main window is currently visible so background loops can throttle.
func (a *App) NotifyWindowVisible(visible bool) {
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
func (a *App) ReleaseModuleMemory(viewKeys []string, reason string) {
	isClose := reason == "close"
	for _, raw := range viewKeys {
		k := strings.TrimSpace(raw)
		switch {
		case k == "system-gpu":
			if isClose && a.gpu != nil {
				a.gpu.ClearMonitorArchive()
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
		}
	}
	a.TriggerMemoryTrim(false)
	a.scheduleProcessTreeTrim()
}

// TriggerMemoryTrim releases idle HTTP connections, shrinks SQLite caches, and
// returns unused Go heap pages to the OS. When deep=true (tray hibernation), it
// also gently trims the Go process working set on Windows.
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
	if deep {
		a.memTrimMu.Lock()
		a.lastTreeTrimAt = time.Now()
		a.memTrimMu.Unlock()
		winui.TrimAppProcessTree()
	} else {
		winui.TrimProcessWorkingSet()
	}
}
