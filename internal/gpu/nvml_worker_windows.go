//go:build windows

package gpu

import (
	"bufio"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"runtime/debug"
	"strings"
	"sync"
	"syscall"
	"time"
)

const (
	nvmlWorkerIdleTimeout    = 30 * time.Second
	nvmlWorkerSelfWatchdog   = 35 * time.Second
	nvmlWorkerSampleTimeout  = 2500 * time.Millisecond
	nvmlWorkerStopGrace      = 500 * time.Millisecond
	nvmlWorkerSubcommandName = "_nvml-sensor"
)

type nvmlWorkerReply struct {
	OK            bool    `json:"ok"`
	Name          string  `json:"name,omitempty"`
	MemTotalBytes uint64  `json:"memTotalBytes,omitempty"`
	TempC         float64 `json:"tempC,omitempty"`
	PowerW        float64 `json:"powerW,omitempty"`
	PowerLimitW   float64 `json:"powerLimitW,omitempty"`
	FanPercent    float64 `json:"fanPercent,omitempty"`
	HasTemp       bool    `json:"hasTemp,omitempty"`
	HasPower      bool    `json:"hasPower,omitempty"`
	HasFan        bool    `json:"hasFan,omitempty"`
}

func (r nvmlWorkerReply) toStats() nvStats {
	return nvStats{
		name:          r.Name,
		memTotalBytes: r.MemTotalBytes,
		tempC:         r.TempC,
		powerW:        r.PowerW,
		powerLimitW:   r.PowerLimitW,
		fanPercent:    r.FanPercent,
		hasTemp:       r.HasTemp,
		hasPower:      r.HasPower,
		hasFan:        r.HasFan,
	}
}

// RunNVMLSensorWorker runs the isolated NVML sensor helper loop over stdin/stdout.
// Running nvml.dll inside a short-lived child process ensures Windows reclaims 100%
// of the ~22 MiB DriverStore NVML image & private driver allocations once the user
// leaves the GPU monitor page (nvmlShutdown + FreeLibrary inside the main process
// releases 0.00 MiB).
func RunNVMLSensorWorker() int {
	debug.SetGCPercent(50)
	debug.SetMemoryLimit(8 << 20)

	var reader nvmlReader
	defer reader.close()

	return runNVMLSensorLoop(os.Stdin, os.Stdout, func() (nvStats, bool) {
		return reader.sample()
	}, nvmlWorkerSelfWatchdog)
}

func runNVMLSensorLoop(in io.Reader, out io.Writer, sampleFn func() (nvStats, bool), idleTimeout time.Duration) int {
	lines := make(chan string, 1)
	go func() {
		defer close(lines)
		scanner := bufio.NewScanner(in)
		scanner.Buffer(make([]byte, 0, 1024), 4096)
		for scanner.Scan() {
			lines <- strings.TrimSpace(scanner.Text())
		}
	}()

	if idleTimeout <= 0 {
		idleTimeout = nvmlWorkerSelfWatchdog
	}
	timer := time.NewTimer(idleTimeout)
	defer timer.Stop()

	enc := json.NewEncoder(out)
	for {
		select {
		case cmd, ok := <-lines:
			if !ok {
				return 0
			}
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
			timer.Reset(idleTimeout)

			switch cmd {
			case "quit":
				return 0
			case "sample":
				st, ok := sampleFn()
				rep := nvmlWorkerReply{OK: ok}
				if ok {
					rep.Name = st.name
					rep.MemTotalBytes = st.memTotalBytes
					rep.TempC = st.tempC
					rep.PowerW = st.powerW
					rep.PowerLimitW = st.powerLimitW
					rep.FanPercent = st.fanPercent
					rep.HasTemp = st.hasTemp
					rep.HasPower = st.hasPower
					rep.HasFan = st.hasFan
				}
				if err := enc.Encode(rep); err != nil {
					return 0
				}
			default:
				if err := enc.Encode(nvmlWorkerReply{OK: false}); err != nil {
					return 0
				}
			}
		case <-timer.C:
			return 0
		}
	}
}

// nvmlWorkerClient lazily manages the hidden "_nvml-sensor" child process.
// It stops the worker on tab close or after 30s of inactivity so the main
// BailiDesk.exe process never maps nvml.dll.
type nvmlWorkerClient struct {
	mu          sync.Mutex
	exePath     string
	cmd         *exec.Cmd
	stdin       io.WriteCloser
	stdout      *bufio.Reader
	idleTimer   *time.Timer
	unsupported bool
}

func (w *nvmlWorkerClient) resolveExeLocked() string {
	if w.exePath != "" {
		return w.exePath
	}
	exe, err := os.Executable()
	if err != nil || exe == "" {
		return ""
	}
	// Never recursively spawn go test binaries (e.g. gpu.test.exe) that do not
	// dispatch the "_nvml-sensor" subcommand.
	if strings.HasSuffix(strings.ToLower(exe), ".test.exe") {
		return ""
	}
	return exe
}

func (w *nvmlWorkerClient) startLocked() bool {
	if w.cmd != nil && w.stdin != nil && w.stdout != nil {
		return true
	}
	if w.unsupported {
		return false
	}
	exe := w.resolveExeLocked()
	if exe == "" {
		return false
	}
	cmd := exec.Command(exe, nvmlWorkerSubcommandName)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	stdin, err := cmd.StdinPipe()
	if err != nil {
		w.unsupported = true
		return false
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		_ = stdin.Close()
		w.unsupported = true
		return false
	}
	if err := cmd.Start(); err != nil {
		_ = stdin.Close()
		_ = stdout.Close()
		w.unsupported = true
		return false
	}
	w.cmd = cmd
	w.stdin = stdin
	w.stdout = bufio.NewReaderSize(stdout, 4096)
	return true
}

func (w *nvmlWorkerClient) resetIdleTimerLocked() {
	if w.idleTimer != nil {
		w.idleTimer.Stop()
	}
	w.idleTimer = time.AfterFunc(nvmlWorkerIdleTimeout, func() {
		w.stop()
	})
}

func (w *nvmlWorkerClient) sample() (nvStats, bool) {
	w.mu.Lock()
	if !w.startLocked() {
		w.mu.Unlock()
		return nvStats{}, false
	}
	stdin := w.stdin
	stdout := w.stdout
	w.resetIdleTimerLocked()
	w.mu.Unlock()

	if _, err := io.WriteString(stdin, "sample\n"); err != nil {
		w.stop()
		return nvStats{}, false
	}

	type readResult struct {
		line []byte
		err  error
	}
	ch := make(chan readResult, 1)
	go func() {
		line, err := stdout.ReadBytes('\n')
		ch <- readResult{line: line, err: err}
	}()

	timer := time.NewTimer(nvmlWorkerSampleTimeout)
	defer timer.Stop()

	select {
	case res := <-ch:
		if res.err != nil {
			w.mu.Lock()
			if w.cmd != nil && w.cmd.ProcessState != nil {
				w.unsupported = true
			}
			w.mu.Unlock()
			w.stop()
			return nvStats{}, false
		}
		var rep nvmlWorkerReply
		if err := json.Unmarshal(res.line, &rep); err != nil {
			w.stop()
			return nvStats{}, false
		}
		if !rep.OK {
			return nvStats{}, false
		}
		return rep.toStats(), true
	case <-timer.C:
		w.stop()
		return nvStats{}, false
	}
}

func (w *nvmlWorkerClient) stop() {
	w.mu.Lock()
	if w.idleTimer != nil {
		w.idleTimer.Stop()
		w.idleTimer = nil
	}
	cmd := w.cmd
	stdin := w.stdin
	w.cmd = nil
	w.stdin = nil
	w.stdout = nil
	w.mu.Unlock()

	if stdin != nil {
		_, _ = io.WriteString(stdin, "quit\n")
		_ = stdin.Close()
	}
	if cmd == nil || cmd.Process == nil {
		return
	}
	done := make(chan struct{})
	go func() {
		_ = cmd.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(nvmlWorkerStopGrace):
		_ = cmd.Process.Kill()
		<-done
	}
}
