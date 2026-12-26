package app

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/bailicode/baili-desk/internal/processes"
)

func TestFormatLunarDayZh(t *testing.T) {
	// 2026-02-17 is Lunar New Year (正月初一 · 春节).
	cny := formatLunarDayZh(time.Date(2026, 2, 17, 12, 0, 0, 0, time.Local))
	if !strings.HasPrefix(cny, "正月初一") || !strings.Contains(cny, "春节") {
		t.Fatalf("expected 正月初一 · 春节, got %q", cny)
	}

	// Regular day should still format month + day cleanly.
	regular := formatLunarDayZh(time.Date(2026, 11, 27, 12, 0, 0, 0, time.Local))
	if regular == "" || !strings.Contains(regular, "月") {
		t.Fatalf("expected non-empty lunar month/day string, got %q", regular)
	}
}

func TestDashboardSelfCachedAvoidsMissingSnapshotPenalty(t *testing.T) {
	a := &App{}
	got := a.dashboardSelfCached(processes.Snapshot{}, false)
	if !got.Available {
		t.Fatal("dashboardSelfCached must report Available=true without cached process snapshot")
	}
	if got.PID != os.Getpid() {
		t.Fatalf("expected PID %d, got %d", os.Getpid(), got.PID)
	}
	if got.Name != SelfProcessName {
		t.Fatalf("expected Name %q, got %q", SelfProcessName, got.Name)
	}
}
