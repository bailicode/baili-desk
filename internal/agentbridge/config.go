// Package agentbridge provides a strictly read-only, loopback-only local HTTP
// gateway exposing BailiDesk knowledge over Streamable HTTP MCP (/mcp),
// REST (/api/v1/*), OpenAPI 3.1.0 (/openapi.json), and an offline HTML docs
// page (/docs), plus a multi-directory Skill installer.
package agentbridge

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/bailicode/baili-desk/internal/modules"
	"github.com/bailicode/baili-desk/internal/store"
)

const (
	// DefaultPort is the fixed preferred loopback port for the BailiDesk Agent Bridge.
	DefaultPort = 23618
	// PortProbeStart is the first fallback port tried on initial launch when DefaultPort is occupied.
	PortProbeStart = 23619
	// PortProbeEnd is the last fallback port tried on initial launch before falling back to :0.
	PortProbeEnd = 23699
	// MinPort is the lowest user-configurable TCP port.
	MinPort = 1024
	// MaxPort is the highest valid TCP port.
	MaxPort = 65535
	// TokenPrefix identifies BailiDesk Agent Bridge bearer tokens.
	TokenPrefix = "bd_"
	// RuntimeSchemaVersion versions the ~/.bailidesk/mcp-runtime.json schema.
	RuntimeSchemaVersion = 1
	// BindHost is hardcoded to IPv4 loopback so the gateway never listens on LAN/WAN.
	BindHost = "127.0.0.1"
)

// ExposeConfig controls which data domains the Agent Bridge may expose.
// Effective exposure is always gated by the logical AND with app-level ADR-0009 modules.
type ExposeConfig struct {
	Notes      bool `json:"notes"`
	TrendShift bool `json:"trendshift"`
	AINews     bool `json:"ainews"`
	Todo       bool `json:"todo"`
	Invest     bool `json:"invest"`
}

// Config is the persisted configuration stored under store.SettingAgentBridge.
type Config struct {
	Enabled     bool         `json:"enabled"`
	Port        int          `json:"port"`
	PortPinned  bool         `json:"portPinned"`
	AuthEnabled bool         `json:"authEnabled"`
	ReadOnly    bool         `json:"readOnly"`
	Expose      ExposeConfig `json:"expose"`
}

// PortConflict describes the process occupying a pinned Agent Bridge port.
type PortConflict struct {
	Port    int    `json:"port"`
	PID     int    `json:"pid"`
	Process string `json:"process"`
	Path    string `json:"path,omitempty"`
	Message string `json:"message"`
}

// ToolSummary describes one exposed MCP tool and its matching REST route.
type ToolSummary struct {
	Name        string `json:"name"`
	Module      string `json:"module"`
	Description string `json:"description"`
	RestPath    string `json:"restPath"`
}

// Status is the full runtime snapshot returned to Settings UI and health checks.
type Status struct {
	Config            Config        `json:"config"`
	EffectiveExpose   ExposeConfig  `json:"effectiveExpose"`
	AppModules        ExposeConfig  `json:"appModules"`
	Running           bool          `json:"running"`
	BoundPort         int           `json:"boundPort"`
	BaseURL           string        `json:"baseUrl"`
	MCPURL            string        `json:"mcpUrl"`
	DocsURL           string        `json:"docsUrl"`
	OpenAPIURL        string        `json:"openApiUrl"`
	HasToken          bool          `json:"hasToken"`
	TokenPreview      string        `json:"tokenPreview"`
	AutoAllocatedPort bool          `json:"autoAllocatedPort"`
	LastError         string        `json:"lastError"`
	Conflict          *PortConflict `json:"conflict,omitempty"`
	Tools             []ToolSummary `json:"tools"`
}

// RuntimeInfo is atomically written to ~/.bailidesk/mcp-runtime.json while running
// and removed cleanly on stop/shutdown.
type RuntimeInfo struct {
	SchemaVersion int    `json:"schemaVersion"`
	App           string `json:"app"`
	Version       string `json:"version"`
	PID           int    `json:"pid"`
	Host          string `json:"host"`
	Port          int    `json:"port"`
	BaseURL       string `json:"baseUrl"`
	MCPURL        string `json:"mcpUrl"`
	DocsURL       string `json:"docsUrl"`
	AuthRequired  bool   `json:"authRequired"`
	ReadOnly      bool   `json:"readOnly"`
	StartedAt     string `json:"startedAt"`
}

// SkillInstallTarget describes one detected or custom AI agent skills directory.
type SkillInstallTarget struct {
	ID               string `json:"id"`
	Label            string `json:"label"`
	RootDir          string `json:"rootDir"`
	InstallDir       string `json:"installDir"`
	RootExists       bool   `json:"rootExists"`
	Installed        bool   `json:"installed"`
	InstalledVersion string `json:"installedVersion"`
	BundledVersion   string `json:"bundledVersion"`
	NeedsUpdate      bool   `json:"needsUpdate"`
}

// SkillInstallItemResult reports the install outcome for one target directory.
type SkillInstallItemResult struct {
	TargetDir    string   `json:"targetDir"`
	InstallDir   string   `json:"installDir"`
	OK           bool     `json:"ok"`
	Error        string   `json:"error,omitempty"`
	FilesWritten []string `json:"filesWritten,omitempty"`
}

// SkillInstallResult aggregates outcomes across all selected directories.
type SkillInstallResult struct {
	Results []SkillInstallItemResult `json:"results"`
}

// DefaultConfig returns the safe defaults for a fresh installation.
// Invest is intentionally disabled by default because holdings are sensitive.
func DefaultConfig() Config {
	return Config{
		Enabled:     true,
		Port:        DefaultPort,
		PortPinned:  false,
		AuthEnabled: false,
		ReadOnly:    true,
		Expose: ExposeConfig{
			Notes:      true,
			TrendShift: true,
			AINews:     true,
			Todo:       true,
			Invest:     false,
		},
	}
}

// Normalize enforces invariants (valid port range, read-only locked true).
func (c Config) Normalize() Config {
	if c.Port < MinPort || c.Port > MaxPort {
		c.Port = DefaultPort
	}
	c.ReadOnly = true
	return c
}

// AppModulesToExpose extracts the 5 bridge-relevant ADR-0009 module switches.
func AppModulesToExpose(m modules.Config) ExposeConfig {
	return ExposeConfig{
		Notes:      m.Notes,
		TrendShift: m.TrendShift,
		AINews:     m.AINews,
		Todo:       m.Todo,
		Invest:     m.Invest,
	}
}

// EffectiveExpose returns the effective permission mask: appModules AND bridgeExpose.
func EffectiveExpose(appMods, bridgeExpose ExposeConfig) ExposeConfig {
	return ExposeConfig{
		Notes:      appMods.Notes && bridgeExpose.Notes,
		TrendShift: appMods.TrendShift && bridgeExpose.TrendShift,
		AINews:     appMods.AINews && bridgeExpose.AINews,
		Todo:       appMods.Todo && bridgeExpose.Todo,
		Invest:     appMods.Invest && bridgeExpose.Invest,
	}
}

// ModuleEnabled checks whether the named module is enabled in the ExposeConfig.
// Empty or "core" means cross-module endpoints like overview/search which are
// allowed as long as the bridge itself is running.
func (e ExposeConfig) ModuleEnabled(mod string) bool {
	switch strings.ToLower(strings.TrimSpace(mod)) {
	case "", "core":
		return true
	case "notes":
		return e.Notes
	case "trendshift", "trends", "favorites":
		return e.TrendShift
	case "ainews":
		return e.AINews
	case "todo", "todos", "checkin", "checkins", "countdown", "countdowns":
		return e.Todo
	case "invest", "stock":
		return e.Invest
	default:
		return false
	}
}

// LoadConfig loads Config from store settings, falling back to DefaultConfig when absent or corrupt.
func LoadConfig(st *store.Store) Config {
	def := DefaultConfig()
	if st == nil {
		return def
	}
	raw, ok, err := st.GetSetting(store.SettingAgentBridge)
	if err != nil || !ok || strings.TrimSpace(raw) == "" {
		return def
	}
	cfg := def
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
		return def
	}
	return cfg.Normalize()
}

// SaveConfig persists Config to store settings after normalization.
func SaveConfig(st *store.Store, cfg Config) error {
	cfg = cfg.Normalize()
	if st == nil {
		return nil
	}
	raw, err := json.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("marshal agentbridge config: %w", err)
	}
	return st.PutSetting(store.SettingAgentBridge, string(raw))
}

// GenerateToken creates a cryptographically random bearer token: "bd_" + 64 lowercase hex chars.
func GenerateToken() (string, error) {
	var buf [32]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "", fmt.Errorf("generate token: %w", err)
	}
	return TokenPrefix + hex.EncodeToString(buf[:]), nil
}

// LoadOrCreateToken reads the encrypted bearer token from store secrets, creating and storing one if missing.
func LoadOrCreateToken(st *store.Store) (string, error) {
	if st == nil {
		return "", errors.New("store is nil")
	}
	tok, ok, err := st.GetSecret(store.SecretAgentBridgeToken)
	if err != nil {
		return "", err
	}
	if ok && strings.TrimSpace(tok) != "" {
		return strings.TrimSpace(tok), nil
	}
	return RotateToken(st)
}

// RotateToken generates a brand new bearer token and persists it encrypted in store secrets.
func RotateToken(st *store.Store) (string, error) {
	if st == nil {
		return "", errors.New("store is nil")
	}
	tok, err := GenerateToken()
	if err != nil {
		return "", err
	}
	if err := st.PutSecret(store.SecretAgentBridgeToken, tok); err != nil {
		return "", err
	}
	return tok, nil
}

// TokenPreview returns a masked display string safe for UI status snapshots.
func TokenPreview(tok string) string {
	tok = strings.TrimSpace(tok)
	if tok == "" {
		return ""
	}
	if len(tok) <= 12 {
		return tok[:min(4, len(tok))] + "…"
	}
	return tok[:7] + "…" + tok[len(tok)-4:]
}

func buildRuntimeInfo(version string, port int, authRequired bool, startedAt time.Time) RuntimeInfo {
	base := fmt.Sprintf("http://%s:%d", BindHost, port)
	return RuntimeInfo{
		SchemaVersion: RuntimeSchemaVersion,
		App:           "BailiDesk",
		Version:       version,
		PID:           os.Getpid(),
		Host:          BindHost,
		Port:          port,
		BaseURL:       base,
		MCPURL:        base + "/mcp",
		DocsURL:       base + "/docs",
		AuthRequired:  authRequired,
		ReadOnly:      true,
		StartedAt:     startedAt.UTC().Format(time.RFC3339),
	}
}

func writeRuntimeFile(path string, info RuntimeInfo) error {
	if path == "" {
		return nil
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("mkdir runtime dir: %w", err)
	}
	data, err := json.MarshalIndent(info, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal runtime info: %w", err)
	}
	tmp, err := os.CreateTemp(dir, ".mcp-runtime-*.tmp")
	if err != nil {
		return fmt.Errorf("create temp runtime file: %w", err)
	}
	tmpPath := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpPath)
		return fmt.Errorf("write temp runtime file: %w", err)
	}
	if err := tmp.Chmod(0o600); err != nil {
		// On Windows chmod is best-effort; ignore errors.
		_ = err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("close temp runtime file: %w", err)
	}
	if err := os.Rename(tmpPath, path); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("rename runtime file: %w", err)
	}
	return nil
}

func removeRuntimeFile(path string) {
	if path == "" {
		return
	}
	_ = os.Remove(path)
}
