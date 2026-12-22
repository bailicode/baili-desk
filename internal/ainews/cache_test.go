package ainews

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/bailicode/baili-desk/internal/store"
)

func TestResponseCacheClearMemKeepsSQLiteL2(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "ainews.db"), store.DefaultKeyProvider)
	if err != nil {
		t.Fatalf("open store failed: %v", err)
	}
	defer func() { _ = st.Close() }()

	rc, err := newResponseCache(st.DB())
	if err != nil {
		t.Fatalf("newResponseCache failed: %v", err)
	}
	now := time.Now().UTC()
	rc.put("/v1/items", cacheEntry{
		Body:      []byte(`{"ok":true}`),
		ETag:      `"e1"`,
		FetchedAt: now,
		ExpiresAt: now.Add(time.Minute),
	})
	if rc.mem.Len() != 1 {
		t.Fatalf("expected 1 L1 entry, got %d", rc.mem.Len())
	}
	rc.ClearMemCache()
	if rc.mem.Len() != 0 {
		t.Fatalf("expected 0 L1 entries after ClearMemCache, got %d", rc.mem.Len())
	}
	got, ok := rc.get("/v1/items")
	if !ok || string(got.Body) != `{"ok":true}` {
		t.Fatalf("expected SQLite L2 hit after ClearMemCache, got ok=%v body=%q", ok, got.Body)
	}
}
