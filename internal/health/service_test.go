package health

import (
	"testing"
	"time"

	"github.com/rs/zerolog"
)

func TestHealthServiceCachedStatsAndHiddenTickSuppression(t *testing.T) {
	now := time.Date(2026, 12, 22, 10, 0, 0, 0, time.Local)
	svc, err := newService(nil, newDefaultPlatform(zerolog.Nop()), zerolog.Nop(), func() time.Time { return now })
	if err != nil {
		t.Fatalf("newService failed: %v", err)
	}
	defer func() { _ = svc.Close() }()

	var ticks, states int
	svc.SetHooks(EventHooks{
		OnTick:        func(TickDelta) { ticks++ },
		OnStateUpdate: func(Snapshot) { states++ },
	})

	// Prime cache with an initial snapshot (1 load).
	_ = svc.Snapshot()
	svc.mu.Lock()
	initialLoads := svc.statsLoads
	svc.mu.Unlock()
	if initialLoads != 1 {
		t.Fatalf("expected 1 initial stats load, got %d", initialLoads)
	}

	// 10 consecutive 1s ticks must emit compact ticks without reloading SQLite stats.
	for i := 0; i < 10; i++ {
		now = now.Add(time.Second)
		svc.StepOnce()
	}
	svc.mu.Lock()
	afterTickLoads := svc.statsLoads
	svc.mu.Unlock()
	if afterTickLoads != initialLoads {
		t.Fatalf("expected 0 stats reloads across plain 1s ticks, got %d -> %d", initialLoads, afterTickLoads)
	}
	if ticks != 10 {
		t.Fatalf("expected 10 compact ticks, got %d", ticks)
	}

	// Hiding window without an active lock suppresses OnTick IPC emissions.
	svc.SetWindowVisible(false)
	prevTicks := ticks
	for i := 0; i < 5; i++ {
		now = now.Add(time.Second)
		svc.StepOnce()
	}
	if ticks != prevTicks {
		t.Fatalf("expected hidden window to suppress OnTick, got %d -> %d", prevTicks, ticks)
	}

	// Restoring window emits one fresh full state snapshot.
	prevStates := states
	svc.SetWindowVisible(true)
	if states != prevStates+1 {
		t.Fatalf("expected window restore to emit OnStateUpdate, got %d -> %d", prevStates, states)
	}
}
