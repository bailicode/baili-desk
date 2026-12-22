// Package telemetry coordinates system resource sampling (summary, GPU,
// processes, traffic, and background monitors) on a single adaptive goroutine.
package telemetry

import (
	"sync"
	"time"
)

// Cap is a bitmask of currently active telemetry subscribers.
type Cap uint32

const (
	// CapSummary feeds the status bar, taskbar progress/badge, and tray tooltip.
	CapSummary Cap = 1 << iota
	// CapGPUDetail indicates the GPU monitor page or drawer is currently visible.
	CapGPUDetail
	// CapProcDetail indicates the Process monitor page or drawer is currently visible.
	CapProcDetail
	// CapTrafficDetail indicates the Traffic monitor page is currently visible.
	CapTrafficDetail
	// CapGPUMonitor indicates a per-PID GPU monitor session is actively recording.
	CapGPUMonitor
	// CapProcMonitor indicates a per-app Process monitor session is actively recording.
	CapProcMonitor
)

// FrameContext describes the required work for a single telemetry tick.
type FrameContext struct {
	Now           time.Time
	Caps          Cap
	WindowVisible bool
}

// Options configures a Hub.
type Options struct {
	OnFrame        func(FrameContext)
	DetailInterval time.Duration
	NormalInterval time.Duration
	HiddenInterval time.Duration
	Now            func() time.Time
}

// Hub drives all telemetry sampling from exactly one background goroutine,
// adapting cadence to the active capability mask and window visibility.
type Hub struct {
	onFrame        func(FrameContext)
	detailInterval time.Duration
	normalInterval time.Duration
	hiddenInterval time.Duration
	nowFn          func() time.Time

	mu      sync.Mutex
	caps    Cap
	visible bool
	running bool
	stopped bool
	wakeCh  chan struct{}
	stopCh  chan struct{}
	doneCh  chan struct{}
}

// New constructs a Hub without starting its goroutine.
func New(opts Options) *Hub {
	detail := opts.DetailInterval
	if detail <= 0 {
		detail = time.Second
	}
	normal := opts.NormalInterval
	if normal <= 0 {
		normal = 2 * time.Second
	}
	hidden := opts.HiddenInterval
	if hidden <= 0 {
		hidden = 4 * time.Second
	}
	nowFn := opts.Now
	if nowFn == nil {
		nowFn = time.Now
	}
	return &Hub{
		onFrame:        opts.OnFrame,
		detailInterval: detail,
		normalInterval: normal,
		hiddenInterval: hidden,
		nowFn:          nowFn,
		visible:        true,
		wakeCh:         make(chan struct{}, 1),
	}
}

// Start launches the single telemetry goroutine. Calling Start more than once is a no-op.
func (h *Hub) Start() {
	h.mu.Lock()
	if h.running || h.stopped {
		h.mu.Unlock()
		return
	}
	h.running = true
	stopCh := make(chan struct{})
	doneCh := make(chan struct{})
	h.stopCh = stopCh
	h.doneCh = doneCh
	h.mu.Unlock()

	go h.run(stopCh, doneCh)
}

// Stop terminates the telemetry goroutine and waits for it to exit.
func (h *Hub) Stop() {
	h.mu.Lock()
	if h.stopped || !h.running {
		h.stopped = true
		h.mu.Unlock()
		return
	}
	h.stopped = true
	h.running = false
	stopCh := h.stopCh
	doneCh := h.doneCh
	h.mu.Unlock()

	close(stopCh)
	<-doneCh
}

// SetCap enables or clears the given capability bits and wakes the loop when state changes.
func (h *Hub) SetCap(c Cap, enabled bool) {
	h.mu.Lock()
	prev := h.caps
	if enabled {
		h.caps |= c
	} else {
		h.caps &^= c
	}
	changed := h.caps != prev
	h.mu.Unlock()
	if changed {
		h.wake()
	}
}

// ReplaceCaps atomically clears mask and sets value, waking only on change.
func (h *Hub) ReplaceCaps(mask, value Cap) {
	h.mu.Lock()
	prev := h.caps
	h.caps = (h.caps &^ mask) | (value & mask)
	changed := h.caps != prev
	h.mu.Unlock()
	if changed {
		h.wake()
	}
}

// SetWindowVisible updates visibility state and wakes the loop on transitions.
func (h *Hub) SetWindowVisible(visible bool) {
	h.mu.Lock()
	changed := h.visible != visible
	h.visible = visible
	h.mu.Unlock()
	if changed {
		h.wake()
	}
}

// State returns the current capability mask and window visibility.
func (h *Hub) State() (Cap, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.caps, h.visible
}

// Interval returns the sampling cadence for the current state; 0 means paused.
func (h *Hub) Interval() time.Duration {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.intervalLocked()
}

func (h *Hub) intervalLocked() time.Duration {
	if h.caps == 0 {
		return 0
	}
	// Active monitors continue at detail cadence even when the window is hidden
	// so history curves remain continuous.
	if h.caps&(CapGPUMonitor|CapProcMonitor) != 0 {
		return h.detailInterval
	}
	if h.visible && h.caps&(CapGPUDetail|CapProcDetail|CapTrafficDetail) != 0 {
		return h.detailInterval
	}
	if h.visible && h.caps&CapSummary != 0 {
		return h.normalInterval
	}
	if !h.visible && h.caps&CapSummary != 0 {
		return h.hiddenInterval
	}
	return 0
}

// Trigger wakes the loop to sample immediately if any capability is active.
func (h *Hub) Trigger() {
	h.wake()
}

func (h *Hub) wake() {
	select {
	case h.wakeCh <- struct{}{}:
	default:
	}
}

func (h *Hub) run(stopCh <-chan struct{}, doneCh chan<- struct{}) {
	defer close(doneCh)

	for {
		interval, caps, visible := h.snapshot()
		if interval == 0 {
			select {
			case <-stopCh:
				return
			case <-h.wakeCh:
				continue
			}
		}

		if h.onFrame != nil {
			h.onFrame(FrameContext{
				Now:           h.nowFn(),
				Caps:          caps,
				WindowVisible: visible,
			})
		}

		// Recompute after frame in case callbacks toggled caps or visibility.
		interval, _, _ = h.snapshot()
		if interval == 0 {
			continue
		}

		timer := time.NewTimer(interval)
		select {
		case <-stopCh:
			timer.Stop()
			return
		case <-h.wakeCh:
			timer.Stop()
		case <-timer.C:
		}
	}
}

func (h *Hub) snapshot() (time.Duration, Cap, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.intervalLocked(), h.caps, h.visible
}
