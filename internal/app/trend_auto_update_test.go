package app

import (
	"context"
	"encoding/json"
	"net"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/rs/zerolog"

	"github.com/bailicode/baili-desk/internal/collector"
	"github.com/bailicode/baili-desk/internal/config"
	"github.com/bailicode/baili-desk/internal/modules"
	"github.com/bailicode/baili-desk/internal/store"
	"github.com/bailicode/baili-desk/internal/trendshift"
	"github.com/bailicode/baili-desk/internal/trendstore"
)

// 当天记忆落在工作台库 KV，必须跨进程保留；只有「今天」的日期会抑制采集，
// 昨天/明天都不应影响（改系统时间或跨天启动都能正常再采一次）。
func TestTrendUpdatedTodayMemory(t *testing.T) {
	dir := t.TempDir()
	st, err := store.Open(filepath.Join(dir, "test.db"), nil)
	if err != nil {
		t.Fatalf("打开测试库失败: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	a := &App{store: st, log: zerolog.Nop()}

	if a.trendUpdatedToday() {
		t.Fatal("首次运行、无记录时应视为今天未更新")
	}

	a.markTrendUpdatedToday()
	if !a.trendUpdatedToday() {
		t.Fatal("写入今天日期后应视为今天已更新")
	}

	for _, offset := range []int{-1, 1, -400} {
		day := time.Now().AddDate(0, 0, offset).Format("2006-01-02")
		if err := st.PutSetting(store.SettingTrendLastUpdate, day); err != nil {
			t.Fatalf("写入日期 %s 失败: %v", day, err)
		}
		if a.trendUpdatedToday() {
			t.Fatalf("记录为 %s 时不应视为今天已更新", day)
		}
	}
}

// store 不可用时（如库打开失败）不得 panic，且按「未更新」处理，
// 让采集逻辑照常尝试，而不是因为记忆读不到就永久停更。
func TestTrendMemoryWithoutStore(t *testing.T) {
	a := &App{log: zerolog.Nop()}
	if a.trendUpdatedToday() {
		t.Fatal("无 store 时应视为今天未更新")
	}
	a.markTrendUpdatedToday() // 不应 panic
}

// 自动补全必须全程 best-effort：开关关闭时不调用 AI；依赖缺失时返回 nil 而不是错误，
// 以免影响已成功的采集判定。
func TestAutoFillInterpretationsSkipsQuietly(t *testing.T) {
	a := &App{log: zerolog.Nop(), cfg: config.Default()}
	if got := a.autoFillInterpretations(); got != nil {
		t.Fatalf("开关关闭时不应执行补全，实际 %+v", got)
	}
	// 开启但无 ts / 无 store 时 fillLatestSnapshotInterpretations 会报错，这里应被吞掉只记日志
	a.cfg.TrendShift.AutoInterpretOnFetch = true
	if got := a.autoFillInterpretations(); got != nil {
		t.Fatalf("依赖缺失时应静默跳过，实际 %+v", got)
	}
}

// 事件载荷必须保持向后兼容：Meta 的字段仍平铺在顶层，autoInterpret 只是附加字段。
func TestTrendUpdatedEventPayloadShape(t *testing.T) {
	e := TrendUpdatedEvent{
		Meta:          trendshift.Meta{TotalRepos: 7, RefreshAt: "now"},
		AutoInterpret: &AutoInterpretSummary{Succeeded: 3},
	}
	b, err := json.Marshal(e)
	if err != nil {
		t.Fatalf("序列化事件失败: %v", err)
	}
	var got map[string]any
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatalf("解析事件失败: %v", err)
	}
	if got["total_repos"] != float64(7) {
		t.Errorf("Meta 字段应平铺在顶层，实际载荷: %s", b)
	}
	if _, ok := got["autoInterpret"]; !ok {
		t.Errorf("自动补全摘要应作为附加字段出现，实际载荷: %s", b)
	}

	// 未启用自动补全时不应出现该字段，老前端拿到的是与从前一致的结构
	b, err = json.Marshal(TrendUpdatedEvent{Meta: trendshift.Meta{}})
	if err != nil {
		t.Fatalf("序列化空事件失败: %v", err)
	}
	got = map[string]any{} // 复用同一个 map 会保留上一条的键，必须重置
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatalf("解析空事件失败: %v", err)
	}
	if _, ok := got["autoInterpret"]; ok {
		t.Errorf("未执行自动补全时不应携带 autoInterpret，实际载荷: %s", b)
	}
}

func newInitialTrendTestApp(t *testing.T, st *store.Store, mods modules.Config) (*App, *trendshift.Service) {
	t.Helper()
	if err := trendstore.InitSchema(st.DB()); err != nil {
		t.Fatalf("init trend schema: %v", err)
	}
	ts := trendshift.New(st.DB())
	a := &App{
		cfg:     config.Default(),
		store:   st,
		ts:      ts,
		modules: mods,
		log:     zerolog.Nop(),
	}
	return a, ts
}

func TestMaybeStartInitialTrendFetchSuccessAndGuards(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "test.db"), nil)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer func() { _ = st.Close() }()

	// 1. 模块关闭时不触发
	disabledMods := modules.Config{TrendShift: false}
	aDisabled, tsDisabled := newInitialTrendTestApp(t, st, disabledMods)
	if aDisabled.maybeStartInitialTrendFetch() {
		t.Fatal("模块关闭时不应触发首次自动采集")
	}
	_ = tsDisabled

	// 2. 新用户引导尚未完成时不触发
	enabledMods := modules.Config{TrendShift: true}
	aOnboarding, _ := newInitialTrendTestApp(t, st, enabledMods)
	if aOnboarding.maybeStartInitialTrendFetch() {
		t.Fatal("引导尚未完成时不应提前触发首次自动采集")
	}

	// 3. 引导完成后，空库首次触发应同步置位 Updating 并异步拉取成功
	if err := st.PutSetting(store.SettingOnboardingDone, "true"); err != nil {
		t.Fatalf("mark onboarding done: %v", err)
	}
	a, ts := newInitialTrendTestApp(t, st, enabledMods)
	release := make(chan struct{})
	ts.SetFetcher(func(_ context.Context, onProgress func(src string, count int, err error)) []collector.SourceResult {
		<-release
		stars := int64(100)
		recs := []collector.RepoRecord{{
			Source:       "daily",
			SnapshotDate: trendToday(),
			Rank:         1,
			Repo:         "owner/repo",
			RepoURL:      "https://github.com/owner/repo",
			Stars:        &stars,
		}}
		if onProgress != nil {
			onProgress("daily", len(recs), nil)
		}
		return []collector.SourceResult{{Source: "daily", Records: recs}}
	})

	if !a.maybeStartInitialTrendFetch() {
		t.Fatal("引导完成后空库应触发首次自动采集")
	}
	if a.maybeStartInitialTrendFetch() {
		t.Fatal("进程内首次自动采集应只触发一次")
	}
	if !ts.Meta().Updating {
		t.Fatal("trigger 后应同步置位 Updating=true")
	}
	// Updating 期间仪表盘不应显示榜单告警
	dWhile := a.GetDashboard()
	for _, w := range dWhile.Warnings {
		if strings.Contains(w, "榜单") {
			t.Fatalf("首次采集进行中不应弹出榜单告警，实际 %q", w)
		}
	}

	close(release)
	deadline := time.Now().Add(5 * time.Second)
	for ts.Meta().Updating && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if ts.Meta().Updating {
		t.Fatal("等待首次采集结束超时")
	}
	if ts.IsEmpty() {
		t.Fatal("首次采集成功后库不应再为空")
	}
	dAfter := a.GetDashboard()
	if !dAfter.Trend.Available {
		t.Fatalf("首次采集成功后 Dashboard.Trend.Available 应为 true，实际 %+v", dAfter.Trend)
	}
	if !a.trendUpdatedToday() {
		t.Fatal("首次采集成功后应标记今日已更新")
	}

	// 4. 已有数据时不再触发
	aNonEmpty, _ := newInitialTrendTestApp(t, st, enabledMods)
	if aNonEmpty.maybeStartInitialTrendFetch() {
		t.Fatal("已有榜单数据时不应触发首次自动采集")
	}
}

func TestMaybeStartInitialTrendFetchNetworkErrorWarning(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "neterr.db"), nil)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer func() { _ = st.Close() }()
	if err := st.PutSetting(store.SettingOnboardingDone, "true"); err != nil {
		t.Fatalf("mark onboarding done: %v", err)
	}

	a, ts := newInitialTrendTestApp(t, st, modules.Config{TrendShift: true})
	ts.SetFetcher(func(_ context.Context, onProgress func(src string, count int, err error)) []collector.SourceResult {
		fetchErr := &collector.FetchError{
			Kind:  collector.ErrKindNetwork,
			URL:   "https://trendshift.io/",
			Cause: &net.DNSError{Err: "no such host", Name: "trendshift.io"},
		}
		if onProgress != nil {
			onProgress("daily", 0, fetchErr)
		}
		return []collector.SourceResult{{Source: "daily", Err: fetchErr}}
	})

	if !a.maybeStartInitialTrendFetch() {
		t.Fatal("空库应触发首次采集")
	}
	deadline := time.Now().Add(5 * time.Second)
	for ts.Meta().Updating && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	d := a.GetDashboard()
	if d.Trend.Available {
		t.Fatal("网络失败后 Available 应为 false")
	}
	if d.Trend.SyncErrorKind != "network" {
		t.Fatalf("SyncErrorKind 期望 network，实际 %q", d.Trend.SyncErrorKind)
	}
	foundFriendly := false
	for _, w := range d.Warnings {
		if strings.Contains(w, "榜单暂未获取：") && strings.Contains(w, "无法连接到 TrendShift") {
			foundFriendly = true
		}
	}
	if !foundFriendly {
		t.Fatalf("仪表盘告警应包含友好网络提示，实际 %+v", d.Warnings)
	}
	if a.trendUpdatedToday() {
		t.Fatal("采集失败不应写入今日已更新记忆")
	}
}
