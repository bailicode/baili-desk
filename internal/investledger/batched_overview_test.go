package investledger

import (
	"path/filepath"
	"testing"

	"github.com/bailicode/baili-desk/internal/store"
)

func TestOverviewBatchedProfitsAndSearchHoldings(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "wb.db"), store.DefaultKeyProvider)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	svc, err := NewWithDB(st.DB())
	if err != nil {
		t.Fatal(err)
	}

	id1, err := svc.Create(HoldingInput{Platform: "蚂蚁", Code: "000001", Name: "华夏成长混合", AssetType: AssetTypeMixed, BuyDate: "2026-01-01", Principal: 1000, Shares: 1000, ShareBasis: ShareBasisNav, CurrentBalance: 1050, Nav: 1.05})
	if err != nil {
		t.Fatal(err)
	}
	id2, err := svc.Create(HoldingInput{Platform: "招商", Code: "600519", Name: "贵州茅台", AssetType: AssetTypeStock, BuyDate: "2026-01-01", Principal: 2000, Shares: 100, ShareBasis: ShareBasisNav, CurrentBalance: 2100, Nav: 21})
	if err != nil {
		t.Fatal(err)
	}
	// id1 has an older provider snapshot (+12.5) and a newer manual snapshot (0). Provider must win!
	if _, err := st.DB().Exec(`INSERT INTO invest_snapshots(holding_id, date, balance, daily_profit, source, created_at) VALUES(?, '2026-12-01', 1050, 12.5, ?, 1)`, id1, SourceProvider); err != nil {
		t.Fatal(err)
	}
	if _, err := st.DB().Exec(`INSERT INTO invest_snapshots(holding_id, date, balance, daily_profit, source, created_at) VALUES(?, '2026-12-02', 1050, 0, 'manual', 2)`, id1); err != nil {
		t.Fatal(err)
	}
	// id2 only has a manual snapshot (+30).
	if _, err := st.DB().Exec(`INSERT INTO invest_snapshots(holding_id, date, balance, daily_profit, source, created_at) VALUES(?, '2026-12-02', 2100, 30, 'manual', 2)`, id2); err != nil {
		t.Fatal(err)
	}

	// id1 has a provider snapshot (+12.5) and newer manual snapshots (including the one seeded by Create on today); provider must win!
	// id2 has only manual snapshots; Create() seeds today's snapshot with daily_profit = 2100 - 2000 = 100.
	ov, err := svc.Overview()
	if err != nil {
		t.Fatal(err)
	}
	if ov.Totals.DailyProfit != 112.5 {
		t.Fatalf("expected total daily profit 112.5 (id1 provider=12.5 + id2 manual=100), got %v", ov.Totals.DailyProfit)
	}
	for _, h := range ov.Holdings {
		if h.ID == id1 && h.DailyProfit != 12.5 {
			t.Fatalf("id1 provider snapshot should win over manual, got %v", h.DailyProfit)
		}
		if h.ID == id2 && h.DailyProfit != 100 {
			t.Fatalf("id2 should fall back to latest manual snapshot (100), got %v", h.DailyProfit)
		}
	}

	hits, err := svc.SearchHoldings("茅台", 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 1 || hits[0].Code != "600519" {
		t.Fatalf("unexpected SearchHoldings result: %+v", hits)
	}
}
