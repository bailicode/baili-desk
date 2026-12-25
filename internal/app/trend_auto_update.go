package app

import (
	"context"
	"time"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/bailicode/baili-desk/internal/modules"
	"github.com/bailicode/baili-desk/internal/store"
	"github.com/bailicode/baili-desk/internal/trendshift"
)

// ---------------------------------------------------------------------------
// 榜单自动更新：启动后延迟一次 + 当天成功记忆
// ---------------------------------------------------------------------------
//
// 与旧实现的差别：
//   - 旧：time.NewTicker 每 N 分钟循环采，应用开着就反复写库；
//   - 新：应用启动后等 N 分钟执行一次；只要当天有任意一次「采集成功」
//     （自动或手动「更新数据」），后续定时器触发都跳过。
//
// 失败不写记忆：离线一次不会把整天锁死，下次启动仍会按延迟再试。

// trendToday 返回本地自然日。"一天"按用户本地时间计，与 todo 截止日的口径一致。
func trendToday() string {
	return time.Now().Format("2006-01-02")
}

// trendUpdatedToday 读取最近一次成功采集的日期，判断是否就是今天。
// 读取失败按「未更新」处理，让自动采集照常尝试，避免存储故障永久关掉更新。
func (a *App) trendUpdatedToday() bool {
	if a.store == nil {
		return false
	}
	v, ok, err := a.store.GetSetting(store.SettingTrendLastUpdate)
	if err != nil {
		a.log.Warn().Err(err).Msg("读取榜单更新日期失败，按今天未更新处理")
		return false
	}
	return ok && v == trendToday()
}

// markTrendUpdatedToday 记录今天已成功采集。写入失败只告警，不影响采集结果本身。
func (a *App) markTrendUpdatedToday() {
	if a.store == nil {
		return
	}
	if err := a.store.PutSetting(store.SettingTrendLastUpdate, trendToday()); err != nil {
		a.log.Warn().Err(err).Msg("写入榜单更新日期失败，下次启动可能重复采集")
	}
}

// startAutoRefresh 按配置安排「启动后延迟一次」的自动采集。
// 每次调用先取消旧安排，因此保存设置后可立即按新分钟数重排。
// N <= 0 表示关闭；定时器触发后不再自我重启，是否再采由当天记忆决定。
func (a *App) startAutoRefresh() {
	a.stopAutoRefresh()
	a.cfgMu.RLock()
	mins := a.cfg.TrendShift.AutoRefreshMinutes
	a.cfgMu.RUnlock()
	if mins <= 0 {
		return
	}
	timer := time.AfterFunc(time.Duration(mins)*time.Minute, func() {
		a.autoRefreshMu.Lock()
		a.autoRefreshTimer = nil
		a.autoRefreshMu.Unlock()
		if a.rootContext().Err() != nil {
			return
		}
		// 延迟期间可能已经手动「更新数据」成功，触发时再判一次
		if a.trendUpdatedToday() {
			a.log.Info().Msg("今日榜单数据已更新，跳过自动采集")
			return
		}
		a.goBackground(func(ctx context.Context) {
			a.runAutoUpdateCtx(ctx)
		})
	})
	a.autoRefreshMu.Lock()
	if a.rootContext().Err() != nil {
		a.autoRefreshMu.Unlock()
		timer.Stop()
		return
	}
	a.autoRefreshTimer = timer
	a.autoRefreshMu.Unlock()
	a.log.Info().Int("minutes", mins).Msg("已安排启动后延迟自动采集")
}

func (a *App) stopAutoRefresh() {
	a.autoRefreshMu.Lock()
	timer := a.autoRefreshTimer
	a.autoRefreshTimer = nil
	a.autoRefreshMu.Unlock()
	if timer != nil {
		timer.Stop()
	}
}

func (a *App) isAutoRefreshScheduled() bool {
	a.autoRefreshMu.Lock()
	defer a.autoRefreshMu.Unlock()
	return a.autoRefreshTimer != nil
}

// AutoInterpretSummary 自动抓取后中文解读补全的结果摘要。
// 只对外暴露计数，不把逐仓库错误明细塞进事件（那是手动批量补全的事）。
type AutoInterpretSummary struct {
	Succeeded int `json:"succeeded"`
	Failed    int `json:"failed"`
	Skipped   int `json:"skipped"`
}

// TrendUpdatedEvent 是 trend:updated 事件的载荷。
//
// 匿名嵌入 Meta 使 JSON 序列化后原有元信息字段仍平铺在顶层——老版前端订阅者
// 无需改动即可继续读取；仅在自动补全实际执行时多出一个 autoInterpret 字段。
type TrendUpdatedEvent struct {
	trendshift.Meta
	AutoInterpret *AutoInterpretSummary `json:"autoInterpret,omitempty"`
}

// autoFillInterpretations 在自动抓取成功后一次补完本次榜单的所有缺解读仓库。
//
// 全程 best-effort：开关关闭、AI 未启用、无密钥、库不可用或模型报错都只写日志，
// 不改变采集成功/失败判定，也不回退当天更新记忆。
func (a *App) autoFillInterpretations() *AutoInterpretSummary {
	return a.autoFillInterpretationsCtx(a.rootContext())
}

func (a *App) autoFillInterpretationsCtx(ctx context.Context) *AutoInterpretSummary {
	if ctx.Err() != nil {
		return nil
	}
	a.cfgMu.RLock()
	enabled := a.cfg != nil && a.cfg.TrendShift.AutoInterpretOnFetch
	a.cfgMu.RUnlock()
	if !enabled {
		return nil
	}
	res, err := a.fillLatestSnapshotInterpretationsCtx(ctx)
	if err != nil {
		if ctx.Err() == nil {
			a.log.Warn().Err(err).Msg("自动补全中文解读已跳过")
		}
		return nil
	}
	if ctx.Err() != nil {
		return nil
	}
	// 补全写的是 repo_profiles，而最新一天榜单读的是内存快照。
	// 写后必须重读一次，否则界面上的「缺补 N 个」仍是补全前的旧值。
	if err := a.ts.Refresh(); err != nil {
		a.log.Warn().Err(err).Msg("自动补全后重新加载榜单快照失败")
	}
	a.log.Info().
		Int("succeeded", res.Succeeded).
		Int("failed", res.Failed).
		Int("skipped", res.Skipped).
		Msg("自动抓取后中文解读一次补全完成")
	return &AutoInterpretSummary{
		Succeeded: res.Succeeded,
		Failed:    res.Failed,
		Skipped:   res.Skipped,
	}
}

// maybeStartInitialTrendFetch 在首次安装、引导已完成且榜单库为空时，
// 同步置位 Updating 并异步拉取一次榜单数据（进程内仅触发一次）。
func (a *App) maybeStartInitialTrendFetch() bool {
	if a.ts == nil || !a.currentModules().Enabled(modules.TrendShift) || !a.ts.IsEmpty() || a.needsOnboarding() {
		return false
	}
	a.initialTrendMu.Lock()
	if a.initialTrendStarted {
		a.initialTrendMu.Unlock()
		return false
	}
	a.initialTrendStarted = true
	a.initialTrendMu.Unlock()

	// 先同步置位 Updating，保证紧随其后的 GetDashboard / GetTrendShiftMeta
	// 不会闪现「暂无榜单数据」告警。
	a.ts.SetUpdating(true)
	if ctx := a.wailsCtx(); ctx != nil {
		wailsruntime.EventsEmit(ctx, "trend:updating", true)
	}
	a.log.Info().Msg("检测到首次使用且榜单库为空，开始后台自动采集初始榜单")
	a.goBackground(func(bgCtx context.Context) {
		a.runInitialTrendUpdateCtx(bgCtx)
	})
	return true
}

// runInitialTrendUpdate 执行首次安装空库时的后台初始化采集。
func (a *App) runInitialTrendUpdate() {
	a.runInitialTrendUpdateCtx(a.rootContext())
}

func (a *App) runInitialTrendUpdateCtx(bgCtx context.Context) {
	res, skipped := func() (trendshift.UpdateResult, bool) {
		a.trendUpdateMu.Lock()
		defer a.trendUpdateMu.Unlock()

		if bgCtx.Err() != nil || a.ts == nil || !a.ts.IsEmpty() {
			if a.ts != nil {
				a.ts.SetUpdating(false)
			}
			return trendshift.UpdateResult{}, true
		}

		ctx, cancel := context.WithTimeout(bgCtx, 3*time.Minute)
		defer cancel()
		onLine := func(line string) {
			if wctx := a.wailsCtx(); wctx != nil {
				wailsruntime.EventsEmit(wctx, "trend:update:log", line)
			}
		}
		r := a.ts.UpdateWithProgress(ctx, onLine)
		if wctx := a.wailsCtx(); wctx != nil {
			final := "初始采集完成"
			if !r.Success {
				final = "初始采集失败：" + r.Error
			}
			wailsruntime.EventsEmit(wctx, "trend:update:log", final)
		}
		if r.Success && bgCtx.Err() == nil {
			a.markTrendUpdatedToday()
		}
		return r, false
	}()
	if skipped {
		if wctx := a.wailsCtx(); wctx != nil && bgCtx.Err() == nil {
			wailsruntime.EventsEmit(wctx, "trend:updating", false)
			if a.ts != nil {
				wailsruntime.EventsEmit(wctx, "trend:updated", TrendUpdatedEvent{Meta: a.ts.Meta()})
			}
		}
		return
	}
	if bgCtx.Err() != nil {
		return
	}

	var interpret *AutoInterpretSummary
	if res.Success {
		interpret = a.autoFillInterpretationsCtx(bgCtx)
		if bgCtx.Err() != nil {
			return
		}
		res.Meta = a.ts.Meta()
	}
	if wctx := a.wailsCtx(); wctx != nil {
		wailsruntime.EventsEmit(wctx, "trend:updating", false)
		wailsruntime.EventsEmit(wctx, "trend:updated", TrendUpdatedEvent{
			Meta:          res.Meta,
			AutoInterpret: interpret,
		})
	}
	if res.Success {
		a.log.Info().Msg("首次安装初始榜单采集完成")
	} else {
		a.log.Warn().Str("error", res.Error).Msg("首次安装初始榜单采集失败")
	}
}

// runAutoUpdate 执行一次后台更新并向前端广播事件。
func (a *App) runAutoUpdate() {
	a.runAutoUpdateCtx(a.rootContext())
}

func (a *App) runAutoUpdateCtx(bgCtx context.Context) {
	// 与手动更新共用同一把锁：既避免并发写库，也保证「检查当天记忆」与「采集」
	// 是一个原子段——两次触发不会同时通过检查后各采一遍。
	// 锁只覆盖采集段：后续 AI 补全可能耗时数分钟，不能一直占着锁挡住手动更新。
	res, skipped := func() (trendshift.UpdateResult, bool) {
		a.trendUpdateMu.Lock()
		defer a.trendUpdateMu.Unlock()

		if bgCtx.Err() != nil || a.ts == nil || a.trendUpdatedToday() {
			if bgCtx.Err() == nil {
				a.log.Info().Msg("今日榜单数据已更新，跳过自动采集")
			}
			return trendshift.UpdateResult{}, true
		}

		if wctx := a.wailsCtx(); wctx != nil {
			wailsruntime.EventsEmit(wctx, "trend:updating", true)
		}
		ctx, cancel := context.WithTimeout(bgCtx, 10*time.Minute)
		defer cancel()
		r := a.ts.Update(ctx)
		if r.Success && bgCtx.Err() == nil {
			a.markTrendUpdatedToday()
		}
		return r, false
	}()
	if skipped || bgCtx.Err() != nil {
		return
	}

	var interpret *AutoInterpretSummary
	if res.Success {
		interpret = a.autoFillInterpretationsCtx(bgCtx)
		if bgCtx.Err() != nil {
			return
		}
		res.Meta = a.ts.Meta()
	}
	if wctx := a.wailsCtx(); wctx != nil {
		wailsruntime.EventsEmit(wctx, "trend:updating", false)
		// 通知前端数据已刷新（无论成功与否都广播，便于前端重新拉取并提示）
		wailsruntime.EventsEmit(wctx, "trend:updated", TrendUpdatedEvent{
			Meta:          res.Meta,
			AutoInterpret: interpret,
		})
	}
	if !res.Success {
		a.log.Warn().Str("error", res.Error).Msg("后台自动采集失败")
	}
}
