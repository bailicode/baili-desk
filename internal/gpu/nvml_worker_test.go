//go:build windows

package gpu

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestDevicesDoesNotInvokeNVMLOrSubprocess(t *testing.T) {
	c := &windowsCollector{
		nv: &nvidiaSampler{
			worker: nvmlWorkerClient{exePath: `Z:\nonexistent\should_never_run.exe`},
		},
	}
	devs, err := c.Devices()
	if err != nil {
		t.Fatalf("Devices() unexpected error: %v", err)
	}
	if len(devs) == 0 || devs[0].Name == "" {
		t.Fatalf("expected non-empty device list, got %+v", devs)
	}
	if c.nv.worker.cmd != nil {
		t.Fatal("Devices() must not spawn _nvml-sensor worker during cold boot")
	}
	if c.sensorChecked {
		t.Fatal("Devices() must not probe vendor sensors during cold boot")
	}
}

func TestMessageDoesNotProbeSensorsOnColdBoot(t *testing.T) {
	c := &windowsCollector{
		nv: &nvidiaSampler{
			worker: nvmlWorkerClient{exePath: `Z:\nonexistent\should_never_run.exe`},
		},
	}
	if msg := c.Message(); msg != "" {
		t.Fatalf("expected empty Message() before sensor probe, got %q", msg)
	}
	if c.nv.worker.cmd != nil {
		t.Fatal("Message() must not spawn _nvml-sensor worker")
	}

	c.sensorChecked = true
	c.sensorOK = false
	if msg := c.Message(); msg == "" {
		t.Fatal("expected fallback notice after failed sensor probe")
	}
}

func TestNVMLWorkerLoopJSONRoundTrip(t *testing.T) {
	in := strings.NewReader("sample\nunknown\nquit\n")
	var out bytes.Buffer

	code := runNVMLSensorLoop(in, &out, func() (nvStats, bool) {
		return nvStats{
			name:          "RTX Test",
			memTotalBytes: 8 << 30,
			tempC:         51,
			powerW:        42.5,
			powerLimitW:   160,
			fanPercent:    35,
			hasTemp:       true,
			hasPower:      true,
			hasFan:        true,
		}, true
	}, 2*time.Second)

	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("expected 2 JSON replies (sample + unknown), got %d: %q", len(lines), out.String())
	}

	var rep nvmlWorkerReply
	if err := json.Unmarshal([]byte(lines[0]), &rep); err != nil {
		t.Fatalf("invalid sample JSON: %v", err)
	}
	if !rep.OK || rep.Name != "RTX Test" || rep.TempC != 51 || !rep.HasTemp || rep.PowerLimitW != 160 {
		t.Fatalf("unexpected sample reply: %+v", rep)
	}

	var rep2 nvmlWorkerReply
	if err := json.Unmarshal([]byte(lines[1]), &rep2); err != nil {
		t.Fatalf("invalid unknown JSON: %v", err)
	}
	if rep2.OK {
		t.Fatalf("expected ok=false for unknown command, got %+v", rep2)
	}
}
