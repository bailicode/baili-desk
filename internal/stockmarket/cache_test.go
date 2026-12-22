package stockmarket

import (
	"testing"
	"time"
)

func TestStoreClearMemCacheKeepsSQLiteL2(t *testing.T) {
	db, _ := openTestDBWithLedger(t)
	now := time.Date(2026, 12, 22, 15, 0, 0, 0, shanghaiLoc)
	st, err := NewStore(db, func() time.Time { return now })
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}
	st.PutCache("test:k", `{"v":1}`, time.Minute)
	if st.memCache.Len() != 1 {
		t.Fatalf("expected 1 L1 entry, got %d", st.memCache.Len())
	}
	st.ClearMemCache()
	if st.memCache.Len() != 0 {
		t.Fatalf("expected 0 L1 entries after ClearMemCache, got %d", st.memCache.Len())
	}
	p, _, fresh, ok := st.GetCache("test:k")
	if !ok || !fresh || p != `{"v":1}` {
		t.Fatalf("expected SQLite L2 hit after ClearMemCache, got ok=%v fresh=%v payload=%q", ok, fresh, p)
	}
}
