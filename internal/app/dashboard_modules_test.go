package app

import (
	"runtime"
	"testing"

	"github.com/rs/zerolog"

	"github.com/bailicode/baili-desk/internal/config"
	"github.com/bailicode/baili-desk/internal/gpu"
	"github.com/bailicode/baili-desk/internal/modules"
	"github.com/bailicode/baili-desk/internal/ports"
	"github.com/bailicode/baili-desk/internal/processes"
	"github.com/bailicode/baili-desk/internal/traffic"
	"github.com/bailicode/baili-desk/internal/trendshift"
)

func minimalFocusModules() modules.Config {
	return modules.Config{
		Todo:       true,
		Notes:      true,
		Health:     true,
		Invest:     false,
		Music:      false,
		TrendShift: false,
		AINews:     false,
		Tools:      false,
	}
}

func TestGetDashboardMinimalModulesNoWarnings(t *testing.T) {
	a := &App{
		cfg:     config.Default(),
		log:     zerolog.Nop(),
		modules: minimalFocusModules(),
	}
	d := a.GetDashboard()
	if len(d.Warnings) != 0 {
		t.Fatalf("极简专注模式下不应返回任何降级告警，实际 %+v", d.Warnings)
	}
	if d.Trend.LoadError != "" {
		t.Fatalf("禁用榜单模块时 Trend.LoadError 应为空，实际 %q", d.Trend.LoadError)
	}
	if d.Ports.Message != "" {
		t.Fatalf("禁用系统工具时 Ports.Message 应为空，实际 %q", d.Ports.Message)
	}
	if d.GPU.Message != "" {
		t.Fatalf("禁用系统工具时 GPU.Message 应为空，实际 %q", d.GPU.Message)
	}
}

func TestGetDashboardDisabledModuleBeforeRestartNoWarnings(t *testing.T) {
	// 模拟运行中刚关闭模块（服务实例仍非 nil、但模块开关已置 false）
	a := &App{
		cfg:     config.Default(),
		log:     zerolog.Nop(),
		modules: minimalFocusModules(),
		ts:      trendshift.New(nil),
		ports:   ports.New(),
		gpu:     gpu.New(),
		procs:   processes.New(),
	}
	defer func() {
		_ = a.gpu.Close()
		_ = a.procs.Close()
	}()

	d := a.GetDashboard()
	if len(d.Warnings) != 0 {
		t.Fatalf("禁用模块尚未重启卸载时不应产生降级告警，实际 %+v", d.Warnings)
	}
	if d.Trend.LoadError != "" {
		t.Fatalf("禁用榜单模块时不应返回 Trend.LoadError，实际 %q", d.Trend.LoadError)
	}
	if d.Ports.Message != "" {
		t.Fatalf("禁用系统工具时不应返回 Ports.Message，实际 %q", d.Ports.Message)
	}
	if d.GPU.Message != "" {
		t.Fatalf("禁用系统工具时不应返回 GPU.Message，实际 %q", d.GPU.Message)
	}
}

func TestGetDashboardReenabledPendingRestartNoWarningsAndNoPanic(t *testing.T) {
	// 模拟重新开启模块但尚未重启应用（服务实例仍为 nil）
	a := &App{
		cfg:     config.Default(),
		log:     zerolog.Nop(),
		modules: modules.Config{TrendShift: true, Tools: true},
	}

	d := a.GetDashboard()
	if len(d.Warnings) != 0 {
		t.Fatalf("重新启用但待重启的模块不应弹出降级告警，实际 %+v", d.Warnings)
	}
	if d.Trend.LoadError != "开源榜单已启用，重启应用后加载" {
		t.Fatalf("期望榜单重启提示，实际 %q", d.Trend.LoadError)
	}
	if d.Ports.Message != "端口监控已启用，重启应用后生效" {
		t.Fatalf("期望端口重启提示，实际 %q", d.Ports.Message)
	}

	if _, err := a.ListListeningPorts(); err == nil {
		t.Fatal("a.ports 为 nil 时 ListListeningPorts 应返回错误而非 panic")
	}
	if _, err := a.GetGpuSnapshot(); err == nil {
		t.Fatal("a.gpu 为 nil 时 GetGpuSnapshot 应返回错误而非 panic")
	}
	if _, err := a.KillGpuProcess(1); err == nil {
		t.Fatal("a.gpu 为 nil 时 KillGpuProcess 应返回错误而非 panic")
	}
}

func TestResourceOverviewAvailableWhenToolsModuleDisabled(t *testing.T) {
	a := &App{
		cfg:     config.Default(),
		log:     zerolog.Nop(),
		modules: minimalFocusModules(),
		gpu:     gpu.New(),
		procs:   processes.New(),
		traffic: traffic.New(),
	}
	defer func() {
		_ = a.gpu.Close()
		_ = a.procs.Close()
		_ = a.traffic.Close()
	}()

	ov := a.GetResourceOverview()
	if ov.Resources.Message == "进程采集服务未初始化" {
		t.Fatalf("关闭系统工具模块后状态栏仍应初始化进程采集: %+v", ov.Resources)
	}
	if runtime.GOOS == "windows" {
		if !ov.Resources.Available {
			t.Fatalf("Windows 上关闭系统工具后状态栏 CPU/内存应保持可用: %+v", ov.Resources)
		}
		if !ov.Resources.TrafficAvailable {
			t.Fatalf("Windows 上关闭系统工具后状态栏流量应保持可用: %+v", ov.Resources)
		}
	}
}
