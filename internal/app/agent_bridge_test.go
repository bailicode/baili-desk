package app

import (
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/rs/zerolog"

	"github.com/bailicode/baili-desk/internal/agentbridge"
	"github.com/bailicode/baili-desk/internal/config"
	"github.com/bailicode/baili-desk/internal/modules"
	"github.com/bailicode/baili-desk/internal/store"
)

func newTestAppForAgentBridge(t *testing.T) (*App, string) {
	t.Helper()
	tmp := t.TempDir()
	st, err := store.Open(filepath.Join(tmp, "app.db"), nil)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })

	cfg := config.Default()
	a := New(
		cfg,
		zerolog.Nop(),
		nil, nil, nil, nil, nil, nil,
		st,
		nil, nil, nil, nil, nil, nil, nil,
		nil, nil, nil,
		modules.Default(),
	)
	runtimePath := filepath.Join(tmp, "mcp-runtime.json")
	srv := agentbridge.NewServer(agentbridge.Options{
		Store:              st,
		RuntimePath:        runtimePath,
		AppVersion:         "0.1.0-test",
		AppModules:         agentbridge.AppModulesToExpose(modules.Default()),
		PortConflictFinder: a.findAgentBridgePortConflict,
		RetryCount:         2,
		RetryDelay:         15 * time.Millisecond,
	})
	a.agentBridge = srv
	t.Cleanup(func() { a.stopAgentBridge() })
	return a, runtimePath
}

func TestAppAgentBridgeLifecycleModulesTokenAndConflict(t *testing.T) {
	a, runtimePath := newTestAppForAgentBridge(t)

	// Pick an unused port to avoid colliding with any real running BailiDesk instance.
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("pick free port: %v", err)
	}
	freePort := ln.Addr().(*net.TCPAddr).Port
	_ = ln.Close()

	cfg := agentbridge.DefaultConfig()
	cfg.Port = freePort
	cfg.PortPinned = false
	st, err := a.SaveAgentBridgeConfig(cfg)
	if err != nil {
		t.Fatalf("SaveAgentBridgeConfig: %v", err)
	}
	if !st.Running || st.BoundPort != freePort || !st.Config.PortPinned {
		t.Fatalf("unexpected running status: %+v", st)
	}
	if _, err := os.Stat(runtimePath); err != nil {
		t.Fatalf("expected runtime file created: %v", err)
	}

	// Token get & rotate.
	tok1, err := a.GetAgentBridgeToken()
	if err != nil || !strings.HasPrefix(tok1, agentbridge.TokenPrefix) {
		t.Fatalf("GetAgentBridgeToken: %q err=%v", tok1, err)
	}
	tok2, err := a.RotateAgentBridgeToken()
	if err != nil || tok2 == tok1 || !strings.HasPrefix(tok2, agentbridge.TokenPrefix) {
		t.Fatalf("RotateAgentBridgeToken: %q err=%v", tok2, err)
	}

	// Module sync disables notes immediately in EffectiveExpose.
	mods := modules.Default()
	mods.Notes = false
	a.syncAgentBridgeModules(mods)
	if eff := a.GetAgentBridgeStatus().EffectiveExpose; eff.Notes {
		t.Fatalf("expected notes disabled after syncAgentBridgeModules: %+v", eff)
	}

	// Skill install targets returns 7 standard entries.
	targets := a.ListSkillInstallTargets()
	if len(targets) != 7 {
		t.Fatalf("expected 7 skill targets, got %d", len(targets))
	}

	// Custom skill directory probing reflects install state before and after install.
	customDir := filepath.Join(t.TempDir(), "custom-skills")
	before := a.InspectSkillInstallDirs([]string{customDir})
	if len(before) != 1 || before[0].Installed {
		t.Fatalf("expected custom dir uninstalled before install: %+v", before)
	}
	if res := a.InstallBundledSkill([]string{customDir}); len(res.Results) != 1 || !res.Results[0].OK {
		t.Fatalf("InstallBundledSkill custom dir failed: %+v", res)
	}
	after := a.InspectSkillInstallDirs([]string{customDir})
	if len(after) != 1 || !after[0].Installed || after[0].NeedsUpdate {
		t.Fatalf("expected custom dir installed and up-to-date after install: %+v", after)
	}

	// Stop removes runtime file.
	a.stopAgentBridge()
	if _, err := os.Stat(runtimePath); !os.IsNotExist(err) {
		t.Fatalf("expected runtime file removed on stop")
	}

	// Conflict on pinned port does not drift config.
	blocker, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("blocker listen: %v", err)
	}
	defer func() { _ = blocker.Close() }()
	blockedPort := blocker.Addr().(*net.TCPAddr).Port

	conflictCfg := agentbridge.DefaultConfig()
	conflictCfg.Port = blockedPort
	conflictCfg.PortPinned = true
	conflictSt, err := a.SaveAgentBridgeConfig(conflictCfg)
	if err == nil {
		t.Fatalf("expected error on pinned port conflict")
	}
	if conflictSt.Running || conflictSt.Conflict == nil || conflictSt.Config.Port != blockedPort || !conflictSt.Config.PortPinned {
		t.Fatalf("unexpected conflict status: %+v", conflictSt)
	}
}
