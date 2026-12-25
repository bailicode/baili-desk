package processes

import (
	"runtime"
	"testing"
)

func TestCalcSystemCPUPercent(t *testing.T) {
	if got := calcSystemCPUPercent(100, 100, 0, 200, 200, 0); got != 0 {
		t.Fatalf("100%% idle should give 0%%, got %v", got)
	}
	if got := calcSystemCPUPercent(100, 100, 0, 100, 200, 100); got != 100 {
		t.Fatalf("0%% idle should give 100%%, got %v", got)
	}
	if got := calcSystemCPUPercent(100, 100, 100, 150, 150, 150); got != 50 {
		t.Fatalf("50%% busy should give 50%%, got %v", got)
	}
	if got := calcSystemCPUPercent(100, 100, 100, 100, 100, 100); got != 0 {
		t.Fatalf("zero delta should give 0%%, got %v", got)
	}
	if got := calcSystemCPUPercent(200, 200, 100, 100, 100, 100); got != 0 {
		t.Fatalf("counter wrap/regression should give 0%%, got %v", got)
	}
}

func TestSampleSummaryWarmupAndSteady(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows-only GetSystemTimes check")
	}
	svc := New()
	defer svc.Close()

	first := svc.SampleSummary(GPUContext{})
	if !first.Available || !first.Warming {
		t.Fatalf("first summary should be available and warming, got %+v", first)
	}
	if first.TotalMemoryBytes == 0 {
		t.Fatalf("expected non-zero TotalMemoryBytes, got %+v", first)
	}
	second := svc.SampleSummary(GPUContext{})
	if !second.Available || second.Warming {
		t.Fatalf("second summary should be steady (not warming), got %+v", second)
	}
	if second.CPUPercent < 0 || second.CPUPercent > 100 {
		t.Fatalf("CPUPercent out of range: %v", second.CPUPercent)
	}
}
