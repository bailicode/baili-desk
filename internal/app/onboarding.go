package app

import (
	"github.com/bailicode/baili-desk/internal/modules"
	"github.com/bailicode/baili-desk/internal/store"
	"github.com/bailicode/baili-desk/internal/tray"
)

// needsOnboarding 判断当前实例是否需要弹出新用户首次引导向导。
//
// 仅当工作台库存在且 SettingOnboardingDone 显式为 "false"（由全新空库 Open 时写入）
// 时返回 true；升级老库缺失该键、迁移老库或完成/跳过后写入 "true" 均返回 false。
func (a *App) needsOnboarding() bool {
	if a.store == nil {
		return false
	}
	v, ok, err := a.store.GetSetting(store.SettingOnboardingDone)
	return err == nil && ok && v == "false"
}

// CompleteOnboarding 应用用户在首次引导向导（或设置页重开引导）中选定的模块开关与工作台名称，
// 并标记引导已完成。遵循 ADR-0009：导航即时按新开关过滤，后端服务卸载于下次启动生效。
func (a *App) CompleteOnboarding(mods modules.Config, workspaceName string) error {
	snapshot := modules.Normalize(mods)
	a.modulesMu.Lock()
	a.modules = snapshot
	a.modulesMu.Unlock()

	if err := modules.Save(a.store, snapshot); err != nil {
		return err
	}
	tray.SetEnabledModules(ModuleEnabledMap(snapshot))

	name := sanitizeWorkspaceName(workspaceName)
	if name == "" {
		name = defaultPersonalAppTitle(a.currentLocale())
	}
	if a.store != nil {
		if err := a.saveWorkspaceName(name); err != nil {
			return err
		}
		if err := a.store.PutSetting(store.SettingOnboardingDone, "true"); err != nil {
			return err
		}
	}
	a.applyWorkspaceTitle()
	if snapshot.Enabled(modules.TrendShift) {
		a.maybeStartInitialTrendFetch()
	}
	return nil
}
