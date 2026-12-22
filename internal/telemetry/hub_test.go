package telemetry

import (
	"sync/atomic"
	"testing"
	"time"
)

func TestHubAdaptiveIntervals(t *testing.T) {
	h := New(Options{
		DetailInterval: time.Second,
		NormalInterval: 2 * time.Second,
		HiddenInterval: 4 * time.Second,
	})
	if got := h.Interval(); got != 0 {
		t.Fatalf("empty caps should pause, got %v", got)
	}
	h.SetCap(CapSummary, true)
	if got := h.Interval(); got != 2*time.Second {
		t.Fatalf("visible summary should be 2s, got %v", got)
	}
	h.SetWindowVisible(false)
	if got := h.Interval(); got != 4*time.Second {
		t.Fatalf("hidden summary should be 4s, got %v", got)
	}
	h.SetCap(CapGPUDetail, true)
	if got := h.Interval(); got != 4*time.Second {
		t.Fatalf("hidden detail view without monitor should stay 4s, got %v", got)
	}
	h.SetWindowVisible(true)
	if got := h.Interval(); got != time.Second {
		t.Fatalf("visible detail view should be 1s, got %v", got)
	}
	h.SetCap(CapGPUDetail, false)
	h.SetWindowVisible(false)
	h.SetCap(CapGPUMonitor, true)
	if got := h.Interval(); got != time.Second {
		t.Fatalf("active monitor while hidden must stay 1s, got %v", got)
	}
	h.ReplaceCaps(CapSummary|CapGPUMonitor, 0)
	if got := h.Interval(); got != 0 {
		t.Fatalf("cleared caps should pause, got %v", got)
	}
}

func TestHubWakeAndStop(t *testing.T) {
	var frames atomic.Int32
	ch := make(chan FrameContext, 8)
	h := New(Options{
		DetailInterval: 25 * time.Millisecond,
		NormalInterval: 80 * time.Millisecond,
		HiddenInterval: 150 * time.Millisecond,
		OnFrame: func(fc FrameContext) {
			frames.Add(1)
			select {
			case ch <- fc:
			default:
			}
		},
	})
	h.Start()
	defer h.Stop()

	// Paused when no caps are set.
	time.Sleep(40 * time.Millisecond)
	if got := frames.Load(); got != 0 {
		t.Fatalf("expected 0 frames when paused, got %d", got)
	}

	h.SetCap(CapSummary, true)
	select {
	case fc := <-ch:
		if fc.Caps&CapSummary == 0 || !fc.WindowVisible {
			t.Fatalf("unexpected frame context: %+v", fc)
		}
	case <-time.After(500 * time.Millisecond):
		t.Fatal("timed out waiting for hub frame after enabling cap")
	}

	h.Stop()
	after := frames.Load()
	time.Sleep(60 * time.Millisecond)
	if got := frames.Load(); got != after {
		t.Fatalf("hub kept ticking after Stop: %d -> %d", after, got)
	}
}
