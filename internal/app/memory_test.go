package app

import (
	"sync/atomic"
	"testing"
	"time"
)

func TestMemoryTrimSkipsWorkingSetEvictionWhileVisible(t *testing.T) {
	var selfTrims, treeTrims atomic.Int32
	a := &App{
		trimSelfFn: func() { selfTrims.Add(1) },
		trimTreeFn: func() int { treeTrims.Add(1); return 1 },
	}
	defer a.stopMemoryTimers()

	// Default / visible window: never evict OS working set on tab close or deep trim.
	a.NotifyWindowVisible(true)
	a.ReleaseModuleMemory([]string{"ainews-feed"}, "close")
	a.TriggerMemoryTrim(true)
	if selfTrims.Load() != 0 || treeTrims.Load() != 0 {
		t.Fatalf("前台可见时不应清空工作集: self=%d tree=%d", selfTrims.Load(), treeTrims.Load())
	}

	// Hidden in tray: deep trim executes working-set tree trim.
	a.NotifyWindowVisible(false)
	a.memTrimMu.Lock()
	a.lastDeepTrimAt = time.Time{}
	a.lastTrimAt = time.Time{}
	a.memTrimMu.Unlock()
	a.TriggerMemoryTrim(true)
	if treeTrims.Load() != 1 {
		t.Fatalf("托盘隐藏态 deep trim 应执行进程树工作集回收，实际 %d", treeTrims.Load())
	}
}

func TestScheduledTreeTrimAbortsWhenWindowRestored(t *testing.T) {
	var treeTrims atomic.Int32
	a := &App{
		trimTreeFn: func() int { treeTrims.Add(1); return 1 },
	}
	defer a.stopMemoryTimers()

	a.NotifyWindowVisible(false)
	a.scheduleProcessTreeTrim()
	// Restore window before the 1.5s delay fires.
	a.NotifyWindowVisible(true)
	time.Sleep(memTreeTrimDelay + 150*time.Millisecond)

	if treeTrims.Load() != 0 {
		t.Fatalf("窗口在延迟期间恢复可见后应取消进程树回收，实际执行了 %d 次", treeTrims.Load())
	}
}
