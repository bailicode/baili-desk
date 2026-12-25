package health

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/rs/zerolog"

	"github.com/bailicode/baili-desk/internal/store"
)

func TestHealthManagedAssetsValidationAndMigration(t *testing.T) {
	tmp := t.TempDir()
	assetsDir := filepath.Join(tmp, "assets")
	srcDir := filepath.Join(tmp, "src")
	if err := os.MkdirAll(srcDir, 0o700); err != nil {
		t.Fatal(err)
	}

	pngPath := filepath.Join(srcDir, "bg.png")
	pngData := append([]byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}, []byte("fake-png-body")...)
	if err := os.WriteFile(pngPath, pngData, 0o600); err != nil {
		t.Fatal(err)
	}
	fakePNG := filepath.Join(srcDir, "fake.png")
	if err := os.WriteFile(fakePNG, []byte("not-a-real-png"), 0o600); err != nil {
		t.Fatal(err)
	}
	wavPath := filepath.Join(srcDir, "chime.wav")
	if err := os.WriteFile(wavPath, SynthesizePresetWAV(SoundPresetChime, 80), 0o600); err != nil {
		t.Fatal(err)
	}

	// Reject bad magic and UNC paths.
	if _, err := ImportAssetFile(fakePNG, assetsDir, true); err == nil {
		t.Fatal("fake PNG with invalid magic bytes must be rejected")
	}
	if _, err := ImportAssetFile(`\\evil-server\share\bg.png`, assetsDir, true); err == nil {
		t.Fatal("UNC path must be rejected")
	}

	// Pre-populate store with legacy direct path so startup migration runs.
	st, err := store.Open(filepath.Join(tmp, "wb.db"), store.DefaultKeyProvider)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	r, err := newRepo(st)
	if err != nil {
		t.Fatal(err)
	}
	cfg := DefaultConfig()
	cfg.Settings.LockBgImagePath = pngPath
	cfg.Settings.CustomSoundPath = `\\attacker\share\sound.wav`
	if err := r.saveConfig(cfg); err != nil {
		t.Fatal(err)
	}

	svc, err := newServiceWithAssetsDir(st, newDefaultPlatform(zerolog.Nop()), assetsDir, zerolog.Nop(), time.Now)
	if err != nil {
		t.Fatal(err)
	}
	defer svc.Close()

	snap := svc.Snapshot()
	if !strings.HasPrefix(snap.Config.Settings.LockBgImagePath, ManagedAssetPrefix) {
		t.Fatalf("expected legacy valid bg image to migrate into managed ref, got %q", snap.Config.Settings.LockBgImagePath)
	}
	if snap.Config.Settings.CustomSoundPath != "" {
		t.Fatalf("expected legacy UNC sound path to be cleared, got %q", snap.Config.Settings.CustomSoundPath)
	}

	// UpdateSettings rejects raw arbitrary filesystem paths and UNC paths.
	bad := snap.Config.Settings
	bad.LockBgImagePath = pngPath
	if _, err := svc.UpdateSettings(bad); err == nil {
		t.Fatal("UpdateSettings must reject unmanaged raw LockBgImagePath")
	}
	if err := svc.PreviewSound(SoundPresetChime, wavPath, 50); err == nil {
		t.Fatal("PreviewSound must reject unmanaged raw CustomSoundPath")
	}

	// Valid import + PreviewSound + AssetMiddleware serve nosniff header.
	soundRef, err := svc.ImportSoundFile(wavPath)
	if err != nil {
		t.Fatalf("ImportSoundFile failed: %v", err)
	}
	if !strings.HasPrefix(soundRef, ManagedAssetPrefix) {
		t.Fatalf("expected managed ref, got %q", soundRef)
	}

	handler := svc.AssetMiddleware(http.NotFoundHandler())
	req := httptest.NewRequest(http.MethodGet, AssetBgPath, nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for migrated managed bg asset, got %d", rec.Code)
	}
	if got := rec.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Fatalf("expected X-Content-Type-Options: nosniff, got %q", got)
	}
}
