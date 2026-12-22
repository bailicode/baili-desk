package app

import (
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/rs/zerolog"
	_ "modernc.org/sqlite"

	"github.com/bailicode/baili-desk/internal/config"
	"github.com/bailicode/baili-desk/internal/modules"
	"github.com/bailicode/baili-desk/internal/navigation"
	"github.com/bailicode/baili-desk/internal/store"
)

func newOnboardingTestApp(t *testing.T, st *store.Store) *App {
	t.Helper()
	nav, err := navigation.New(navigation.DefaultTree())
	if err != nil {
		t.Fatalf("new navigation: %v", err)
	}
	_ = nav.Mount("", &navigation.Node{ID: "group.trendshift", Label: "开源榜单", Kind: navigation.KindGroup})
	_ = nav.Mount("", &navigation.Node{ID: "group.ainews", Label: "AI 新闻", Kind: navigation.KindGroup})
	_ = nav.Mount("", &navigation.Node{ID: "group.health", Label: "健康管理", Kind: navigation.KindGroup})
	_ = nav.Mount("", &navigation.Node{ID: "group.tools", Label: "系统工具", Kind: navigation.KindGroup})
	return &App{
		cfg:     config.Default(),
		store:   st,
		nav:     nav,
		modules: modules.Load(st),
		log:     zerolog.Nop(),
	}
}

func TestOnboardingFreshDBTriggersEvenAfterDefaultsWritten(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "fresh.db"), nil)
	if err != nil {
		t.Fatalf("open fresh store: %v", err)
	}
	defer func() { _ = st.Close() }()

	a := newOnboardingTestApp(t, st)
	// 模拟启动时先写入默认主题与语言，仍应判定为新用户
	_ = st.PutSetting(store.SettingTheme, "auto")
	_ = st.PutSetting(store.SettingLocale, "auto")

	boot := a.GetBootstrap()
	if !boot.NeedsOnboarding {
		t.Fatal("全新空库应触发 NeedsOnboarding=true")
	}

	// 模拟应用「普通用户」角色预设（保留 todo/notes/music/health）
	general := modules.Config{
		Todo:       true,
		Notes:      true,
		Music:      true,
		Health:     true,
		Invest:     false,
		TrendShift: false,
		AINews:     false,
		Tools:      false,
	}
	if err := a.CompleteOnboarding(general); err != nil {
		t.Fatalf("complete onboarding: %v", err)
	}

	after := a.GetBootstrap()
	if after.NeedsOnboarding {
		t.Fatal("完成引导后 NeedsOnboarding 应为 false")
	}
	visible := map[string]bool{}
	for _, n := range after.Menu {
		visible[n.ID] = true
	}
	for _, mustKeep := range []string{"page.home", "group.demo", "group.notes", "group.music", "group.health", "group.system"} {
		if !visible[mustKeep] {
			t.Fatalf("应保留可见导航节点 %q，实际可见: %+v", mustKeep, visible)
		}
	}
	for _, mustHide := range []string{"group.invest", "group.trendshift", "group.ainews", "group.tools"} {
		if visible[mustHide] {
			t.Fatalf("应即时隐藏已禁用导航节点 %q", mustHide)
		}
	}

	// 重启后重新读取 store，模块配置与引导完成态均应持久化
	reloaded := modules.Load(st)
	if reloaded != general {
		t.Fatalf("持久化模块配置不一致: got %+v, want %+v", reloaded, general)
	}
}

func TestOnboardingLegacyDBSkipsWizard(t *testing.T) {
	path := filepath.Join(t.TempDir(), "legacy.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if _, err := db.Exec(`CREATE TABLE settings (k TEXT PRIMARY KEY, v TEXT NOT NULL, updated_at TIMESTAMP NOT NULL)`); err != nil {
		t.Fatalf("create settings: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO settings(k, v, updated_at) VALUES('theme', 'dark', datetime('now'))`); err != nil {
		t.Fatalf("insert setting: %v", err)
	}
	_ = db.Close()

	st, err := store.Open(path, nil)
	if err != nil {
		t.Fatalf("open legacy store: %v", err)
	}
	defer func() { _ = st.Close() }()

	a := newOnboardingTestApp(t, st)
	if a.GetBootstrap().NeedsOnboarding {
		t.Fatal("升级老库（缺少 onboarding.completed 键）不应弹出首次引导")
	}
}
