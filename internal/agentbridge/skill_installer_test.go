package agentbridge

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bailicode/baili-desk/skills"
)

func TestSkillInstallerMultiDirAndSiblingSafety(t *testing.T) {
	home := t.TempDir()
	claudeRoot := filepath.Join(home, ".claude", "skills")
	cursorRoot := filepath.Join(home, ".cursor", "skills")
	if err := os.MkdirAll(filepath.Join(claudeRoot, "other-skill"), 0o755); err != nil {
		t.Fatalf("mkdir sibling: %v", err)
	}
	siblingFile := filepath.Join(claudeRoot, "other-skill", "SKILL.md")
	if err := os.WriteFile(siblingFile, []byte("keep me intact"), 0o644); err != nil {
		t.Fatalf("write sibling: %v", err)
	}

	// Simulate an outdated existing bailidesk skill in ~/.cursor/skills.
	cursorSkill := filepath.Join(cursorRoot, "bailidesk", "SKILL.md")
	if err := os.MkdirAll(filepath.Dir(cursorSkill), 0o755); err != nil {
		t.Fatalf("mkdir cursor bailidesk: %v", err)
	}
	if err := os.WriteFile(cursorSkill, []byte("---\nname: bailidesk\nversion: 0.9.0\n---\nold"), 0o644); err != nil {
		t.Fatalf("write old cursor skill: %v", err)
	}

	targets := listSkillInstallTargetsWithHome(home)
	if len(targets) != 7 {
		t.Fatalf("expected 7 standard targets, got %d", len(targets))
	}
	var foundClaude, foundCursor, foundWorkBuddy, foundWorkBuddyAI bool
	for _, tgt := range targets {
		if tgt.ID == "claude" {
			foundClaude = true
			if !tgt.RootExists || tgt.Installed {
				t.Fatalf("unexpected claude target: %+v", tgt)
			}
		}
		if tgt.ID == "cursor" {
			foundCursor = true
			if !tgt.Installed || tgt.InstalledVersion != "0.9.0" || !tgt.NeedsUpdate || tgt.BundledVersion != skills.BailiDeskVersion {
				t.Fatalf("unexpected cursor target: %+v", tgt)
			}
		}
		if tgt.ID == "workbuddy" {
			foundWorkBuddy = true
			wantRoot := filepath.Join(home, ".workbuddy", "skills")
			if tgt.RootDir != wantRoot {
				t.Fatalf("unexpected workbuddy rootDir: got %q want %q", tgt.RootDir, wantRoot)
			}
		}
		if tgt.ID == "workbuddy-ai" {
			foundWorkBuddyAI = true
			wantRoot := filepath.Join(home, ".workbuddy-ai", "skills")
			if tgt.RootDir != wantRoot {
				t.Fatalf("unexpected workbuddy-ai rootDir: got %q want %q", tgt.RootDir, wantRoot)
			}
		}
	}
	if !foundClaude || !foundCursor || !foundWorkBuddy || !foundWorkBuddyAI {
		t.Fatalf("missing expected targets in probe results (claude=%v cursor=%v workbuddy=%v workbuddy-ai=%v)", foundClaude, foundCursor, foundWorkBuddy, foundWorkBuddyAI)
	}

	// Install into both dirs + pass duplicate + direct bailidesk subpath.
	res := InstallBundledSkill([]string{claudeRoot, claudeRoot, filepath.Join(cursorRoot, "bailidesk")})
	if len(res.Results) != 2 {
		t.Fatalf("expected 2 deduped results, got %d: %+v", len(res.Results), res.Results)
	}
	for _, item := range res.Results {
		if !item.OK || len(item.FilesWritten) != 2 {
			t.Fatalf("install failed: %+v", item)
		}
	}

	// Sibling skill must remain untouched.
	gotSibling, err := os.ReadFile(siblingFile)
	if err != nil || string(gotSibling) != "keep me intact" {
		t.Fatalf("sibling skill modified: %q (err=%v)", gotSibling, err)
	}

	// After install, NeedsUpdate must be false on cursor and Installed=true on claude.
	after := listSkillInstallTargetsWithHome(home)
	for _, tgt := range after {
		if tgt.ID == "claude" || tgt.ID == "cursor" {
			if !tgt.Installed || tgt.NeedsUpdate || tgt.InstalledVersion != skills.BailiDeskVersion {
				t.Fatalf("expected up-to-date after install for %s: %+v", tgt.ID, tgt)
			}
		}
	}

	// Verify WorkBuddy directories install cleanly as well.
	wbRoot := filepath.Join(home, ".workbuddy", "skills")
	wbAIRoot := filepath.Join(home, ".workbuddy-ai", "skills")
	wbRes := InstallBundledSkill([]string{wbRoot, wbAIRoot})
	if len(wbRes.Results) != 2 {
		t.Fatalf("expected 2 workbuddy install results, got %d: %+v", len(wbRes.Results), wbRes.Results)
	}
	for _, item := range wbRes.Results {
		if !item.OK || len(item.FilesWritten) != 2 {
			t.Fatalf("workbuddy install failed: %+v", item)
		}
	}

	// Ensure no bailidesk/bailidesk nesting occurred.
	if _, err := os.Stat(filepath.Join(cursorRoot, "bailidesk", "bailidesk")); !os.IsNotExist(err) {
		t.Fatalf("must not nest bailidesk/bailidesk")
	}

	// Verify script content is non-empty Python.
	scriptBytes, err := os.ReadFile(filepath.Join(claudeRoot, "bailidesk", "scripts", "bailidesk_query.py"))
	if err != nil || !strings.Contains(string(scriptBytes), "sqlite3") {
		t.Fatalf("installed script looks wrong: err=%v len=%d", err, len(scriptBytes))
	}
}

func TestParseSkillFrontmatterVersion(t *testing.T) {
	if got := parseSkillFrontmatterVersion("---\nname: bailidesk\nversion: \"1.2.3\"\n---\nbody"); got != "1.2.3" {
		t.Fatalf("got %q, want 1.2.3", got)
	}
	if got := parseSkillFrontmatterVersion("no frontmatter"); got != "" {
		t.Fatalf("got %q, want empty", got)
	}
}

func TestInspectSkillInstallDirsReflectsInstalledAndNeedsUpdate(t *testing.T) {
	base := t.TempDir()
	customDir := filepath.Join(base, "my-agent-skills")
	if err := os.MkdirAll(customDir, 0o755); err != nil {
		t.Fatalf("mkdir custom dir: %v", err)
	}

	// 1. Before install: not installed, OS-native installDir.
	before := InspectSkillInstallDirs([]string{customDir})
	if len(before) != 1 {
		t.Fatalf("expected 1 probed target, got %d", len(before))
	}
	if before[0].Installed || before[0].NeedsUpdate || !before[0].RootExists {
		t.Fatalf("unexpected before probe: %+v", before[0])
	}
	wantInstallDir := filepath.Join(customDir, "bailidesk")
	if before[0].InstallDir != wantInstallDir {
		t.Fatalf("got installDir %q, want %q", before[0].InstallDir, wantInstallDir)
	}

	// 2. After install: reflects installed and current bundled version.
	if res := InstallBundledSkill([]string{customDir}); len(res.Results) != 1 || !res.Results[0].OK {
		t.Fatalf("install failed: %+v", res)
	}
	after := InspectSkillInstallDirs([]string{customDir})
	if len(after) != 1 || !after[0].Installed || after[0].NeedsUpdate || after[0].InstalledVersion != skills.BailiDeskVersion {
		t.Fatalf("unexpected after probe: %+v", after)
	}

	// 3. Outdated version passed via direct bailidesk child normalizes without nesting.
	outdatedRoot := filepath.Join(base, "outdated-skills")
	outdatedSkillDir := filepath.Join(outdatedRoot, "bailidesk")
	if err := os.MkdirAll(outdatedSkillDir, 0o755); err != nil {
		t.Fatalf("mkdir outdated dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(outdatedSkillDir, "SKILL.md"), []byte("---\nname: bailidesk\nversion: 0.9.0\n---\nold"), 0o644); err != nil {
		t.Fatalf("write outdated SKILL.md: %v", err)
	}
	probed := InspectSkillInstallDirs([]string{outdatedSkillDir, outdatedRoot})
	if len(probed) != 1 {
		t.Fatalf("expected deduped 1 target, got %d: %+v", len(probed), probed)
	}
	if probed[0].RootDir != outdatedRoot || probed[0].InstallDir != outdatedSkillDir {
		t.Fatalf("expected normalized paths, got %+v", probed[0])
	}
	if !probed[0].Installed || !probed[0].NeedsUpdate || probed[0].InstalledVersion != "0.9.0" {
		t.Fatalf("expected installed & needsUpdate=true, got %+v", probed[0])
	}
}
