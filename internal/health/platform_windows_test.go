//go:build windows

package health

import (
	"context"
	"testing"
	"time"

	"github.com/rs/zerolog"
)

func TestWindowsMonitorRectDeduplication(t *testing.T) {
	in := []rect{
		{Left: 0, Top: 0, Right: 1920, Bottom: 1080},
		{Left: 0, Top: 0, Right: 1920, Bottom: 1080}, // 复制屏/镜像屏重复坐标
		{Left: 1920, Top: 0, Right: 3840, Bottom: 1080},
		{Left: 10, Top: 10, Right: 10, Bottom: 10}, // 无效零宽高
	}
	got := deduplicateMonitorRects(in)
	if len(got) != 2 {
		t.Fatalf("期望去重后剩余 2 块独立显示器，实际=%d (%+v)", len(got), got)
	}
}

func TestWindowsLowLevelKeyboardHookInstallAndCleanUnhook(t *testing.T) {
	if !shouldSwallowKeyEvent(0, true) {
		t.Fatal("HC_ACTION(0) 且阻断开启时必须吞掉按键")
	}
	if shouldSwallowKeyEvent(0, false) || shouldSwallowKeyEvent(-1, true) {
		t.Fatal("阻断关闭或 nCode<0 时不得吞掉按键")
	}
	if err := testInstallKeyboardHookRoundTrip(); err != nil {
		t.Fatalf("Windows WH_KEYBOARD_LL 安装与卸载自检失败: %v", err)
	}
	if kbHookBlockAll.Load() {
		t.Fatal("测试完成后键盘拦截标志必须为 false")
	}
}

func TestWindowsLowLevelMouseHookPolicyAndRoundTrip(t *testing.T) {
	full := rect{Left: 0, Top: 0, Right: 1920, Bottom: 1080}
	inset := insetMonitorRect(full, 2)
	if inset != (rect{Left: 2, Top: 2, Right: 1918, Bottom: 1078}) {
		t.Fatalf("insetMonitorRect(2) 结果异常: %+v", inset)
	}
	tiny := rect{Left: 0, Top: 0, Right: 4, Bottom: 4}
	if got := insetMonitorRect(tiny, 2); got != tiny {
		t.Fatalf("过小矩形不应缩进成空区域: %+v", got)
	}
	if !ptInRect(point{X: 100, Y: 100}, full) || ptInRect(point{X: 1920, Y: 100}, full) || ptInRect(point{X: -1, Y: 0}, full) {
		t.Fatal("ptInRect 边界判定异常")
	}

	const mainHwnd = uintptr(0x1001)
	const otherHwnd = uintptr(0x2002)
	inside := point{X: 500, Y: 500}
	outside := point{X: 2000, Y: 500}

	// mouseModeOff / nCode<0 永不拦截
	if shouldSwallowMouseEvent(0, wmLButtonDn, mouseModeOff, outside, full, otherHwnd, mainHwnd, true) {
		t.Fatal("mouseModeOff 不得拦截鼠标")
	}
	if shouldSwallowMouseEvent(-1, wmLButtonDn, mouseModeBlockAll, inside, full, mainHwnd, mainHwnd, false) {
		t.Fatal("nCode<0 不得拦截鼠标")
	}

	// mouseModeBlockAll 全量拦截（含移动、左键、右键、滚轮）
	for _, msg := range []uintptr{wmMouseMove, wmLButtonDn, wmLButtonUp, wmRButtonDn, wmRButtonUp, wmMButtonDn, wmMouseWheel, wmMouseHWheel, wmXButtonDn} {
		if !shouldSwallowMouseEvent(0, msg, mouseModeBlockAll, inside, full, mainHwnd, mainHwnd, false) {
			t.Fatalf("mouseModeBlockAll 必须拦截消息 0x%X", msg)
		}
	}

	// mouseModeAllowLockScreenOnly: 移动放行，非左键全局拦截，左键仅前景无遮挡主窗口内放行
	if shouldSwallowMouseEvent(0, wmMouseMove, mouseModeAllowLockScreenOnly, outside, full, otherHwnd, mainHwnd, true) {
		t.Fatal("AllowLockScreenOnly 应允许光标移动")
	}
	for _, msg := range []uintptr{wmRButtonDn, wmRButtonUp, wmMButtonDn, wmMButtonUp, wmMouseWheel, wmMouseHWheel, wmXButtonDn, wmXButtonUp} {
		if !shouldSwallowMouseEvent(0, msg, mouseModeAllowLockScreenOnly, inside, full, mainHwnd, mainHwnd, false) {
			t.Fatalf("AllowLockScreenOnly 必须拦截非左键消息 0x%X", msg)
		}
	}
	if shouldSwallowMouseEvent(0, wmLButtonDn, mouseModeAllowLockScreenOnly, inside, full, mainHwnd, mainHwnd, false) {
		t.Fatal("前景无遮挡主窗口内左键按下应放行")
	}
	if shouldSwallowMouseEvent(0, wmLButtonUp, mouseModeAllowLockScreenOnly, inside, full, mainHwnd, mainHwnd, false) {
		t.Fatal("前景无遮挡主窗口内左键抬起应放行")
	}
	if !shouldSwallowMouseEvent(0, wmLButtonDn, mouseModeAllowLockScreenOnly, outside, full, mainHwnd, mainHwnd, false) {
		t.Fatal("主屏范围外左键必须拦截")
	}
	if !shouldSwallowMouseEvent(0, wmLButtonDn, mouseModeAllowLockScreenOnly, inside, full, otherHwnd, mainHwnd, false) {
		t.Fatal("前台不是主窗口时左键必须拦截")
	}
	if !shouldSwallowMouseEvent(0, wmLButtonDn, mouseModeAllowLockScreenOnly, inside, full, mainHwnd, mainHwnd, true) {
		t.Fatal("主窗口上方存在外部可见窗口遮挡时左键必须拦截")
	}
	if !shouldSwallowMouseEvent(0, wmLButtonDn, mouseModeAllowLockScreenOnly, inside, full, 0, 0, false) {
		t.Fatal("mainHwnd=0 时左键必须拦截")
	}

	if err := testInstallMouseHookRoundTrip(); err != nil {
		t.Fatalf("Windows WH_MOUSE_LL 安装与卸载自检失败: %v", err)
	}
	if mouseHookMode.Load() != mouseModeOff {
		t.Fatalf("测试完成后 mouseHookMode 必须为 mouseModeOff，实际=%d", mouseHookMode.Load())
	}
}

func TestWindowsPlatformIdleAndMediaNoneAndSessionMonitor(t *testing.T) {
	p := newDefaultPlatform(zerolog.Nop())
	caps := p.Capabilities()
	if !caps.KeyboardHookSupported || !caps.MultiMonitorSupported || !caps.MediaControlSupported {
		t.Fatalf("Windows 平台应报告完整原生能力: %+v", caps)
	}

	if idle := p.IdleSeconds(); idle < 0 {
		t.Fatalf("IdleSeconds 不应为负: %d", idle)
	}

	// none 模式必须零副作用直接返回
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	paused, err := p.PauseMedia(ctx, MediaModeNone)
	if err != nil || paused {
		t.Fatalf("MediaModeNone 应返回 (false, nil)，实际=(%v, %v)", paused, err)
	}

	// 实机调用 WinRT GSMTC (video 模式) 与 WASAPI 枚举不应崩溃或挂起
	ctx2, cancel2 := context.WithTimeout(context.Background(), 800*time.Millisecond)
	defer cancel2()
	_, _ = pauseGSMTCSessions(ctx2, MediaModeVideo)
	_, _ = activeAudioProcessIDs()

	// 会话监控启停干净退出
	stop := p.StartSessionMonitor(func(bool) {})
	stop()
}
