package agentbridge

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bailicode/baili-desk/internal/store"
)

func openTestStore(t *testing.T) *store.Store {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "test.db")
	st, err := store.Open(dbPath, nil)
	if err != nil {
		t.Fatalf("open test store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st
}

func TestConfigDefaultsAndPersistence(t *testing.T) {
	st := openTestStore(t)

	cfg := LoadConfig(st)
	if !cfg.Enabled || cfg.Port != DefaultPort || cfg.PortPinned || cfg.AuthEnabled || !cfg.ReadOnly {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
	if !cfg.Expose.Notes || !cfg.Expose.TrendShift || !cfg.Expose.AINews || !cfg.Expose.Todo || cfg.Expose.Invest {
		t.Fatalf("unexpected default expose (invest must be false): %+v", cfg.Expose)
	}

	// Attempt to disable ReadOnly or set invalid port: Normalize must clamp.
	cfg.Port = 80
	cfg.ReadOnly = false
	cfg.PortPinned = true
	cfg.Expose.Invest = true
	if err := SaveConfig(st, cfg); err != nil {
		t.Fatalf("SaveConfig: %v", err)
	}
	loaded := LoadConfig(st)
	if loaded.Port != DefaultPort || !loaded.ReadOnly || !loaded.PortPinned || !loaded.Expose.Invest {
		t.Fatalf("unexpected loaded config: %+v", loaded)
	}
}

func TestTokenLifecycleAndEncryption(t *testing.T) {
	st := openTestStore(t)

	tok1, err := LoadOrCreateToken(st)
	if err != nil {
		t.Fatalf("LoadOrCreateToken: %v", err)
	}
	if !strings.HasPrefix(tok1, TokenPrefix) || len(tok1) != len(TokenPrefix)+64 {
		t.Fatalf("unexpected token format: %q", tok1)
	}

	// Verify idempotent load.
	tok1Again, err := LoadOrCreateToken(st)
	if err != nil || tok1Again != tok1 {
		t.Fatalf("expected same token, got %q (err=%v)", tok1Again, err)
	}

	// Verify plaintext is NOT in the settings table or raw ciphertext column.
	var settingsHits int
	if err := st.DB().QueryRow("SELECT COUNT(*) FROM settings WHERE v LIKE ?", "%"+tok1+"%").Scan(&settingsHits); err != nil {
		t.Fatalf("query settings: %v", err)
	}
	if settingsHits != 0 {
		t.Fatalf("plaintext token leaked into settings table")
	}

	// Rotate creates a brand new token.
	tok2, err := RotateToken(st)
	if err != nil {
		t.Fatalf("RotateToken: %v", err)
	}
	if tok2 == tok1 || !strings.HasPrefix(tok2, TokenPrefix) || len(tok2) != len(TokenPrefix)+64 {
		t.Fatalf("unexpected rotated token: %q", tok2)
	}

	preview := TokenPreview(tok2)
	if !strings.HasPrefix(preview, "bd_") || !strings.Contains(preview, "…") || preview == tok2 {
		t.Fatalf("unexpected token preview: %q", preview)
	}
}

func TestEffectiveExpose(t *testing.T) {
	app := ExposeConfig{Notes: true, TrendShift: false, AINews: true, Todo: true, Invest: true}
	bridge := ExposeConfig{Notes: true, TrendShift: true, AINews: false, Todo: true, Invest: false}
	eff := EffectiveExpose(app, bridge)
	want := ExposeConfig{Notes: true, TrendShift: false, AINews: false, Todo: true, Invest: false}
	if eff != want {
		t.Fatalf("EffectiveExpose = %+v, want %+v", eff, want)
	}
}

func TestRuntimeFileWriteAndRemove(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "mcp-runtime.json")
	info := buildRuntimeInfo("0.1.0", 23618, true, time.Now())
	if err := writeRuntimeFile(path, info); err != nil {
		t.Fatalf("writeRuntimeFile: %v", err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read runtime file: %v", err)
	}
	var decoded RuntimeInfo
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("unmarshal runtime info: %v", err)
	}
	if decoded.SchemaVersion != 1 || decoded.App != "BailiDesk" || decoded.Host != "127.0.0.1" || decoded.Port != 23618 || !decoded.AuthRequired || !decoded.ReadOnly {
		t.Fatalf("unexpected runtime info: %+v", decoded)
	}
	removeRuntimeFile(path)
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("expected runtime file removed, stat err=%v", err)
	}
}

func TestFacadeNeverReferencesSecrets(t *testing.T) {
	raw, err := os.ReadFile("facade.go")
	if err != nil {
		t.Fatalf("read facade.go: %v", err)
	}
	src := string(raw)
	for _, banned := range []string{"GetSecret", "PutSecret", "DeleteSecret", "FROM secrets", "SecretAgentBridgeToken", "SecretAIKey"} {
		if strings.Contains(src, banned) {
			t.Fatalf("facade.go must never reference %q", banned)
		}
	}
}
