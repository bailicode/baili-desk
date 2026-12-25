package agentbridge

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/bailicode/baili-desk/internal/store"
)

const maxRequestBodyBytes = 1 << 20 // 1 MiB

// Options configures a Server instance.
type Options struct {
	Store              *store.Store
	Facade             *Facade
	RuntimePath        string
	AppVersion         string
	AppModules         ExposeConfig
	PortConflictFinder func(port int) *PortConflict
	RetryCount         int
	RetryDelay         time.Duration
}

// Server hosts the loopback-only Agent Bridge HTTP server (MCP + REST + OpenAPI + offline docs).
type Server struct {
	mu                 sync.Mutex
	store              *store.Store
	facade             *Facade
	runtimePath        string
	appVersion         string
	appModules         ExposeConfig
	portConflictFinder func(port int) *PortConflict
	retryCount         int
	retryDelay         time.Duration

	cfg               Config
	running           bool
	boundPort         int
	autoAllocatedPort bool
	lastError         string
	conflict          *PortConflict
	startedAt         time.Time
	token             string
	lastClientID      string

	ln  net.Listener
	srv *http.Server
}

// NewServer constructs a new Server without binding a port yet.
func NewServer(opts Options) *Server {
	retryCount := opts.RetryCount
	if retryCount <= 0 {
		retryCount = 3
	}
	retryDelay := opts.RetryDelay
	if retryDelay <= 0 {
		retryDelay = 300 * time.Millisecond
	}
	facade := opts.Facade
	if facade == nil {
		facade = NewFacade(Services{}, opts.AppModules, DefaultConfig().Expose)
	}
	s := &Server{
		store:              opts.Store,
		facade:             facade,
		runtimePath:        opts.RuntimePath,
		appVersion:         opts.AppVersion,
		appModules:         opts.AppModules,
		portConflictFinder: opts.PortConflictFinder,
		retryCount:         retryCount,
		retryDelay:         retryDelay,
		cfg:                DefaultConfig(),
	}
	if opts.Store != nil {
		if tok, ok, err := opts.Store.GetSecret(store.SecretAgentBridgeToken); err == nil && ok {
			s.token = strings.TrimSpace(tok)
		}
	}
	return s
}

// Start applies cfg, binds a loopback listener according to the port-pinning rules,
// and writes ~/.bailidesk/mcp-runtime.json atomically.
func (s *Server) Start(cfg Config) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.startLocked(cfg)
}

func (s *Server) startLocked(cfg Config) error {
	cfg = cfg.Normalize()
	s.cfg = cfg
	s.facade.SetPermissions(s.appModules, cfg.Expose)
	s.stopLocked(context.Background())
	s.conflict = nil
	s.lastError = ""
	s.autoAllocatedPort = false

	// Ensure a token exists whenever auth is enabled.
	if cfg.AuthEnabled && s.token == "" && s.store != nil {
		tok, err := LoadOrCreateToken(s.store)
		if err != nil {
			s.lastError = err.Error()
			return err
		}
		s.token = tok
	}

	if !cfg.Enabled {
		return nil
	}

	ln, boundPort, autoAlloc, updatedCfg, conflict, err := s.bindLocked(cfg)
	if err != nil {
		s.running = false
		s.boundPort = 0
		s.lastError = err.Error()
		s.conflict = conflict
		removeRuntimeFile(s.runtimePath)
		return err
	}

	if updatedCfg != s.cfg {
		s.cfg = updatedCfg
		if s.store != nil {
			_ = SaveConfig(s.store, updatedCfg)
		}
	}

	s.ln = ln
	s.boundPort = boundPort
	s.autoAllocatedPort = autoAlloc
	s.running = true
	s.startedAt = time.Now().UTC()
	s.lastError = ""
	s.conflict = nil

	handler := s.buildHandler(boundPort)
	srv := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	s.srv = srv

	if err := writeRuntimeFile(s.runtimePath, buildRuntimeInfo(s.appVersion, boundPort, s.cfg.AuthEnabled, s.startedAt)); err != nil {
		// Non-fatal to serving, but surface in LastError.
		s.lastError = err.Error()
	}

	go func() {
		if serveErr := srv.Serve(ln); serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
			s.mu.Lock()
			if s.srv == srv {
				s.running = false
				s.lastError = serveErr.Error()
				removeRuntimeFile(s.runtimePath)
			}
			s.mu.Unlock()
		}
	}()

	return nil
}

func (s *Server) bindLocked(cfg Config) (net.Listener, int, bool, Config, *PortConflict, error) {
	if !cfg.PortPinned {
		// First launch: try DefaultPort (23618) first.
		target := cfg.Port
		if target < MinPort || target > MaxPort {
			target = DefaultPort
		}
		if ln, err := net.Listen("tcp4", fmt.Sprintf("%s:%d", BindHost, target)); err == nil {
			cfg.Port = target
			cfg.PortPinned = true
			return ln, target, false, cfg, nil, nil
		}
		// Occupied on first launch: probe 23619..23699.
		for p := PortProbeStart; p <= PortProbeEnd; p++ {
			if ln, err := net.Listen("tcp4", fmt.Sprintf("%s:%d", BindHost, p)); err == nil {
				cfg.Port = p
				cfg.PortPinned = true
				return ln, p, true, cfg, nil, nil
			}
		}
		// Last resort: OS ephemeral port.
		ln, err := net.Listen("tcp4", fmt.Sprintf("%s:0", BindHost))
		if err != nil {
			return nil, 0, false, cfg, nil, fmt.Errorf("failed to bind any loopback port: %w", err)
		}
		bound := ln.Addr().(*net.TCPAddr).Port
		cfg.Port = bound
		cfg.PortPinned = true
		return ln, bound, true, cfg, nil, nil
	}

	// Already pinned: retry N times and NEVER silently drift or overwrite config!
	var lastErr error
	addr := fmt.Sprintf("%s:%d", BindHost, cfg.Port)
	for i := 0; i < s.retryCount; i++ {
		ln, err := net.Listen("tcp4", addr)
		if err == nil {
			return ln, cfg.Port, false, cfg, nil, nil
		}
		lastErr = err
		if i+1 < s.retryCount {
			time.Sleep(s.retryDelay)
		}
	}

	var conflict *PortConflict
	if s.portConflictFinder != nil {
		conflict = s.portConflictFinder(cfg.Port)
	}
	if conflict == nil {
		conflict = &PortConflict{
			Port:    cfg.Port,
			Message: fmt.Sprintf("Port %d is already in use", cfg.Port),
		}
	}
	return nil, 0, false, cfg, conflict, fmt.Errorf("pinned port %d is unavailable: %w", cfg.Port, lastErr)
}

// Reload applies a new Config (restarting only when enabled/port changes).
func (s *Server) Reload(cfg Config) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	cfg = cfg.Normalize()
	if s.store != nil {
		if err := SaveConfig(s.store, cfg); err != nil {
			return err
		}
	}
	sameBind := s.running && cfg.Enabled && s.cfg.Enabled && cfg.Port == s.boundPort && cfg.PortPinned == s.cfg.PortPinned
	s.cfg = cfg
	s.facade.SetPermissions(s.appModules, cfg.Expose)

	if cfg.AuthEnabled && s.token == "" && s.store != nil {
		tok, err := LoadOrCreateToken(s.store)
		if err != nil {
			s.lastError = err.Error()
			return err
		}
		s.token = tok
	}

	if sameBind {
		// Refresh runtime file metadata (e.g., authRequired changed).
		if err := writeRuntimeFile(s.runtimePath, buildRuntimeInfo(s.appVersion, s.boundPort, s.cfg.AuthEnabled, s.startedAt)); err != nil {
			s.lastError = err.Error()
		}
		return nil
	}
	return s.startLocked(cfg)
}

// RetryBind retries binding the currently pinned port without changing config.
func (s *Server) RetryBind() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.startLocked(s.cfg)
}

// AllocateNewPort explicitly probes a new free port, binds it, pins it, and persists config.
func (s *Server) AllocateNewPort() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	nextCfg := s.cfg
	nextCfg.Enabled = true
	nextCfg.PortPinned = false
	// If the current pinned port failed, start probing from DefaultPort+1 unless DefaultPort itself differs.
	if nextCfg.Port == DefaultPort {
		nextCfg.Port = PortProbeStart
	} else {
		nextCfg.Port = DefaultPort
	}
	return s.startLocked(nextCfg)
}

// UpdateAppModules updates the ADR-0009 app module switches in real time.
func (s *Server) UpdateAppModules(mods ExposeConfig) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.appModules = mods
	s.facade.SetPermissions(mods, s.cfg.Expose)
}

// GetToken returns the plaintext bearer token (creating one if absent in store).
func (s *Server) GetToken() (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.token != "" {
		return s.token, nil
	}
	if s.store == nil {
		return "", errors.New("store is unavailable")
	}
	tok, err := LoadOrCreateToken(s.store)
	if err != nil {
		return "", err
	}
	s.token = tok
	return tok, nil
}

// RotateToken generates, stores (encrypted), and activates a new bearer token immediately.
func (s *Server) RotateToken() (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.store == nil {
		return "", errors.New("store is unavailable")
	}
	tok, err := RotateToken(s.store)
	if err != nil {
		return "", err
	}
	s.token = tok
	return tok, nil
}

// Stop shuts down the HTTP listener gracefully and removes ~/.bailidesk/mcp-runtime.json.
func (s *Server) Stop(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.stopLocked(ctx)
}

func (s *Server) stopLocked(ctx context.Context) error {
	var err error
	if s.srv != nil {
		if ctx == nil {
			var cancel context.CancelFunc
			ctx, cancel = context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
		}
		err = s.srv.Shutdown(ctx)
		s.srv = nil
	}
	if s.ln != nil {
		_ = s.ln.Close()
		s.ln = nil
	}
	s.running = false
	s.boundPort = 0
	removeRuntimeFile(s.runtimePath)
	return err
}

// Status returns a snapshot safe to serialize to Wails frontend.
func (s *Server) Status() Status {
	s.mu.Lock()
	defer s.mu.Unlock()
	eff := EffectiveExpose(s.appModules, s.cfg.Expose)
	st := Status{
		Config:            s.cfg,
		EffectiveExpose:   eff,
		AppModules:        s.appModules,
		Running:           s.running,
		BoundPort:         s.boundPort,
		HasToken:          s.token != "",
		TokenPreview:      TokenPreview(s.token),
		AutoAllocatedPort: s.autoAllocatedPort,
		LastError:         s.lastError,
		Conflict:          s.conflict,
		Tools:             EnabledToolSummaries(eff),
	}
	if s.running && s.boundPort > 0 {
		base := fmt.Sprintf("http://%s:%d", BindHost, s.boundPort)
		st.BaseURL = base
		st.MCPURL = base + "/mcp"
		st.DocsURL = base + "/docs"
		st.OpenAPIURL = base + "/openapi.json"
	}
	return st
}

// LastClientID returns the most recently observed X-BailiDesk-Client-Id header.
func (s *Server) LastClientID() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.lastClientID
}

// buildHandler wires all routes behind strict loopback security middleware.
func (s *Server) buildHandler(port int) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", s.handleHealth)
	mux.HandleFunc("/.well-known/bailidesk", s.handleWellKnown)
	mux.HandleFunc("/openapi.json", s.handleOpenAPI)
	mux.HandleFunc("/docs", s.handleDocs)
	mux.HandleFunc("/mcp", s.handleMCP)
	mux.HandleFunc("/api/v1/", s.handleREST)
	return s.securityMiddleware(port, mux)
}

func (s *Server) securityMiddleware(port int, next http.Handler) http.Handler {
	allowedHosts := map[string]bool{
		fmt.Sprintf("127.0.0.1:%d", port): true,
		fmt.Sprintf("localhost:%d", port): true,
		fmt.Sprintf("[::1]:%d", port):     true,
	}
	allowedOrigins := map[string]bool{
		fmt.Sprintf("http://127.0.0.1:%d", port): true,
		fmt.Sprintf("http://localhost:%d", port): true,
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Security response headers.
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Frame-Options", "DENY")

		// Record optional client identifier header.
		if cid := strings.TrimSpace(r.Header.Get("X-BailiDesk-Client-Id")); cid != "" {
			if len(cid) > 128 {
				cid = cid[:128]
			}
			s.mu.Lock()
			s.lastClientID = cid
			s.mu.Unlock()
		}

		// 1. Strict Host header check (prevents DNS rebinding attacks).
		host := strings.ToLower(strings.TrimSpace(r.Host))
		if !allowedHosts[host] {
			writeJSONError(w, http.StatusForbidden, "FORBIDDEN_HOST", "Host header is not allowed")
			return
		}

		// 2. Strict Origin header check (allows empty for non-browser CLI/MCP clients).
		origin := strings.TrimSpace(r.Header.Get("Origin"))
		originLower := strings.ToLower(origin)
		if origin != "" && !allowedOrigins[originLower] && !strings.HasPrefix(originLower, "wails://") {
			writeJSONError(w, http.StatusForbidden, "FORBIDDEN_ORIGIN", "Origin header is not allowed")
			return
		}
		if origin != "" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, Accept, Mcp-Session-Id, X-BailiDesk-Client-Id")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		// 3. Optional Bearer Token auth (exempt discovery & docs endpoints).
		exempt := r.Method == http.MethodGet && (r.URL.Path == "/health" ||
			r.URL.Path == "/.well-known/bailidesk" ||
			r.URL.Path == "/openapi.json" ||
			r.URL.Path == "/docs")
		if !exempt {
			s.mu.Lock()
			authEnabled := s.cfg.AuthEnabled
			expected := s.token
			s.mu.Unlock()
			if authEnabled {
				if !checkBearerToken(r.Header.Get("Authorization"), expected) {
					w.Header().Set("WWW-Authenticate", `Bearer realm="BailiDesk"`)
					writeJSONError(w, http.StatusUnauthorized, "AUTH_REQUIRED", "Valid Bearer token is required")
					return
				}
			}
		}

		// 4. Enforce 1 MiB request body limit.
		if r.Body != nil {
			r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)
		}

		next.ServeHTTP(w, r)
	})
}

func checkBearerToken(header, expected string) bool {
	if expected == "" {
		return false
	}
	const prefix = "Bearer "
	if len(header) <= len(prefix) || !strings.EqualFold(header[:len(prefix)], prefix) {
		return false
	}
	got := strings.TrimSpace(header[len(prefix):])
	if got == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(got), []byte(expected)) == 1
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
}

func writeJSONError(w http.ResponseWriter, status int, code, msg string) {
	writeJSON(w, status, map[string]any{
		"error":   code,
		"message": msg,
	})
}
