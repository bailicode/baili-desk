package investledger

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

type recordingIncrementalProvider struct {
	gotSince string
	points   []PricePoint
}

func (p *recordingIncrementalProvider) FetchHistory(_ context.Context, _ Holding) ([]PricePoint, error) {
	return p.points, nil
}

func (p *recordingIncrementalProvider) FetchHistorySince(_ context.Context, _ Holding, sinceDate string) ([]PricePoint, error) {
	p.gotSince = sinceDate
	return p.points, nil
}

func TestEastmoneyFetchHistorySinceStopsEarly(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if got := r.URL.Query().Get("startDate"); got != "2026-11-10" {
			t.Errorf("expected startDate=2026-11-10, got %q", got)
		}
		// Return a full 20-row page whose oldest row crosses the sinceDate cutoff.
		list := make([]fundHistoryRow, 20)
		base := time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC)
		for i := range list {
			list[i] = fundHistoryRow{
				FSRQ: base.AddDate(0, 0, -i).Format(dateLayout),
				DWJZ: "1.2345",
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"Data": map[string]any{"LSJZList": list},
		})
	}))
	defer srv.Close()

	p := NewEastmoneyProvider(ProviderOptions{FundBaseURL: srv.URL, Limit: 800})
	pts, err := p.FetchHistorySince(context.Background(), Holding{Code: "000001", AssetType: AssetTypeIndex}, "2026-11-10")
	if err != nil {
		t.Fatalf("FetchHistorySince failed: %v", err)
	}
	if len(pts) != 20 {
		t.Fatalf("expected 20 rows from first page, got %d", len(pts))
	}
	if hits.Load() != 1 {
		t.Fatalf("expected pagination to stop after 1 request at cutoff, got %d", hits.Load())
	}
}

func TestRefreshDailyIncrementalWindowAndSkipsRedundantUpdates(t *testing.T) {
	now := time.Date(2026, 11, 20, 10, 0, 0, 0, time.Local)
	s := newTestService(t, now)

	id, err := s.Create(HoldingInput{
		Platform: "天天基金", Code: "000002", Name: "增量测试基", AssetType: AssetTypeIndex,
		BuyDate: "2026-11-01", Principal: 10000, CurrentBalance: 10000, Nav: 1,
	})
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	// Track UPDATE count via SQLite trigger.
	if _, err := s.db.Exec(`
		CREATE TABLE snap_updates (n INTEGER NOT NULL);
		INSERT INTO snap_updates VALUES (0);
		CREATE TRIGGER trg_snap_upd AFTER UPDATE ON invest_snapshots
		BEGIN UPDATE snap_updates SET n = n + 1; END;
	`); err != nil {
		t.Fatalf("create trigger failed: %v", err)
	}

	prov := &recordingIncrementalProvider{
		points: []PricePoint{
			{Date: "2026-11-01", Nav: 1.00},
			{Date: "2026-11-10", Nav: 1.05},
			{Date: "2026-11-15", Nav: 1.10},
		},
	}
	s.SetProvider(prov)

	if _, err := s.RefreshDaily(context.Background()); err != nil {
		t.Fatalf("first RefreshDaily failed: %v", err)
	}
	if prov.gotSince != "2026-11-01" {
		t.Fatalf("initial refresh should start at BuyDate 2026-11-01, got %q", prov.gotSince)
	}

	// Reset trigger counter and run RefreshDaily again with identical points.
	if _, err := s.db.Exec(`UPDATE snap_updates SET n = 0`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.RefreshDaily(context.Background()); err != nil {
		t.Fatalf("second RefreshDaily failed: %v", err)
	}
	// Latest provider date is 2026-11-15 -> overlap 5 days -> 2026-11-10.
	if prov.gotSince != "2026-11-10" {
		t.Fatalf("incremental refresh should use 5-day overlap 2026-11-10, got %q", prov.gotSince)
	}
	var updates int
	if err := s.db.QueryRow(`SELECT n FROM snap_updates`).Scan(&updates); err != nil {
		t.Fatal(err)
	}
	if updates != 0 {
		t.Fatalf("identical incremental refresh must perform 0 snapshot UPDATEs, got %d (holding=%d)", updates, id)
	}

	// Ensure a manual snapshot on 2026-11-14 is preserved untouched.
	if err := s.UpsertSnapshot(id, SnapshotInput{Date: "2026-11-14", Balance: 10888, Nav: 1.08}); err != nil {
		t.Fatal(err)
	}
	prov.points = []PricePoint{{Date: "2026-11-14", Nav: 1.99}, {Date: "2026-11-16", Nav: 1.12}}
	if _, err := s.RefreshDaily(context.Background()); err != nil {
		t.Fatal(err)
	}
	var bal float64
	var src string
	if err := s.db.QueryRow(`SELECT balance, source FROM invest_snapshots WHERE holding_id=? AND date='2026-11-14'`, id).Scan(&bal, &src); err != nil {
		t.Fatal(err)
	}
	if src != SourceManual || fmt.Sprintf("%.2f", bal) != "10888.00" {
		t.Fatalf("manual snapshot must be preserved, got src=%s bal=%.2f", src, bal)
	}
}
