package stockmarket

import (
	"path/filepath"
	"testing"

	"github.com/bailicode/baili-desk/internal/store"
)

func TestListAIAnalysesBatchedPricesDegradesAndComputes(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "wb.db"), store.DefaultKeyProvider)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	smStore, err := NewStore(st.DB(), nil)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := smStore.SaveAIAnalysis(StockAIAnalysis{Code: "600519", Name: "贵州茅台", PriceAtAnalysis: 100, Content: "report"}); err != nil {
		t.Fatal(err)
	}
	// 1. Without invest_stock_master table: degrades cleanly without error.
	list, err := smStore.ListAIAnalyses("", 10)
	if err != nil || len(list) != 1 || list[0].HasLiveReturn {
		t.Fatalf("expected graceful degrade without invest_stock_master, got len=%d err=%v", len(list), err)
	}

	// 2. With invest_stock_master: batched lookup computes ReturnSincePct accurately.
	if _, err := st.DB().Exec(`CREATE TABLE invest_stock_master (code TEXT PRIMARY KEY, price REAL NOT NULL DEFAULT 0)`); err != nil {
		t.Fatal(err)
	}
	if _, err := st.DB().Exec(`INSERT INTO invest_stock_master(code, price) VALUES('600519', 115)`); err != nil {
		t.Fatal(err)
	}
	list2, err := smStore.ListAIAnalyses("", 10)
	if err != nil || len(list2) != 1 || !list2[0].HasLiveReturn || list2[0].ReturnSincePct != 15 {
		t.Fatalf("expected 15%% live return, got %+v err=%v", list2, err)
	}
}
