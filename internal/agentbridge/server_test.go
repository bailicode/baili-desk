package agentbridge

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func startTestServer(t *testing.T, authEnabled bool) (*Server, string, string) {
	t.Helper()
	st := openTestStore(t)
	fac, _ := setupTestFacade(t)
	runtimePath := filepath.Join(t.TempDir(), "mcp-runtime.json")

	srv := NewServer(Options{
		Store:       st,
		Facade:      fac,
		RuntimePath: runtimePath,
		AppVersion:  "0.1.0-test",
		AppModules:  ExposeConfig{Notes: true, TrendShift: true, AINews: true, Todo: true, Invest: true},
		RetryCount:  2,
		RetryDelay:  20 * time.Millisecond,
	})

	cfg := DefaultConfig()
	cfg.PortPinned = false
	cfg.AuthEnabled = authEnabled
	// Use an ephemeral free port via first-launch probe fallback? Better: bind directly on an unused port.
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("pick free port: %v", err)
	}
	freePort := ln.Addr().(*net.TCPAddr).Port
	_ = ln.Close()
	cfg.Port = freePort

	if err := srv.Start(cfg); err != nil {
		t.Fatalf("srv.Start: %v", err)
	}
	t.Cleanup(func() { _ = srv.Stop(context.Background()) })

	stSnap := srv.Status()
	return srv, stSnap.BaseURL, runtimePath
}

func TestPortPinningAutoAllocAndConflictNonDrift(t *testing.T) {
	st := openTestStore(t)
	runtimePath := filepath.Join(t.TempDir(), "mcp-runtime.json")

	// Occupy a test port to simulate conflict.
	blocker, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("blocker listen: %v", err)
	}
	defer func() { _ = blocker.Close() }()
	blockedPort := blocker.Addr().(*net.TCPAddr).Port

	var finderCalledWith int
	srv := NewServer(Options{
		Store:       st,
		RuntimePath: runtimePath,
		AppVersion:  "0.1.0-test",
		AppModules:  ExposeConfig{Notes: true, TrendShift: true, AINews: true, Todo: true, Invest: false},
		RetryCount:  2,
		RetryDelay:  15 * time.Millisecond,
		PortConflictFinder: func(port int) *PortConflict {
			finderCalledWith = port
			return &PortConflict{Port: port, PID: 4242, Process: "blocker.exe", Path: `C:\blocker.exe`, Message: "occupied"}
		},
	})

	// 1. First launch (PortPinned=false) on occupied port -> auto-allocates & pins a free port.
	cfg := DefaultConfig()
	cfg.Port = blockedPort
	cfg.PortPinned = false
	if err := srv.Start(cfg); err != nil {
		t.Fatalf("first launch auto-alloc failed: %v", err)
	}
	snap := srv.Status()
	if !snap.Running || !snap.AutoAllocatedPort || !snap.Config.PortPinned || snap.BoundPort == blockedPort {
		t.Fatalf("unexpected first-launch auto-alloc status: %+v", snap)
	}
	persisted := LoadConfig(st)
	if !persisted.PortPinned || persisted.Port != snap.BoundPort {
		t.Fatalf("expected persisted pinned port %d, got %+v", snap.BoundPort, persisted)
	}
	if _, err := os.Stat(runtimePath); err != nil {
		t.Fatalf("expected runtime file created on start: %v", err)
	}
	_ = srv.Stop(context.Background())
	if _, err := os.Stat(runtimePath); !os.IsNotExist(err) {
		t.Fatalf("expected runtime file removed on stop")
	}

	// 2. Already pinned port occupied -> MUST NOT drift or overwrite config!
	pinnedCfg := DefaultConfig()
	pinnedCfg.Port = blockedPort
	pinnedCfg.PortPinned = true
	if err := SaveConfig(st, pinnedCfg); err != nil {
		t.Fatalf("SaveConfig pinned: %v", err)
	}
	if err := srv.Start(pinnedCfg); err == nil {
		t.Fatalf("expected pinned conflict error")
	}
	conflictSnap := srv.Status()
	if conflictSnap.Running || conflictSnap.Conflict == nil || conflictSnap.Conflict.PID != 4242 || finderCalledWith != blockedPort {
		t.Fatalf("unexpected conflict status: %+v", conflictSnap)
	}
	if conflictSnap.Config.Port != blockedPort || !conflictSnap.Config.PortPinned {
		t.Fatalf("pinned config drifted on conflict: %+v", conflictSnap.Config)
	}
	if after := LoadConfig(st); after.Port != blockedPort || !after.PortPinned {
		t.Fatalf("persisted config overwritten on conflict: %+v", after)
	}

	// 3. Release blocker and RetryBind succeeds on the exact pinned port.
	_ = blocker.Close()
	if err := srv.RetryBind(); err != nil {
		t.Fatalf("RetryBind failed after releasing port: %v", err)
	}
	if !srv.Status().Running || srv.Status().BoundPort != blockedPort {
		t.Fatalf("expected RetryBind on original port %d, got %+v", blockedPort, srv.Status())
	}

	// 4. AllocateNewPort explicitly moves & pins a different port.
	if err := srv.AllocateNewPort(); err != nil {
		t.Fatalf("AllocateNewPort: %v", err)
	}
	if !srv.Status().Running || !srv.Status().Config.PortPinned {
		t.Fatalf("expected running & pinned after AllocateNewPort: %+v", srv.Status())
	}
	_ = srv.Stop(context.Background())
}

func TestSecurityMiddlewareHostOriginAuthAndBodyLimit(t *testing.T) {
	srv, baseURL, _ := startTestServer(t, true)
	tok, err := srv.GetToken()
	if err != nil {
		t.Fatalf("GetToken: %v", err)
	}

	client := &http.Client{Timeout: 3 * time.Second}

	// Exempt endpoints work without Bearer token.
	for _, path := range []string{"/health", "/.well-known/bailidesk", "/openapi.json", "/docs"} {
		resp, err := client.Get(baseURL + path)
		if err != nil {
			t.Fatalf("GET %s: %v", path, err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("GET %s status=%d, want 200", path, resp.StatusCode)
		}
	}

	// Bad Host header -> 403.
	req, _ := http.NewRequest(http.MethodGet, baseURL+"/health", nil)
	req.Host = "evil.example.com"
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("evil host req: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for evil Host, got %d", resp.StatusCode)
	}

	// Bad Origin header -> 403.
	req, _ = http.NewRequest(http.MethodGet, baseURL+"/health", nil)
	req.Header.Set("Origin", "https://evil.example.com")
	resp, err = client.Do(req)
	if err != nil {
		t.Fatalf("evil origin req: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for evil Origin, got %d", resp.StatusCode)
	}

	// Allowed wails:// Origin -> 200.
	req, _ = http.NewRequest(http.MethodGet, baseURL+"/health", nil)
	req.Header.Set("Origin", "wails://wails.localhost")
	resp, err = client.Do(req)
	if err != nil {
		t.Fatalf("wails origin req: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 for wails Origin, got %d", resp.StatusCode)
	}

	// Protected REST without token -> 401.
	resp, err = client.Get(baseURL + "/api/v1/overview")
	if err != nil {
		t.Fatalf("unauth overview: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 without token, got %d", resp.StatusCode)
	}

	// Protected REST with wrong token -> 401.
	req, _ = http.NewRequest(http.MethodGet, baseURL+"/api/v1/overview", nil)
	req.Header.Set("Authorization", "Bearer bd_wrongtoken")
	resp, err = client.Do(req)
	if err != nil {
		t.Fatalf("wrong token overview: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 with wrong token, got %d", resp.StatusCode)
	}

	// Protected REST with valid token + X-BailiDesk-Client-Id -> 200.
	req, _ = http.NewRequest(http.MethodGet, baseURL+"/api/v1/overview", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	req.Header.Set("X-BailiDesk-Client-Id", "unit-test-client")
	resp, err = client.Do(req)
	if err != nil {
		t.Fatalf("auth overview: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 with valid token, got %d", resp.StatusCode)
	}
	if srv.LastClientID() != "unit-test-client" {
		t.Fatalf("expected captured client ID, got %q", srv.LastClientID())
	}

	// Read-only enforcement: POST on /api/v1/notes -> 405.
	req, _ = http.NewRequest(http.MethodPost, baseURL+"/api/v1/notes", bytes.NewBufferString("{}"))
	req.Header.Set("Authorization", "Bearer "+tok)
	resp, err = client.Do(req)
	if err != nil {
		t.Fatalf("POST notes: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405 for POST /api/v1/notes, got %d", resp.StatusCode)
	}

	// Body > 1 MiB on /mcp -> 413.
	oversized := fmt.Sprintf(`{"jsonrpc":"2.0","id":1,"method":"ping","params":{"pad":"%s"}}`, string(bytes.Repeat([]byte("a"), maxRequestBodyBytes+100)))
	req, _ = http.NewRequest(http.MethodPost, baseURL+"/mcp", bytes.NewBufferString(oversized))
	req.Header.Set("Authorization", "Bearer "+tok)
	req.Header.Set("Content-Type", "application/json")
	resp, err = client.Do(req)
	if err != nil {
		t.Fatalf("oversized mcp: %v", err)
	}
	var errResp map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&errResp)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusRequestEntityTooLarge {
		t.Fatalf("expected 413 for oversized body, got %d (%+v)", resp.StatusCode, errResp)
	}
}
