package app

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/bailicode/baili-desk/internal/agentbridge"
	"github.com/bailicode/baili-desk/internal/modules"
	"github.com/bailicode/baili-desk/internal/ports"
	"github.com/bailicode/baili-desk/internal/userdir"
	"github.com/bailicode/baili-desk/internal/version"
)

func (a *App) ensureAgentBridge() *agentbridge.Server {
	a.agentBridgeMu.Lock()
	defer a.agentBridgeMu.Unlock()
	if a.agentBridge != nil {
		return a.agentBridge
	}
	appMods := agentbridge.AppModulesToExpose(a.currentModules())
	cfg := agentbridge.LoadConfig(a.store)
	fac := agentbridge.NewFacade(agentbridge.Services{
		Notes:      a.noteSvc,
		TrendShift: a.ts,
		Favorites:  a.fav,
		AINews:     a.aiNews,
		Todo:       a.todo,
		Checkin:    a.checkin,
		Countdown:  a.countdown,
		Invest:     a.ledger,
		Stock:      a.stockMarket,
	}, appMods, cfg.Expose)
	srv := agentbridge.NewServer(agentbridge.Options{
		Store:              a.store,
		Facade:             fac,
		RuntimePath:        userdir.MCPRuntimePath(),
		AppVersion:         version.Version,
		AppModules:         appMods,
		PortConflictFinder: a.findAgentBridgePortConflict,
	})
	a.agentBridge = srv
	return srv
}

func (a *App) findAgentBridgePortConflict(port int) *agentbridge.PortConflict {
	svc := a.ports
	if svc == nil {
		svc = ports.New()
	}
	snap, err := svc.List()
	if err != nil {
		return nil
	}
	for _, entry := range snap.Entries {
		if entry.Port == port && strings.EqualFold(entry.Protocol, ports.ProtoTCP) {
			proc := entry.Process
			if proc == "" {
				proc = "unknown"
			}
			msg := fmt.Sprintf("Port %d is occupied by %s (PID %d)", port, proc, entry.PID)
			return &agentbridge.PortConflict{
				Port:    port,
				PID:     entry.PID,
				Process: proc,
				Path:    entry.Path,
				Message: msg,
			}
		}
	}
	return nil
}

func (a *App) startAgentBridge() {
	srv := a.ensureAgentBridge()
	cfg := agentbridge.LoadConfig(a.store)
	if err := srv.Start(cfg); err != nil {
		a.log.Warn().Err(err).Int("port", cfg.Port).Msg("启动本地 Agent Bridge（MCP/REST）失败")
		return
	}
	st := srv.Status()
	if st.Running {
		a.log.Info().
			Str("mcpUrl", st.MCPURL).
			Bool("authRequired", st.Config.AuthEnabled).
			Bool("autoAllocatedPort", st.AutoAllocatedPort).
			Msg("本地 Agent Bridge 已启动")
	}
}

func (a *App) stopAgentBridge() {
	a.agentBridgeMu.Lock()
	srv := a.agentBridge
	a.agentBridgeMu.Unlock()
	if srv == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := srv.Stop(ctx); err != nil {
		a.log.Warn().Err(err).Msg("关闭本地 Agent Bridge 失败")
	}
}

func (a *App) syncAgentBridgeModules(mods modules.Config) {
	a.agentBridgeMu.Lock()
	srv := a.agentBridge
	a.agentBridgeMu.Unlock()
	if srv == nil {
		return
	}
	srv.UpdateAppModules(agentbridge.AppModulesToExpose(mods))
}

// GetAgentBridgeStatus 返回本地 Agent Bridge（MCP/REST）当前状态快照。
func (a *App) GetAgentBridgeStatus() agentbridge.Status {
	return a.ensureAgentBridge().Status()
}

// SaveAgentBridgeConfig 保存并即时应用本地 Agent Bridge 配置。
func (a *App) SaveAgentBridgeConfig(cfg agentbridge.Config) (agentbridge.Status, error) {
	srv := a.ensureAgentBridge()
	err := srv.Reload(cfg)
	return srv.Status(), err
}

// RetryAgentBridgeBind 重试绑定当前已固定的端口（不漂移端口、不改写配置）。
func (a *App) RetryAgentBridgeBind() (agentbridge.Status, error) {
	srv := a.ensureAgentBridge()
	err := srv.RetryBind()
	return srv.Status(), err
}

// AllocateAgentBridgePort 显式分配并固定一个新的可用回环端口。
func (a *App) AllocateAgentBridgePort() (agentbridge.Status, error) {
	srv := a.ensureAgentBridge()
	err := srv.AllocateNewPort()
	return srv.Status(), err
}

// GetAgentBridgeToken 获取当前 Bearer Token（不存在时自动生成并加密落库）。
func (a *App) GetAgentBridgeToken() (string, error) {
	return a.ensureAgentBridge().GetToken()
}

// RotateAgentBridgeToken 轮换生成新的 Bearer Token（AES-GCM 加密落库并即时生效）。
func (a *App) RotateAgentBridgeToken() (string, error) {
	return a.ensureAgentBridge().RotateToken()
}

// ListSkillInstallTargets 探测常见 AI Agent 的本地 Skills 目录及 bailidesk 安装版本状态。
func (a *App) ListSkillInstallTargets() []agentbridge.SkillInstallTarget {
	return agentbridge.ListSkillInstallTargets()
}

// InspectSkillInstallDirs 探测指定自定义技能目录的安装状态与版本。
func (a *App) InspectSkillInstallDirs(dirs []string) []agentbridge.SkillInstallTarget {
	return agentbridge.InspectSkillInstallDirs(dirs)
}

// PickSkillInstallDir 打开系统目录选择对话框，供用户添加自定义 Skills 安装目录。
func (a *App) PickSkillInstallDir() (string, error) {
	wctx := a.wailsCtx()
	if wctx == nil {
		return "", errors.New("window context is unavailable")
	}
	return wailsruntime.OpenDirectoryDialog(wctx, wailsruntime.OpenDialogOptions{
		Title: "选择 Skills 安装目录",
	})
}

// InstallBundledSkill 将内嵌的 bailidesk Skill 一键安装/更新到指定的一个或多个目录。
func (a *App) InstallBundledSkill(dirs []string) agentbridge.SkillInstallResult {
	return agentbridge.InstallBundledSkill(dirs)
}

// OpenAgentBridgeDocs 在系统默认浏览器中打开本地离线 API 文档页面（/docs）。
func (a *App) OpenAgentBridgeDocs() error {
	st := a.ensureAgentBridge().Status()
	if !st.Running || st.DocsURL == "" {
		return errors.New("Agent Bridge service is not running")
	}
	wctx := a.wailsCtx()
	if wctx == nil {
		return errors.New("window context is unavailable")
	}
	wailsruntime.BrowserOpenURL(wctx, st.DocsURL)
	return nil
}
