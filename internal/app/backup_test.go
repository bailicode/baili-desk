package app

import (
	"path/filepath"
	"testing"

	"github.com/rs/zerolog"

	"github.com/bailicode/baili-desk/internal/config"
	"github.com/bailicode/baili-desk/internal/userdir"
)

func TestBackupStageRestoreEnforcesAllowlistAndRejectsUNC(t *testing.T) {
	a := &App{cfg: config.Default(), log: zerolog.Nop()}

	if _, err := a.BackupStageRestore(`\\evil\share\backup.zip`); err == nil {
		t.Fatal("BackupStageRestore must reject UNC paths")
	}
	arbitrary := filepath.Join(t.TempDir(), "unselected.zip")
	if _, err := a.BackupStageRestore(arbitrary); err == nil {
		t.Fatal("BackupStageRestore must reject arbitrary paths not selected via dialog or inside BackupsDir")
	}

	// Dialog-allowlisted path passes the allowlist gate (and fails later at backup.StageRestore because file doesn't exist).
	a.allowBackupZipPath(arbitrary)
	if _, err := a.isAllowedRestoreZipPath(arbitrary); err != nil {
		t.Fatalf("allowlisted dialog path should pass gate, got: %v", err)
	}

	// Path inside userdir.BackupsDir passes allowlist gate.
	autoPath := filepath.Join(userdir.BackupsDir(), "pre-restore-test.zip")
	if _, err := a.isAllowedRestoreZipPath(autoPath); err != nil {
		t.Fatalf("path inside BackupsDir should pass gate, got: %v", err)
	}
}
