package agentbridge

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/bailicode/baili-desk/skills"
)

const skillDirName = "bailidesk"

type agentSkillRoot struct {
	id      string
	label   string
	relPath string
}

var defaultAgentSkillRoots = []agentSkillRoot{
	{id: "agents", label: "Generic Agents (~/.agents/skills)", relPath: filepath.Join(".agents", "skills")},
	{id: "claude", label: "Claude Code (~/.claude/skills)", relPath: filepath.Join(".claude", "skills")},
	{id: "codex", label: "Codex (~/.codex/skills)", relPath: filepath.Join(".codex", "skills")},
	{id: "cursor", label: "Cursor (~/.cursor/skills)", relPath: filepath.Join(".cursor", "skills")},
	{id: "windsurf", label: "Windsurf (~/.windsurf/skills)", relPath: filepath.Join(".windsurf", "skills")},
	{id: "workbuddy", label: "WorkBuddy (~/.workbuddy/skills)", relPath: filepath.Join(".workbuddy", "skills")},
	{id: "workbuddy-ai", label: "WorkBuddy AI (~/.workbuddy-ai/skills)", relPath: filepath.Join(".workbuddy-ai", "skills")},
}

// ListSkillInstallTargets probes the standard agent skill directories under the user's home dir.
func ListSkillInstallTargets() []SkillInstallTarget {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return []SkillInstallTarget{}
	}
	return listSkillInstallTargetsWithHome(home)
}

func listSkillInstallTargetsWithHome(home string) []SkillInstallTarget {
	out := make([]SkillInstallTarget, 0, len(defaultAgentSkillRoots))
	for _, r := range defaultAgentSkillRoots {
		rootDir := filepath.Join(home, r.relPath)
		out = append(out, probeSkillInstallTarget(r.id, r.label, rootDir))
	}
	return out
}

// InspectSkillInstallDirs probes arbitrary custom skill directories on disk and returns
// their normalized paths plus real installed status and version.
func InspectSkillInstallDirs(dirs []string) []SkillInstallTarget {
	out := make([]SkillInstallTarget, 0, len(dirs))
	seen := map[string]bool{}
	for _, dir := range dirs {
		dir = strings.TrimSpace(dir)
		if dir == "" {
			continue
		}
		absDir, err := filepath.Abs(dir)
		if err != nil {
			continue
		}
		probed := probeSkillInstallTarget(fmt.Sprintf("custom-%d", len(out)+1), "", absDir)
		key := strings.ToLower(filepath.Clean(probed.RootDir))
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, probed)
	}
	return out
}

func probeSkillInstallTarget(id, label, rootDir string) SkillInstallTarget {
	bundled := skills.BailiDeskVersion
	cleanRoot := filepath.Clean(rootDir)
	installDir := filepath.Join(cleanRoot, skillDirName)
	if strings.EqualFold(filepath.Base(cleanRoot), skillDirName) {
		installDir = cleanRoot
		cleanRoot = filepath.Dir(cleanRoot)
	}
	rootExists := dirExists(cleanRoot)
	skillMDPath := filepath.Join(installDir, "SKILL.md")
	installed := fileExists(skillMDPath)
	installedVer := ""
	if installed {
		if raw, err := os.ReadFile(skillMDPath); err == nil {
			installedVer = parseSkillFrontmatterVersion(string(raw))
		}
	}
	needsUpdate := installed && bundled != "" && installedVer != bundled
	return SkillInstallTarget{
		ID:               id,
		Label:            label,
		RootDir:          cleanRoot,
		InstallDir:       installDir,
		RootExists:       rootExists,
		Installed:        installed,
		InstalledVersion: installedVer,
		BundledVersion:   bundled,
		NeedsUpdate:      needsUpdate,
	}
}

// InstallBundledSkill installs or updates the embedded bailidesk skill into each
// selected target root directory. It only writes `<target>/bailidesk/SKILL.md` and
// `<target>/bailidesk/scripts/bailidesk_query.py`, never touching sibling skills.
func InstallBundledSkill(targetDirs []string) SkillInstallResult {
	results := make([]SkillInstallItemResult, 0, len(targetDirs))
	seen := map[string]bool{}
	for _, dir := range targetDirs {
		dir = strings.TrimSpace(dir)
		if dir == "" {
			continue
		}
		absDir, err := filepath.Abs(dir)
		if err != nil {
			results = append(results, SkillInstallItemResult{
				TargetDir: dir,
				OK:        false,
				Error:     fmt.Sprintf("invalid path: %v", err),
			})
			continue
		}
		// Normalize duplicate entries.
		key := strings.ToLower(filepath.Clean(absDir))
		if seen[key] {
			continue
		}
		seen[key] = true
		results = append(results, installOneTarget(absDir))
	}
	return SkillInstallResult{Results: results}
}

func installOneTarget(targetRoot string) SkillInstallItemResult {
	// If the caller picked the bailidesk directory itself, avoid nesting bailidesk/bailidesk.
	installDir := filepath.Join(targetRoot, skillDirName)
	if strings.EqualFold(filepath.Base(filepath.Clean(targetRoot)), skillDirName) {
		installDir = filepath.Clean(targetRoot)
		targetRoot = filepath.Dir(installDir)
	}

	res := SkillInstallItemResult{
		TargetDir:  targetRoot,
		InstallDir: installDir,
	}

	files := []struct {
		src  string
		dst  string
		mode os.FileMode
	}{
		{src: "bailidesk/SKILL.md", dst: filepath.Join(installDir, "SKILL.md"), mode: 0o644},
		{src: "bailidesk/scripts/bailidesk_query.py", dst: filepath.Join(installDir, "scripts", "bailidesk_query.py"), mode: 0o755},
	}

	written := make([]string, 0, len(files))
	for _, f := range files {
		data, err := fs.ReadFile(skills.BailiDeskFS, f.src)
		if err != nil {
			res.OK = false
			res.Error = fmt.Sprintf("read embedded %s: %v", f.src, err)
			return res
		}
		if err := os.MkdirAll(filepath.Dir(f.dst), 0o755); err != nil {
			res.OK = false
			res.Error = fmt.Sprintf("mkdir %s: %v", filepath.Dir(f.dst), err)
			return res
		}
		if err := writeFileAtomic(f.dst, data, f.mode); err != nil {
			res.OK = false
			res.Error = fmt.Sprintf("write %s: %v", f.dst, err)
			return res
		}
		written = append(written, f.dst)
	}

	res.OK = true
	res.FilesWritten = written
	return res
}

func writeFileAtomic(path string, data []byte, mode os.FileMode) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".skill-install-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpPath)
		return err
	}
	if err := tmp.Chmod(mode); err != nil {
		_ = err // best-effort on Windows
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	if err := os.Rename(tmpPath, path); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	return nil
}

// parseSkillFrontmatterVersion extracts `version:` from YAML frontmatter of SKILL.md.
func parseSkillFrontmatterVersion(content string) string {
	content = strings.ReplaceAll(content, "\r\n", "\n")
	if !strings.HasPrefix(content, "---\n") {
		return ""
	}
	end := strings.Index(content[4:], "\n---")
	if end < 0 {
		return ""
	}
	fm := content[4 : 4+end]
	for _, line := range strings.Split(fm, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "version:") {
			val := strings.TrimSpace(strings.TrimPrefix(trimmed, "version:"))
			val = strings.Trim(val, `"'`)
			return val
		}
	}
	return ""
}

func dirExists(path string) bool {
	fi, err := os.Stat(path)
	return err == nil && fi.IsDir()
}

func fileExists(path string) bool {
	fi, err := os.Stat(path)
	return err == nil && !fi.IsDir()
}
