package app

import (
	"path/filepath"
	"testing"

	"github.com/rs/zerolog"

	"github.com/bailicode/baili-desk/internal/config"
	"github.com/bailicode/baili-desk/internal/store"
)

func TestNormalizeLocaleMode(t *testing.T) {
	cases := map[string]string{
		"":         LocaleAuto,
		"auto":     LocaleAuto,
		"system":   LocaleAuto,
		"zh":       LocaleZhCN,
		"zh-CN":    LocaleZhCN,
		"zh_CN":    LocaleZhCN,
		"zh-TW":    LocaleZhCN,
		"zh-Hans":  LocaleZhCN,
		"en":       LocaleEn,
		"en-US":    LocaleEn,
		"en_GB":    LocaleEn,
		"ja":       LocaleJa,
		"ja-JP":    LocaleJa,
		"ja_JP":    LocaleJa,
		"jp":       LocaleJa,
		"fr-FR":    LocaleAuto,
		"nonsense": LocaleAuto,
	}
	for in, want := range cases {
		if got := normalizeLocaleMode(in); got != want {
			t.Errorf("normalizeLocaleMode(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestDetectSystemLocaleFromTags(t *testing.T) {
	tests := []struct {
		name string
		tags []string
		want string
	}{
		{"chinese", []string{"zh-CN", "en-US"}, LocaleZhCN},
		{"traditional chinese", []string{"zh-Hant-TW"}, LocaleZhCN},
		{"japanese", []string{"ja-JP", "en-US"}, LocaleJa},
		{"japanese posix", []string{"ja_JP.UTF-8"}, LocaleJa},
		{"english", []string{"en-GB"}, LocaleEn},
		{"secondary match", []string{"fr-FR", "ja-JP"}, LocaleJa},
		{"unsupported fallback to en", []string{"de-DE", "fr-FR"}, LocaleEn},
		{"posix C skipped", []string{"C.UTF-8", "POSIX"}, ""},
		{"empty", nil, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := detectSystemLocaleFromTags(tc.tags); got != tc.want {
				t.Errorf("detectSystemLocaleFromTags(%v) = %q, want %q", tc.tags, got, tc.want)
			}
		})
	}
}

func TestResolveEffectiveLocale(t *testing.T) {
	if got := resolveEffectiveLocale(LocaleAuto, []string{"ja-JP"}); got != LocaleJa {
		t.Fatalf("auto + ja-JP = %q, want %q", got, LocaleJa)
	}
	if got := resolveEffectiveLocale(LocaleEn, []string{"zh-CN"}); got != LocaleEn {
		t.Fatalf("manual en overrides zh-CN = %q, want %q", got, LocaleEn)
	}
	if got := resolveEffectiveLocale(LocaleAuto, nil); got != LocaleEn {
		t.Fatalf("auto + empty = %q, want %q", got, LocaleEn)
	}
}

func TestLocalePersistence(t *testing.T) {
	origFn := systemLocaleTagsFn
	systemLocaleTagsFn = func() []string { return []string{"ja-JP"} }
	t.Cleanup(func() { systemLocaleTagsFn = origFn })

	st, err := store.Open(filepath.Join(t.TempDir(), "test.db"), nil)
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })

	a := &App{
		cfg:   config.Default(),
		log:   zerolog.Nop(),
		store: st,
	}

	if got := a.GetLocale(); got != LocaleAuto {
		t.Fatalf("default GetLocale() = %q, want %q", got, LocaleAuto)
	}
	if got := a.GetSystemLocale(); got != LocaleJa {
		t.Fatalf("GetSystemLocale() = %q, want %q", got, LocaleJa)
	}
	if got := a.currentLocale(); got != LocaleJa {
		t.Fatalf("currentLocale() under auto+ja = %q, want %q", got, LocaleJa)
	}
	if got := a.currentAppTitle(); got != defaultAppTitleJa {
		t.Fatalf("currentAppTitle() under ja = %q, want %q", got, defaultAppTitleJa)
	}

	if err := a.SetLocale("en"); err != nil {
		t.Fatalf("SetLocale(en): %v", err)
	}
	if got := a.GetLocale(); got != LocaleEn {
		t.Fatalf("GetLocale() after SetLocale(en) = %q, want %q", got, LocaleEn)
	}
	if got := a.currentAppTitle(); got != defaultAppTitleEn {
		t.Fatalf("currentAppTitle() after SetLocale(en) = %q, want %q", got, defaultAppTitleEn)
	}

	if err := a.SetLocale("auto"); err != nil {
		t.Fatalf("SetLocale(auto): %v", err)
	}
	if got := a.currentLocale(); got != LocaleJa {
		t.Fatalf("currentLocale() after reset to auto = %q, want %q", got, LocaleJa)
	}
}

func TestFormatResourceTooltipLocalized(t *testing.T) {
	r := DashboardResources{
		Available:           true,
		CPUPercent:          12.5,
		MemoryBytes:         8 * 1024 * 1024 * 1024,
		TotalMemoryBytes:    32 * 1024 * 1024 * 1024,
		GpuAvailable:        false,
	}
	if got := formatResourceTooltip(r, LocaleEn); got != "Baili Workbench · CPU 12.5% · Memory 8.00 GB / 32.00 GB · VRAM N/A · Net —" {
		t.Errorf("en tooltip = %q", got)
	}
	if got := formatResourceTooltip(r, LocaleJa); got != "百里ワークベンチ · CPU 12.5% · メモリ 8.00 GB / 32.00 GB · VRAM 利用不可 · 通信 —" {
		t.Errorf("ja tooltip = %q", got)
	}
	if got := formatResourceTooltipWithTitle(r, LocaleZhCN, "小李工作台"); got != "小李工作台 · CPU 12.5% · 内存 8.00 GB / 32.00 GB · 显存 不可用 · 流量 —" {
		t.Errorf("custom title tooltip = %q", got)
	}
}

func TestLocalizedAppTitleMapsLegacyDefault(t *testing.T) {
	if defaultAppTitleZh != "百里工作台" {
		t.Fatalf("defaultAppTitleZh = %q, want %q", defaultAppTitleZh, "百里工作台")
	}
	if got := localizedAppTitle(LocaleZhCN, "百里觅码工作台"); got != "百里工作台" {
		t.Fatalf("zh legacy title = %q, want %q", got, "百里工作台")
	}
	if got := localizedAppTitle(LocaleEn, "百里觅码工作台"); got != "Baili Workbench" {
		t.Fatalf("en legacy title = %q, want %q", got, "Baili Workbench")
	}
	if got := localizedAppTitle(LocaleJa, "百里觅码工作台"); got != "百里ワークベンチ" {
		t.Fatalf("ja legacy title = %q, want %q", got, "百里ワークベンチ")
	}
	if got := localizedAppTitle(LocaleZhCN, "我的自定义工作台"); got != "我的自定义工作台" {
		t.Fatalf("custom title = %q, want preserved", got)
	}
}
