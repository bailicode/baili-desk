package trendshift

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net"
	"strings"
	"testing"
	"time"

	_ "modernc.org/sqlite"

	"github.com/bailicode/baili-desk/internal/collector"
	"github.com/bailicode/baili-desk/internal/trendstore"
)

// openTestTrendDB 打开一个内存 SQLite 并初始化工作台库表结构，供读取层测试。
func openTestTrendDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("打开内存 SQLite 失败: %v", err)
	}
	if err := trendstore.InitSchema(db); err != nil {
		t.Fatalf("初始化工作台库表结构失败: %v", err)
	}
	return db
}

// i64 构造 *int64，便于给可空数值列赋值。
func i64(v int64) *int64 { return &v }

// TestLoadFromTrendStoreRebuild 验证 New 能从工作台库重建内存模型（最新一天）。
//
// 这是 duckdb_load_test.go（CGO）删除后的等价读取测试：验证工作台库下
// loadFromTrendStore 重建出的 Snapshot 与 List/Meta 表现一致。
func TestLoadFromTrendStoreRebuild(t *testing.T) {
	db := openTestTrendDB(t)
	defer db.Close()

	rows := []trendstore.SnapshotRow{
		{Source: "daily", SnapshotDate: "2026-01-01", Rank: 1, Repo: "o/a", RepoURL: "https://github.com/o/a", Stars: i64(100), Tags: []string{"go"}},
		{Source: "daily", SnapshotDate: "2026-01-01", Rank: 2, Repo: "o/b", RepoURL: "https://github.com/o/b", Stars: i64(50)},
	}
	if _, err := trendstore.UpsertSnapshots(db, rows); err != nil {
		t.Fatalf("写入快照失败: %v", err)
	}
	if _, err := trendstore.RefreshProfiles(db); err != nil {
		t.Fatalf("刷新画像失败: %v", err)
	}

	s := New(db)
	if err := s.Err(); err != nil {
		t.Fatalf("New 不应报错: %v", err)
	}
	meta := s.Meta()
	if len(meta.Boards) != 1 || meta.Boards[0].Source != "daily" {
		t.Fatalf("期望 1 个 daily 榜单，实际 %+v", meta.Boards)
	}
	if meta.TotalRepos != 2 {
		t.Fatalf("期望 2 个仓库，实际 %d", meta.TotalRepos)
	}

	res, err := s.List(ListOptions{Source: "daily"})
	if err != nil {
		t.Fatalf("List 不应报错: %v", err)
	}
	if res.Total != 2 {
		t.Fatalf("期望 2 条，实际 %d", res.Total)
	}
	if res.IsHistorical {
		t.Fatal("最新一天不应标记为历史")
	}

	// 数组列应被解析回切片（与旧 DuckDB VARCHAR[] 行为一致）。
	var a *Item
	for i := range res.Items {
		if res.Items[i].Repo == "o/a" {
			a = &res.Items[i]
		}
	}
	if a == nil || len(a.Tags) != 1 || a.Tags[0] != "go" {
		t.Fatalf("o/a 的 tags 应解析为 [go]，实际 %+v", a)
	}
}

// TestQueryBoardHistoricalIsNew 验证历史日期的 is_new / times_listed / 名次变化语义。
//
// 关键回归点：hist CTE 带 snapshot_date <= D 约束，times_listed 是「截至 D 日累计
// 出现次数」，于是某仓库在 D 日首次上榜时 is_new=true，后续日期 is_new=false——
// 这正是查询历史日期必须走工作台库直查（sqlListView）的原因。
func TestQueryBoardHistoricalIsNew(t *testing.T) {
	db := openTestTrendDB(t)
	defer db.Close()

	// o/a 连续两天上榜（名次 3→1）；o/b 只在第一天（验证无 prev_rank）。
	rows := []trendstore.SnapshotRow{
		{Source: "daily", SnapshotDate: "2026-01-01", Rank: 3, Repo: "o/a", RepoURL: "https://github.com/o/a", Stars: i64(10)},
		{Source: "daily", SnapshotDate: "2026-01-01", Rank: 5, Repo: "o/b", RepoURL: "https://github.com/o/b", Stars: i64(20)},
		{Source: "daily", SnapshotDate: "2026-01-02", Rank: 1, Repo: "o/a", RepoURL: "https://github.com/o/a", Stars: i64(15)},
	}
	if _, err := trendstore.UpsertSnapshots(db, rows); err != nil {
		t.Fatalf("写入快照失败: %v", err)
	}

	s := New(db)
	if err := s.Err(); err != nil {
		t.Fatalf("New 不应报错: %v", err)
	}

	// 查第一天：o/a 首次出现 → is_new=true、无 prev_rank、times_listed=1。
	res1, err := s.List(ListOptions{Source: "daily", Date: "2026-01-01"})
	if err != nil {
		t.Fatalf("查第一天失败: %v", err)
	}
	if !res1.IsHistorical {
		t.Fatal("非最新日期应标记为历史")
	}
	var a1, b1 *Item
	for i := range res1.Items {
		switch res1.Items[i].Repo {
		case "o/a":
			a1 = &res1.Items[i]
		case "o/b":
			b1 = &res1.Items[i]
		}
	}
	if a1 == nil || b1 == nil {
		t.Fatalf("第一天应有 o/a 与 o/b，实际 %+v", res1.Items)
	}
	if !a1.IsNew {
		t.Errorf("o/a 第一天应 is_new=true，实际 %+v", a1)
	}
	if !b1.IsNew {
		t.Errorf("o/b 第一天应 is_new=true，实际 %+v", b1)
	}
	if a1.HasPrevRank {
		t.Errorf("o/a 第一天不应有 prev_rank，实际 %+v", a1)
	}
	if a1.TimesListed != 1 {
		t.Errorf("o/a 第一天 times_listed 应为 1，实际 %d", a1.TimesListed)
	}

	// 查第二天：o/a 已出现过 → is_new=false、prev_rank=3、rank_change=2。
	res2, err := s.List(ListOptions{Source: "daily", Date: "2026-01-02"})
	if err != nil {
		t.Fatalf("查第二天失败: %v", err)
	}
	var a2 *Item
	for i := range res2.Items {
		if res2.Items[i].Repo == "o/a" {
			a2 = &res2.Items[i]
		}
	}
	if a2 == nil {
		t.Fatalf("第二天应有 o/a，实际 %+v", res2.Items)
	}
	if a2.IsNew {
		t.Errorf("o/a 第二天应 is_new=false，实际 %+v", a2)
	}
	if !a2.HasPrevRank || a2.PrevRank != 3 {
		t.Errorf("o/a 第二天 prev_rank 应为 3，实际 %+v", a2)
	}
	if a2.RankChange != 2 {
		t.Errorf("o/a 第二天 rank_change 应为 2（3-1），实际 %d", a2.RankChange)
	}
	if a2.TimesListed != 2 {
		t.Errorf("o/a 第二天 times_listed 应为 2，实际 %d", a2.TimesListed)
	}
}

// TestCalendarDaysFromTrendStore 验证日历数据来自工作台库且按日期升序、带每日条数。
func TestCalendarDaysFromTrendStore(t *testing.T) {
	db := openTestTrendDB(t)
	defer db.Close()

	rows := []trendstore.SnapshotRow{
		{Source: "daily", SnapshotDate: "2026-01-01", Rank: 1, Repo: "o/a", RepoURL: "https://github.com/o/a", Stars: i64(1)},
		{Source: "daily", SnapshotDate: "2026-01-01", Rank: 2, Repo: "o/b", RepoURL: "https://github.com/o/b", Stars: i64(1)},
		{Source: "daily", SnapshotDate: "2026-01-03", Rank: 1, Repo: "o/a", RepoURL: "https://github.com/o/a", Stars: i64(1)},
	}
	if _, err := trendstore.UpsertSnapshots(db, rows); err != nil {
		t.Fatalf("写入快照失败: %v", err)
	}

	s := New(db)
	if err := s.Err(); err != nil {
		t.Fatalf("New 不应报错: %v", err)
	}
	days, err := s.CalendarDays("daily")
	if err != nil {
		t.Fatalf("CalendarDays 不应报错: %v", err)
	}
	if len(days) != 2 {
		t.Fatalf("期望 2 个有数据的日期，实际 %d (%+v)", len(days), days)
	}
	if days[0].Date != "2026-01-01" || days[0].Count != 2 {
		t.Errorf("首日应为 2026-01-01 且 2 条，实际 %+v", days[0])
	}
	if days[1].Date != "2026-01-03" || days[1].Count != 1 {
		t.Errorf("次日应为 2026-01-03 且 1 条，实际 %+v", days[1])
	}
}

// TestInterpretationFromTrendStore 验证中文解读从 repo_profiles 读取（唯一真相源）。
func TestInterpretationFromTrendStore(t *testing.T) {
	db := openTestTrendDB(t)
	defer db.Close()

	// 先造一条快照，使 New 能成功重建内存模型（否则会因「暂无数据」报错）。
	if _, err := trendstore.UpsertSnapshots(db, []trendstore.SnapshotRow{
		{Source: "daily", SnapshotDate: "2026-01-01", Rank: 1, Repo: "o/a", RepoURL: "https://github.com/o/a", Stars: i64(1)},
	}); err != nil {
		t.Fatalf("写入快照失败: %v", err)
	}
	if err := trendstore.SetProfileZH(db, "o/a", "中文描述", "解决问题", time.Now()); err != nil {
		t.Fatalf("写入解读失败: %v", err)
	}

	s := New(db)
	if err := s.Err(); err != nil {
		t.Fatalf("New 不应报错: %v", err)
	}
	zh, ok := s.Interpretation("o/a")
	if !ok {
		t.Fatal("应能从工作台库读到 o/a 的解读")
	}
	if zh.DescriptionZh != "中文描述" || zh.ProblemSolvedZh != "解决问题" {
		t.Fatalf("解读内容不符: %+v", zh)
	}

	// 仓库不存在时返回 ok=false，而非报错或回退。
	if _, ok := s.Interpretation("no/such"); ok {
		t.Error("不存在的仓库不应读到解读")
	}
}

// TestEmptyTrendDBMetaNeverNullBoards 验证全新空库下：
// - IsEmpty() 为 true、Meta.Empty 为 true、Meta.LoadError 为空；
// - Meta.Boards 为非 nil 空切片（序列化为 "boards":[] 而非 null）。
func TestEmptyTrendDBMetaNeverNullBoards(t *testing.T) {
	db := openTestTrendDB(t)
	defer db.Close()

	s := New(db)
	if !s.IsEmpty() {
		t.Fatal("空库下 IsEmpty() 应为 true")
	}
	if !errors.Is(s.Err(), ErrNoData) {
		t.Fatalf("空库下 Err() 应为 ErrNoData，实际 %v", s.Err())
	}
	m := s.Meta()
	if !m.Empty {
		t.Fatal("空库下 Meta.Empty 应为 true")
	}
	if m.LoadError != "" {
		t.Fatalf("空库是正常首次状态，Meta.LoadError 应为空，实际 %q", m.LoadError)
	}
	if m.Boards == nil || len(m.Boards) != 0 {
		t.Fatalf("空库下 Meta.Boards 应为非 nil 空切片，实际 %#v", m.Boards)
	}
	raw, err := json.Marshal(m)
	if err != nil {
		t.Fatalf("序列化 Meta 失败: %v", err)
	}
	if !strings.Contains(string(raw), `"boards":[]`) {
		t.Fatalf("空库 Meta JSON 应包含 \"boards\":[]，实际 %s", raw)
	}
}

// TestUpdateWithProgressNetworkErrorOnEmptyDB 验证空库下网络不通时：
// - 返回友好错误与 ErrorKind=network，不追加「重新加载失败：工作台库中暂无榜单数据」；
// - Meta 正确记录 LastSyncError / LastSyncErrorKind，且 Updating 复位为 false、Version 递增。
func TestUpdateWithProgressNetworkErrorOnEmptyDB(t *testing.T) {
	db := openTestTrendDB(t)
	defer db.Close()

	s := New(db)
	v0 := s.Version()
	s.SetFetcher(func(_ context.Context, onProgress func(src string, count int, err error)) []collector.SourceResult {
		err := &collector.FetchError{
			Kind:  collector.ErrKindNetwork,
			URL:   "https://trendshift.io/",
			Cause: &net.DNSError{Err: "no such host", Name: "trendshift.io"},
		}
		if onProgress != nil {
			onProgress("daily", 0, err)
		}
		return []collector.SourceResult{{Source: "daily", Err: err}}
	})

	var lines []string
	res := s.UpdateWithProgress(context.Background(), func(line string) {
		lines = append(lines, line)
	})
	if res.Success {
		t.Fatal("网络失败时 Success 应为 false")
	}
	if res.ErrorKind != string(collector.ErrKindNetwork) {
		t.Fatalf("ErrorKind 期望 network，实际 %q", res.ErrorKind)
	}
	if !strings.Contains(res.Error, "无法连接到 TrendShift") {
		t.Fatalf("Error 应为友好提示，实际 %q", res.Error)
	}
	if strings.Contains(res.Error, "重新加载失败") {
		t.Fatalf("空库网络失败不应追加重新加载失败，实际 %q", res.Error)
	}
	if res.Meta.Updating {
		t.Fatal("更新结束后 Updating 应为 false")
	}
	if res.Meta.LastSyncError != res.Error || res.Meta.LastSyncErrorKind != res.ErrorKind {
		t.Fatalf("Meta 应记录最近一次同步失败信息: %+v", res.Meta)
	}
	if s.Version() <= v0 {
		t.Fatalf("更新状态变化后 Version 应递增: before=%d after=%d", v0, s.Version())
	}
	if !strings.Contains(res.Output, "no such host") {
		t.Fatalf("Output 应保留技术明细供排障，实际 %q", res.Output)
	}
	if len(lines) == 0 {
		t.Fatal("应回调进度日志")
	}
}

func TestNewLoadsMetaLazilyAndDashboardSummaryMatches(t *testing.T) {
	db := openTestTrendDB(t)
	defer db.Close()

	rows := []trendstore.SnapshotRow{
		{Source: "daily", SnapshotDate: "2026-01-01", Rank: 1, Repo: "o/a", RepoURL: "https://github.com/o/a", Stars: i64(100), Language: strPtr("Go"), LicenseName: strPtr("MIT"), Tags: []string{"go", "cli"}},
		{Source: "daily", SnapshotDate: "2026-01-02", Rank: 1, Repo: "o/a", RepoURL: "https://github.com/o/a", Stars: i64(120), Language: strPtr("Go"), LicenseName: strPtr("MIT"), Tags: []string{"go", "cli"}},
		{Source: "daily", SnapshotDate: "2026-01-02", Rank: 2, Repo: "o/b", RepoURL: "https://github.com/o/b", Stars: i64(80), Language: strPtr("Rust"), LicenseName: strPtr("Apache-2.0"), Tags: []string{"rust"}},
	}
	if _, err := trendstore.UpsertSnapshots(db, rows); err != nil {
		t.Fatalf("写入快照失败: %v", err)
	}
	if err := trendstore.SetProfileZH(db, "o/a", "中文", "解决", time.Now()); err != nil {
		t.Fatalf("写入解读失败: %v", err)
	}

	s := New(db)
	if s.snap != nil {
		t.Fatal("New 必须采用轻量 Meta 加载，不应立即持有完整快照")
	}
	lazyMeta := s.Meta()

	agg, err := s.DashboardSummary()
	if err != nil {
		t.Fatalf("DashboardSummary 失败: %v", err)
	}
	if s.snap != nil {
		t.Fatal("DashboardSummary 不应触发完整快照加载")
	}
	if agg.NewCount != 1 {
		t.Fatalf("latest day new count expected 1 (o/b), got %d", agg.NewCount)
	}
	if agg.Languages["Go"] != 1 || agg.Languages["Rust"] != 1 {
		t.Fatalf("unexpected languages: %+v", agg.Languages)
	}
	if agg.Tags["go"] != 1 || agg.Tags["cli"] != 1 || agg.Tags["rust"] != 1 {
		t.Fatalf("unexpected tags: %+v", agg.Tags)
	}
	if agg.Daily["2026-01-01"] != 1 || agg.Daily["2026-01-02"] != 2 {
		t.Fatalf("unexpected daily counts: %+v", agg.Daily)
	}

	if err := s.Refresh(); err != nil {
		t.Fatalf("Refresh 失败: %v", err)
	}
	fullMeta := s.Meta()
	if lazyMeta.TotalRepos != fullMeta.TotalRepos ||
		lazyMeta.TotalRows != fullMeta.TotalRows ||
		lazyMeta.ProfiledZh != fullMeta.ProfiledZh ||
		lazyMeta.LatestDate != fullMeta.LatestDate ||
		len(lazyMeta.Boards) != len(fullMeta.Boards) ||
		lazyMeta.Boards[0].Count != fullMeta.Boards[0].Count {
		t.Fatalf("lazyMeta 与 fullMeta 不一致:\nlazy=%+v\nfull=%+v", lazyMeta, fullMeta)
	}
}

func TestSqlListViewUsesCompositeIndex(t *testing.T) {
	db := openTestTrendDB(t)
	defer db.Close()

	rows, err := db.Query("EXPLAIN QUERY PLAN "+sqlListView, "daily", "2026-01-02", "daily", "2026-01-02", "daily", "2026-01-02")
	if err != nil {
		t.Fatalf("EXPLAIN QUERY PLAN failed: %v", err)
	}
	defer rows.Close()

	var plans []string
	for rows.Next() {
		var id, parent, notused int
		var detail string
		if err := rows.Scan(&id, &parent, &notused, &detail); err != nil {
			t.Fatal(err)
		}
		plans = append(plans, detail)
	}
	joined := strings.Join(plans, "\n")
	if !strings.Contains(joined, "idx_snap_source_repo_date") {
		t.Fatalf("sqlListView should use idx_snap_source_repo_date, got plan:\n%s", joined)
	}
}
