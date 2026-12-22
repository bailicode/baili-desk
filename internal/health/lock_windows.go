//go:build windows

package health

import (
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/bailicode/baili-desk/internal/winui"
)

var (
	modUser32   = windows.NewLazySystemDLL("user32.dll")
	modGdi32    = windows.NewLazySystemDLL("gdi32.dll")
	modKernel32 = windows.NewLazySystemDLL("kernel32.dll")
	modWtsapi32 = windows.NewLazySystemDLL("wtsapi32.dll")
	modDwmapi   = windows.NewLazySystemDLL("dwmapi.dll")

	procGetLastInputInfo         = modUser32.NewProc("GetLastInputInfo")
	procEnumWindows              = modUser32.NewProc("EnumWindows")
	procIsWindowVisible          = modUser32.NewProc("IsWindowVisible")
	procIsIconic                 = modUser32.NewProc("IsIconic")
	procGetForegroundWindow      = modUser32.NewProc("GetForegroundWindow")
	procGetWindowThreadProcessId = modUser32.NewProc("GetWindowThreadProcessId")
	procGetWindowTextLengthW     = modUser32.NewProc("GetWindowTextLengthW")
	procGetWindowTextW           = modUser32.NewProc("GetWindowTextW")
	procGetClassNameW            = modUser32.NewProc("GetClassNameW")
	procGetWindow                = modUser32.NewProc("GetWindow")
	procGetWindowRect            = modUser32.NewProc("GetWindowRect")
	procGetWindowLongW           = modUser32.NewProc("GetWindowLongW")
	procClipCursor               = modUser32.NewProc("ClipCursor")
	procGetCursorPos             = modUser32.NewProc("GetCursorPos")
	procSendMessageTimeoutW      = modUser32.NewProc("SendMessageTimeoutW")
	procSetWindowsHookExW        = modUser32.NewProc("SetWindowsHookExW")
	procUnhookWindowsHookEx      = modUser32.NewProc("UnhookWindowsHookEx")
	procCallNextHookEx           = modUser32.NewProc("CallNextHookEx")
	procGetMessageW              = modUser32.NewProc("GetMessageW")
	procTranslateMessage         = modUser32.NewProc("TranslateMessage")
	procDispatchMessageW         = modUser32.NewProc("DispatchMessageW")
	procPostThreadMessageW       = modUser32.NewProc("PostThreadMessageW")
	procRegisterClassExW         = modUser32.NewProc("RegisterClassExW")
	procCreateWindowExW          = modUser32.NewProc("CreateWindowExW")
	procDestroyWindow            = modUser32.NewProc("DestroyWindow")
	procDefWindowProcW           = modUser32.NewProc("DefWindowProcW")
	procShowWindow               = modUser32.NewProc("ShowWindow")
	procSetWindowPos             = modUser32.NewProc("SetWindowPos")
	procEnumDisplayMonitors      = modUser32.NewProc("EnumDisplayMonitors")
	procMonitorFromWindow        = modUser32.NewProc("MonitorFromWindow")
	procGetMonitorInfoW          = modUser32.NewProc("GetMonitorInfoW")
	procInvalidateRect           = modUser32.NewProc("InvalidateRect")
	procBeginPaint               = modUser32.NewProc("BeginPaint")
	procEndPaint                 = modUser32.NewProc("EndPaint")
	procFillRect                 = modUser32.NewProc("FillRect")
	procDrawTextW                = modUser32.NewProc("DrawTextW")
	procGetClientRect            = modUser32.NewProc("GetClientRect")

	procCreateSolidBrush       = modGdi32.NewProc("CreateSolidBrush")
	procDeleteObject           = modGdi32.NewProc("DeleteObject")
	procCreateFontW            = modGdi32.NewProc("CreateFontW")
	procSelectObject           = modGdi32.NewProc("SelectObject")
	procSetTextColor           = modGdi32.NewProc("SetTextColor")
	procSetBkMode              = modGdi32.NewProc("SetBkMode")
	procCreateCompatibleDC     = modGdi32.NewProc("CreateCompatibleDC")
	procCreateCompatibleBitmap = modGdi32.NewProc("CreateCompatibleBitmap")
	procBitBlt                 = modGdi32.NewProc("BitBlt")
	procDeleteDC               = modGdi32.NewProc("DeleteDC")

	procGetTickCount       = modKernel32.NewProc("GetTickCount")
	procGetCurrentThreadId = modKernel32.NewProc("GetCurrentThreadId")
	procGetModuleHandleW   = modKernel32.NewProc("GetModuleHandleW")

	procWTSRegisterSessionNotification   = modWtsapi32.NewProc("WTSRegisterSessionNotification")
	procWTSUnRegisterSessionNotification = modWtsapi32.NewProc("WTSUnRegisterSessionNotification")

	procDwmGetWindowAttribute = modDwmapi.NewProc("DwmGetWindowAttribute")
)

const (
	whKeyboardLL  = 13
	whMouseLL     = 14
	wmQuit        = 0x0012
	wmClose       = 0x0010
	wmPaint       = 0x000F
	wmEraseBkgnd  = 0x0014
	wmMouseAct    = 0x0021
	wmMouseMove   = 0x0200
	wmLButtonDn   = 0x0201
	wmLButtonUp   = 0x0202
	wmRButtonDn   = 0x0204
	wmRButtonUp   = 0x0205
	wmMButtonDn   = 0x0207
	wmMButtonUp   = 0x0208
	wmMouseWheel  = 0x020A
	wmXButtonDn   = 0x020B
	wmXButtonUp   = 0x020C
	wmMouseHWheel = 0x020E
	wmKeyDown     = 0x0100
	wmSysKeyDown  = 0x0104

	mouseModeOff                 int32 = 0
	mouseModeBlockAll            int32 = 1
	mouseModeAllowLockScreenOnly int32 = 2

	gwHwndPrev      = 3
	gwlExStyle      = ^uintptr(19) // (int)-20
	wsExTransparent = 0x00000020
	wsExLayered     = 0x00080000
	dwmwaCloaked    = 14

	maNoActivateAndEat = 4

	swShowNoActivate = 4

	hwndTopmost = ^uintptr(0) // (HWND)-1
	hwndMessage = ^uintptr(2) // (HWND)-3

	swpNoSize     = 0x0001
	swpNoMove     = 0x0002
	swpNoActivate = 0x0010
	swpShowWindow = 0x0040

	wsPopup    = 0x80000000
	wsVisible  = 0x10000000

	wsExTopmost    = 0x00000008
	wsExToolWindow = 0x00000080
	wsExNoActivate = 0x08000000

	monitorDefaultToNearest = 2
	dtCenter                = 0x00000001
	dtSingleLine            = 0x00000020
	dtNoClip                = 0x00000100
	bkTransparent           = 1
	srcCopy                 = 0x00CC0020
)

type rect struct {
	Left, Top, Right, Bottom int32
}

type point struct {
	X, Y int32
}

type monitorInfo struct {
	CbSize    uint32
	RcMonitor rect
	RcWork    rect
	DwFlags   uint32
}

type winMsg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
}

type wndClassExW struct {
	cbSize        uint32
	style         uint32
	lpfnWndProc   uintptr
	cbClsExtra    int32
	cbWndExtra    int32
	hInstance     uintptr
	hIcon         uintptr
	hCursor       uintptr
	hbrBackground uintptr
	lpszMenuName  *uint16
	lpszClassName *uint16
	hIconSm       uintptr
}

type paintStruct struct {
	hdc         uintptr
	fErase      int32
	rcPaint     rect
	fRestore    int32
	fIncUpdate  int32
	rgbReserved [32]byte
}

// ---------------------------------------------------------------------------
// 单例底层键盘钩子（WH_KEYBOARD_LL）—— 强制休息期间 100% 吞掉所有键盘输入
// ---------------------------------------------------------------------------
//
// 为什么必须用包级单例 syscall.NewCallback + 原子开关：
// 1. Go 的 syscall.NewCallback trampoline 不可 GC 回收，多次创建会泄漏。
// 2. Windows 要求 LowLevelKeyboardProc 必须在极短时间内返回，否则会静默卸载钩子；
//    这里仅做一次无锁原子读（纳秒级），强制休息激活时直接返回 1 丢弃所有按键事件
//    （涵盖 Win 键、Alt+Tab、Alt+F4、Ctrl+Esc、Ctrl+Shift+Esc、Esc、所有字符与功能键）。
func shouldSwallowKeyEvent(nCode int32, blocking bool) bool {
	return nCode >= 0 && blocking
}

var (
	kbHookBlockAll atomic.Bool
	kbHookProc     = syscall.NewCallback(func(nCode, wParam, lParam uintptr) uintptr {
		defer func() { _ = recover() }()
		if shouldSwallowKeyEvent(int32(nCode), kbHookBlockAll.Load()) {
			return 1 // 返回非零：Windows 立即丢弃本次按键，不再向下派发给任何窗口或 Shell
		}
		r, _, _ := procCallNextHookEx.Call(0, nCode, wParam, lParam)
		return r
	})

	mouseHookMode   atomic.Int32
	lockMainHwnd    atomic.Uintptr
	lockRectMu      sync.RWMutex
	lockAllowedRect rect

	// 单例底层鼠标钩子（WH_MOUSE_LL）。
	// 严禁把回调 lParam(uintptr) 强制转换为 unsafe.Pointer（go vet unsafeptr 报错），
	// 因此仅在 AllowLockControls 的左键按下/抬起分支调用 GetCursorPos 读取屏幕坐标。
	mouseHookProc = syscall.NewCallback(func(nCode, wParam, lParam uintptr) uintptr {
		defer func() { _ = recover() }()
		mode := mouseHookMode.Load()
		nc := int32(nCode)
		if nc < 0 || mode == mouseModeOff {
			r, _, _ := procCallNextHookEx.Call(0, nCode, wParam, lParam)
			return r
		}
		if mode == mouseModeBlockAll {
			return 1
		}
		// mouseModeAllowLockScreenOnly 快速路径：移动放行，非左键直接吞掉（零多余系统调用）。
		if wParam == wmMouseMove {
			r, _, _ := procCallNextHookEx.Call(0, nCode, wParam, lParam)
			return r
		}
		if wParam != wmLButtonDn && wParam != wmLButtonUp {
			return 1
		}
		var pt point
		ok, _, _ := procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
		if ok == 0 {
			return 1
		}
		mainHwnd := lockMainHwnd.Load()
		fgHwnd, _, _ := procGetForegroundWindow.Call()
		lockRectMu.RLock()
		allowed := lockAllowedRect
		lockRectMu.RUnlock()
		occluded := false
		if mainHwnd != 0 && fgHwnd == mainHwnd && ptInRect(pt, allowed) {
			occluded = isPointOccludedByForeignWindow(mainHwnd, pt)
		}
		if shouldSwallowMouseEvent(nc, wParam, mode, pt, allowed, fgHwnd, mainHwnd, occluded) {
			return 1
		}
		r, _, _ := procCallNextHookEx.Call(0, nCode, wParam, lParam)
		return r
	})
)

func insetMonitorRect(r rect, inset int32) rect {
	if inset <= 0 {
		return r
	}
	if (r.Right-r.Left) <= 2*inset || (r.Bottom-r.Top) <= 2*inset {
		return r
	}
	return rect{
		Left:   r.Left + inset,
		Top:    r.Top + inset,
		Right:  r.Right - inset,
		Bottom: r.Bottom - inset,
	}
}

func ptInRect(p point, r rect) bool {
	return p.X >= r.Left && p.X < r.Right && p.Y >= r.Top && p.Y < r.Bottom
}

func shouldSwallowMouseEvent(
	nCode int32,
	wParam uintptr,
	mode int32,
	pt point,
	allowedRect rect,
	fgHwnd, mainHwnd uintptr,
	occluded bool,
) bool {
	if nCode < 0 || mode == mouseModeOff {
		return false
	}
	if mode == mouseModeBlockAll {
		return true
	}
	// mouseModeAllowLockScreenOnly
	if wParam == wmMouseMove {
		return false
	}
	if wParam == wmLButtonDn || wParam == wmLButtonUp {
		return !(mainHwnd != 0 && fgHwnd == mainHwnd && ptInRect(pt, allowedRect) && !occluded)
	}
	return true
}

// isPointOccludedByForeignWindow 沿 Z 轴向上检查主窗口上方是否存在可见且非点击穿透的外部窗口覆盖 pt。
// 全部使用纯内核态读接口（无跨线程 SendMessage / WM_NCHITTEST），不会因外部程序无响应而阻塞钩子线程。
func isPointOccludedByForeignWindow(mainHwnd uintptr, pt point) bool {
	if mainHwnd == 0 {
		return false
	}
	myPID := windows.GetCurrentProcessId()
	h := mainHwnd
	for i := 0; i < 64; i++ {
		next, _, _ := procGetWindow.Call(h, gwHwndPrev)
		if next == 0 {
			return false
		}
		h = next
		var pid uint32
		_, _, _ = procGetWindowThreadProcessId.Call(h, uintptr(unsafe.Pointer(&pid)))
		if pid == myPID {
			continue
		}
		vis, _, _ := procIsWindowVisible.Call(h)
		if vis == 0 {
			continue
		}
		var cloaked uint32
		hr, _, _ := procDwmGetWindowAttribute.Call(h, dwmwaCloaked, uintptr(unsafe.Pointer(&cloaked)), unsafe.Sizeof(cloaked))
		if hr == 0 && cloaked != 0 {
			continue
		}
		ex, _, _ := procGetWindowLongW.Call(h, gwlExStyle)
		if ex&(wsExLayered|wsExTransparent) == (wsExLayered | wsExTransparent) {
			continue
		}
		var rc rect
		ok, _, _ := procGetWindowRect.Call(h, uintptr(unsafe.Pointer(&rc)))
		if ok == 0 || rc.Right <= rc.Left || rc.Bottom <= rc.Top {
			continue
		}
		if ptInRect(pt, rc) {
			return true
		}
	}
	return false
}

// 副屏原生遮罩共享绘制数据（热更新倒计时文本，零闪烁双缓冲重绘）。
var (
	shieldStateMu      sync.RWMutex
	shieldTitle        string
	shieldCountdown    string
	shieldSubtitle     string
	shieldClassOnce    sync.Once
	shieldClassNamePtr *uint16

	shieldWndProc = syscall.NewCallback(func(hwnd, msg, wParam, lParam uintptr) uintptr {
		defer func() { _ = recover() }()
		switch msg {
		case wmClose:
			// 锁屏期间禁止通过 Alt+F4 或外部关闭副屏遮罩
			return 0
		case wmMouseAct:
			return maNoActivateAndEat
		case wmLButtonDn, wmRButtonDn, wmMouseWheel, wmKeyDown, wmSysKeyDown:
			return 0
		case wmEraseBkgnd:
			return 1
		case wmPaint:
			paintShieldWindow(hwnd)
			return 0
		}
		r, _, _ := procDefWindowProcW.Call(hwnd, msg, wParam, lParam)
		return r
	})
)

func paintShieldWindow(hwnd uintptr) {
	var ps paintStruct
	hdc, _, _ := procBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
	if hdc == 0 {
		return
	}
	defer procEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))

	var rc rect
	_, _, _ = procGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&rc)))
	w := rc.Right - rc.Left
	h := rc.Bottom - rc.Top
	if w <= 0 || h <= 0 {
		return
	}

	memDC, _, _ := procCreateCompatibleDC.Call(hdc)
	if memDC == 0 {
		return
	}
	defer procDeleteDC.Call(memDC)

	bmp, _, _ := procCreateCompatibleBitmap.Call(hdc, uintptr(w), uintptr(h))
	if bmp == 0 {
		return
	}
	defer procDeleteObject.Call(bmp)

	oldBmp, _, _ := procSelectObject.Call(memDC, bmp)
	defer procSelectObject.Call(memDC, oldBmp)

	// 深炭黑底色 (#0C0D10 -> BGR 0x100D0C)，与工作台精密工坊暗色主题一致
	bgBrush, _, _ := procCreateSolidBrush.Call(0x00100D0C)
	if bgBrush != 0 {
		_, _, _ = procFillRect.Call(memDC, uintptr(unsafe.Pointer(&rc)), bgBrush)
		_, _, _ = procDeleteObject.Call(bgBrush)
	}

	// 顶部与居中微弱琥珀金点缀条 (#F0A32A -> BGR 0x2AA3F0)
	accentBrush, _, _ := procCreateSolidBrush.Call(0x002AA3F0)
	if accentBrush != 0 {
		topBar := rect{Left: 0, Top: 0, Right: w, Bottom: 3}
		_, _, _ = procFillRect.Call(memDC, uintptr(unsafe.Pointer(&topBar)), accentBrush)
		pillW := int32(64)
		pill := rect{Left: (w - pillW) / 2, Top: h/2 - 124, Right: (w + pillW) / 2, Bottom: h/2 - 120}
		_, _, _ = procFillRect.Call(memDC, uintptr(unsafe.Pointer(&pill)), accentBrush)
		_, _, _ = procDeleteObject.Call(accentBrush)
	}

	shieldStateMu.RLock()
	title := shieldTitle
	countdown := shieldCountdown
	subtitle := shieldSubtitle
	shieldStateMu.RUnlock()

	_, _, _ = procSetBkMode.Call(memDC, bkTransparent)

	drawCenteredText(memDC, title, 34, 600, 0x00F5F6F8, rect{Left: 40, Top: h/2 - 100, Right: w - 40, Bottom: h/2 - 42})
	drawCenteredText(memDC, countdown, 86, 700, 0x002AA3F0, rect{Left: 40, Top: h/2 - 36, Right: w - 40, Bottom: h/2 + 64})
	drawCenteredText(memDC, subtitle, 19, 400, 0x00998A82, rect{Left: 40, Top: h/2 + 78, Right: w - 40, Bottom: h/2 + 120})

	_, _, _ = procBitBlt.Call(hdc, 0, 0, uintptr(w), uintptr(h), memDC, 0, 0, srcCopy)
}

func drawCenteredText(hdc uintptr, text string, height int32, weight int32, colorBGR uint32, box rect) {
	if text == "" {
		return
	}
	face, _ := windows.UTF16PtrFromString("Microsoft YaHei UI")
	font, _, _ := procCreateFontW.Call(
		uintptr(uint32(-height)), 0, 0, 0, uintptr(weight),
		0, 0, 0, 1 /* DEFAULT_CHARSET */, 0, 0, 5 /* CLEARTYPE_QUALITY */, 0,
		uintptr(unsafe.Pointer(face)),
	)
	var oldFont uintptr
	if font != 0 {
		oldFont, _, _ = procSelectObject.Call(hdc, font)
		defer func() {
			_, _, _ = procSelectObject.Call(hdc, oldFont)
			_, _, _ = procDeleteObject.Call(font)
		}()
	}
	_, _, _ = procSetTextColor.Call(hdc, uintptr(colorBGR))
	u16, err := windows.UTF16FromString(text)
	if err != nil || len(u16) <= 1 {
		return
	}
	_, _, _ = procDrawTextW.Call(
		hdc,
		uintptr(unsafe.Pointer(&u16[0])),
		uintptr(len(u16)-1),
		uintptr(unsafe.Pointer(&box)),
		dtCenter|dtSingleLine|dtNoClip,
	)
}

// ---------------------------------------------------------------------------
// 显示器枚举与复制屏几何去重（参考 Health-reminder v1.8.5）
// ---------------------------------------------------------------------------

var (
	monEnumMu   sync.Mutex
	monEnumList []rect
	monEnumCb   = syscall.NewCallback(func(hMonitor, _, _, _ uintptr) uintptr {
		defer func() { _ = recover() }()
		var mi monitorInfo
		mi.CbSize = uint32(unsafe.Sizeof(mi))
		if r, _, _ := procGetMonitorInfoW.Call(hMonitor, uintptr(unsafe.Pointer(&mi))); r != 0 {
			monEnumList = append(monEnumList, mi.RcMonitor)
		}
		return 1
	})
)

func enumerateMonitorRects() []rect {
	monEnumMu.Lock()
	defer monEnumMu.Unlock()
	monEnumList = nil
	_, _, _ = procEnumDisplayMonitors.Call(0, 0, monEnumCb, 0)
	return deduplicateMonitorRects(monEnumList)
}

func deduplicateMonitorRects(in []rect) []rect {
	seen := make(map[rect]bool, len(in))
	out := make([]rect, 0, len(in))
	for _, r := range in {
		if r.Right <= r.Left || r.Bottom <= r.Top {
			continue
		}
		if seen[r] {
			continue
		}
		seen[r] = true
		out = append(out, r)
	}
	return out
}

func monitorRectForWindow(hwnd uintptr) (rect, bool) {
	if hwnd == 0 {
		return rect{}, false
	}
	hMon, _, _ := procMonitorFromWindow.Call(hwnd, monitorDefaultToNearest)
	if hMon == 0 {
		return rect{}, false
	}
	var mi monitorInfo
	mi.CbSize = uint32(unsafe.Sizeof(mi))
	if r, _, _ := procGetMonitorInfoW.Call(hMon, uintptr(unsafe.Pointer(&mi))); r == 0 {
		return rect{}, false
	}
	return mi.RcMonitor, true
}

// ---------------------------------------------------------------------------
// Windows 锁屏生命周期控制器（独立输入钩子线程 + 独立副屏遮罩线程 + 置顶/光标看门狗）
// 主窗口全屏与 AlwaysOnTop 由宿主的 Wails API 对称管理，原生层不修改主窗口样式/几何。
// ---------------------------------------------------------------------------

type winLockController struct {
	mu             sync.Mutex
	active         bool
	hookThreadID   uint32
	hookDone       chan struct{}
	shieldThreadID uint32
	shieldDone     chan struct{}
	watchdogStop   chan struct{}
	watchdogDone   chan struct{}
	shieldHwnds    []uintptr
}

func (c *winLockController) Enter(spec LockOverlaySpec) (bool, error) {
	c.mu.Lock()
	if c.active {
		kb := kbHookBlockAll.Load()
		c.mu.Unlock()
		return kb, nil
	}
	c.active = true
	c.mu.Unlock()

	updateShieldText(spec.Title, spec.RemainingSec, false, spec.StrictMode)

	// 1. 定位主窗口与所在显示器：主屏由 Wails 全屏窗口 + 前端覆层覆盖。
	//    不修改主窗口 GWL_STYLE 或几何尺寸，仅在 Z 轴上维持 HWND_TOPMOST 与光标约束。
	var (
		mainHwnd    uintptr
		primaryRect rect
		hasPrimary  bool
		clipRect    rect
		hasClip     bool
	)
	if hwnd, err := winui.FindMainWindow(); err == nil && hwnd != 0 {
		mainHwnd = hwnd
		if mr, ok := monitorRectForWindow(hwnd); ok {
			primaryRect = mr
			hasPrimary = true
		}
	}

	// 2. 收集除主屏外的全部副屏（复制屏已按几何去重）
	allMons := enumerateMonitorRects()
	var secondaryRects []rect
	for _, mr := range allMons {
		if !hasPrimary || mr == primaryRect {
			// 无主窗口（如测试环境）不创建副屏窗口以免遮挡测试桌面
			continue
		}
		secondaryRects = append(secondaryRects, mr)
	}

	if mainHwnd != 0 && hasPrimary {
		lockMainHwnd.Store(mainHwnd)
		lockRectMu.Lock()
		lockAllowedRect = primaryRect
		lockRectMu.Unlock()

		// 仅调整 Z 轴置顶，不触碰 GWL_STYLE / 位置 / 尺寸，保持 Wails isFullscreen 状态机一致。
		_, _, _ = procSetWindowPos.Call(mainHwnd, hwndTopmost, 0, 0, 0, 0, swpNoMove|swpNoSize|swpShowWindow)

		if spec.BlockMouse {
			// 向内缩进 2px 防止触碰屏幕边缘唤醒自动隐藏任务栏或热角。
			clipRect = insetMonitorRect(primaryRect, 2)
			hasClip = true
			_, _, _ = procClipCursor.Call(uintptr(unsafe.Pointer(&clipRect)))
		}
	}

	// 3. 在纯轻量专属 OS 线程中安装 WH_KEYBOARD_LL 与 WH_MOUSE_LL（零 GDI/窗口绘制），
	//    避免副屏绘制耗时超过 LowLevelHooksTimeout 导致系统静默卸载底层钩子。
	var (
		hookTID  uint32
		hookDone chan struct{}
		kbLocked bool
		hookErr  error
	)
	if spec.BlockKeyboard || (spec.BlockMouse && mainHwnd != 0) {
		readyCh := make(chan struct {
			tid      uint32
			kbLocked bool
			hookErr  error
		}, 1)
		hookDone = make(chan struct{})

		go func() {
			defer close(hookDone)
			runtime.LockOSThread()
			defer runtime.UnlockOSThread()

			tid32, _, _ := procGetCurrentThreadId.Call()
			tid := uint32(tid32)

			var hKbHook uintptr
			var hMouseHook uintptr
			var errOut error
			kbOK := false

			if spec.BlockKeyboard {
				kbHookBlockAll.Store(true)
				hMod, _, _ := procGetModuleHandleW.Call(0)
				hook, _, err := procSetWindowsHookExW.Call(whKeyboardLL, kbHookProc, hMod, 0)
				if hook == 0 {
					// 兜底：部分环境 hMod=0 可成功
					hook, _, err = procSetWindowsHookExW.Call(whKeyboardLL, kbHookProc, 0, 0)
				}
				if hook != 0 {
					hKbHook = hook
					kbOK = true
				} else {
					kbHookBlockAll.Store(false)
					errOut = fmt.Errorf("SetWindowsHookExW(WH_KEYBOARD_LL) 失败: %v", err)
				}
			}

			if spec.BlockMouse && mainHwnd != 0 {
				mode := mouseModeBlockAll
				if spec.AllowLockControls {
					mode = mouseModeAllowLockScreenOnly
				}
				mouseHookMode.Store(mode)
				hMod, _, _ := procGetModuleHandleW.Call(0)
				hook, _, err := procSetWindowsHookExW.Call(whMouseLL, mouseHookProc, hMod, 0)
				if hook == 0 {
					hook, _, err = procSetWindowsHookExW.Call(whMouseLL, mouseHookProc, 0, 0)
				}
				if hook != 0 {
					hMouseHook = hook
				} else {
					mouseHookMode.Store(mouseModeOff)
					if errOut == nil {
						errOut = fmt.Errorf("SetWindowsHookExW(WH_MOUSE_LL) 失败: %v", err)
					}
				}
			}

			readyCh <- struct {
				tid      uint32
				kbLocked bool
				hookErr  error
			}{tid: tid, kbLocked: kbOK, hookErr: errOut}

			var m winMsg
			for {
				r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
				if r == 0 || int32(r) == -1 {
					break
				}
				_, _, _ = procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
				_, _, _ = procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
			}

			kbHookBlockAll.Store(false)
			mouseHookMode.Store(mouseModeOff)
			lockMainHwnd.Store(0)
			_, _, _ = procClipCursor.Call(0)
			if hKbHook != 0 {
				_, _, _ = procUnhookWindowsHookEx.Call(hKbHook)
			}
			if hMouseHook != 0 {
				_, _, _ = procUnhookWindowsHookEx.Call(hMouseHook)
			}
		}()

		res := <-readyCh
		hookTID = res.tid
		kbLocked = res.kbLocked
		hookErr = res.hookErr
	}

	// 4. 在独立 OS 线程中创建并绘制所有副屏原生遮罩（与底层键鼠钩子完全隔离）
	var (
		shieldTID  uint32
		shieldDone chan struct{}
		shields    []uintptr
	)
	if len(secondaryRects) > 0 {
		sReady := make(chan struct {
			tid     uint32
			shields []uintptr
		}, 1)
		shieldDone = make(chan struct{})

		go func() {
			defer close(shieldDone)
			runtime.LockOSThread()
			defer runtime.UnlockOSThread()

			tid32, _, _ := procGetCurrentThreadId.Call()
			tid := uint32(tid32)

			created := createSecondaryShields(secondaryRects)
			sReady <- struct {
				tid     uint32
				shields []uintptr
			}{tid: tid, shields: created}

			var m winMsg
			for {
				r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
				if r == 0 || int32(r) == -1 {
					break
				}
				_, _, _ = procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
				_, _, _ = procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
			}

			for _, sh := range created {
				if sh != 0 {
					_, _, _ = procDestroyWindow.Call(sh)
				}
			}
		}()

		sRes := <-sReady
		shieldTID = sRes.tid
		shields = sRes.shields
	}

	// 5. 启动 150ms 置顶/前景/光标约束看门狗
	wdStop := make(chan struct{})
	wdDone := make(chan struct{})

	c.mu.Lock()
	c.hookThreadID = hookTID
	c.hookDone = hookDone
	c.shieldThreadID = shieldTID
	c.shieldDone = shieldDone
	c.shieldHwnds = shields
	c.watchdogStop = wdStop
	c.watchdogDone = wdDone
	c.mu.Unlock()

	if mainHwnd != 0 || len(shields) > 0 {
		go runLockWatchdog(mainHwnd, clipRect, hasClip, shields, wdStop, wdDone)
	} else {
		close(wdDone)
	}

	return kbLocked, hookErr
}

func (c *winLockController) UpdateCountdown(title string, remainingSec int, waitingConfirm bool, strictMode bool) {
	// 强制模式 + 禁用自动解锁时，倒计时归零后放开主窗口内的左键以点击「已完成休息」。
	if waitingConfirm && mouseHookMode.Load() == mouseModeBlockAll {
		mouseHookMode.Store(mouseModeAllowLockScreenOnly)
	}
	updateShieldText(title, remainingSec, waitingConfirm, strictMode)
	c.mu.Lock()
	shields := append([]uintptr(nil), c.shieldHwnds...)
	c.mu.Unlock()
	for _, sh := range shields {
		if sh != 0 {
			_, _, _ = procInvalidateRect.Call(sh, 0, 0)
		}
	}
}

func (c *winLockController) Exit() {
	// 第一时间关闭键鼠阻断标志并释放光标约束，确保就算退出过程耗时也零延迟恢复操作。
	kbHookBlockAll.Store(false)
	mouseHookMode.Store(mouseModeOff)
	lockMainHwnd.Store(0)
	_, _, _ = procClipCursor.Call(0)

	c.mu.Lock()
	if !c.active {
		c.mu.Unlock()
		return
	}
	c.active = false
	hookTID := c.hookThreadID
	hookDone := c.hookDone
	shieldTID := c.shieldThreadID
	shieldDone := c.shieldDone
	wdStop := c.watchdogStop
	wdDone := c.watchdogDone
	c.hookThreadID = 0
	c.hookDone = nil
	c.shieldThreadID = 0
	c.shieldDone = nil
	c.watchdogStop = nil
	c.watchdogDone = nil
	c.shieldHwnds = nil
	c.mu.Unlock()

	// 先停止并等待看门狗完全退出，避免与 OnLockEnd 的 WindowSetAlwaysOnTop(false)/WindowUnfullscreen 竞态。
	if wdStop != nil {
		close(wdStop)
		if wdDone != nil {
			select {
			case <-wdDone:
			case <-time.After(1 * time.Second):
			}
		}
	}

	if hookTID != 0 {
		_, _, _ = procPostThreadMessageW.Call(uintptr(hookTID), wmQuit, 0, 0)
	}
	if hookDone != nil {
		select {
		case <-hookDone:
		case <-time.After(2 * time.Second):
		}
	}

	if shieldTID != 0 {
		_, _, _ = procPostThreadMessageW.Call(uintptr(shieldTID), wmQuit, 0, 0)
	}
	if shieldDone != nil {
		select {
		case <-shieldDone:
		case <-time.After(2 * time.Second):
		}
	}

	// 兜底再次解除光标约束（防止看门狗退出前最后一拍重新调用过 ClipCursor）。
	_, _, _ = procClipCursor.Call(0)
}

func updateShieldText(title string, remainingSec int, waitingConfirm bool, strictMode bool) {
	if remainingSec < 0 {
		remainingSec = 0
	}
	cd := fmt.Sprintf("%02d:%02d", remainingSec/60, remainingSec%60)
	sub := "健康休息锁定中 · 键盘与外部操作已屏蔽 · 请安心休息"
	if strictMode {
		sub = "强制休息锁定中 · 键盘与鼠标输入已全局屏蔽 · 请安心休息"
	}
	if waitingConfirm {
		cd = "00:00"
		sub = "休息时间已到 · 请在主屏点击「已完成休息」"
	}
	shieldStateMu.Lock()
	shieldTitle = title
	shieldCountdown = cd
	shieldSubtitle = sub
	shieldStateMu.Unlock()
}

func ensureShieldWindowClass() *uint16 {
	shieldClassOnce.Do(func() {
		name, _ := windows.UTF16PtrFromString("BailiDeskHealthShieldWindow")
		hInst, _, _ := procGetModuleHandleW.Call(0)
		wc := wndClassExW{
			cbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
			lpfnWndProc:   shieldWndProc,
			hInstance:     hInst,
			lpszClassName: name,
		}
		_, _, _ = procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
		shieldClassNamePtr = name
	})
	return shieldClassNamePtr
}

func createSecondaryShields(rects []rect) []uintptr {
	if len(rects) == 0 {
		return nil
	}
	cls := ensureShieldWindowClass()
	hInst, _, _ := procGetModuleHandleW.Call(0)
	out := make([]uintptr, 0, len(rects))
	for _, mr := range rects {
		w := mr.Right - mr.Left
		h := mr.Bottom - mr.Top
		hwnd, _, _ := procCreateWindowExW.Call(
			wsExTopmost|wsExToolWindow|wsExNoActivate,
			uintptr(unsafe.Pointer(cls)),
			0,
			wsPopup|wsVisible,
			uintptr(mr.Left),
			uintptr(mr.Top),
			uintptr(w),
			uintptr(h),
			0, 0, hInst, 0,
		)
		if hwnd != 0 {
			_, _, _ = procShowWindow.Call(hwnd, swShowNoActivate)
			_, _, _ = procSetWindowPos.Call(hwnd, hwndTopmost, uintptr(mr.Left), uintptr(mr.Top), uintptr(w), uintptr(h), swpNoActivate|swpShowWindow)
			out = append(out, hwnd)
		}
	}
	return out
}

func runLockWatchdog(mainHwnd uintptr, clipRect rect, hasClip bool, shields []uintptr, stop <-chan struct{}, done chan<- struct{}) {
	defer close(done)
	ticker := time.NewTicker(150 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
			if mainHwnd != 0 {
				iconic, _, _ := procIsIconic.Call(mainHwnd)
				visible, _, _ := procIsWindowVisible.Call(mainHwnd)
				fg, _, _ := procGetForegroundWindow.Call()
				if iconic != 0 || visible == 0 || fg != mainHwnd {
					_, _, _ = procSetWindowPos.Call(mainHwnd, hwndTopmost, 0, 0, 0, 0, swpNoMove|swpNoSize|swpShowWindow)
					winui.BringMainWindowToFront()
				} else {
					_, _, _ = procSetWindowPos.Call(mainHwnd, hwndTopmost, 0, 0, 0, 0, swpNoMove|swpNoSize|swpNoActivate|swpShowWindow)
				}
				if hasClip {
					_, _, _ = procClipCursor.Call(uintptr(unsafe.Pointer(&clipRect)))
				}
			}
			for _, sh := range shields {
				if sh != 0 {
					_, _, _ = procSetWindowPos.Call(sh, hwndTopmost, 0, 0, 0, 0, swpNoMove|swpNoSize|swpNoActivate|swpShowWindow)
				}
			}
		}
	}
}

// testInstallKeyboardHookRoundTrip 仅用于自动化测试验证真实 WH_KEYBOARD_LL 可安装与干净卸载（测试期不拦截按键）。
func testInstallKeyboardHookRoundTrip() error {
	done := make(chan error, 1)
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()

		kbHookBlockAll.Store(false)
		hMod, _, _ := procGetModuleHandleW.Call(0)
		hook, _, err := procSetWindowsHookExW.Call(whKeyboardLL, kbHookProc, hMod, 0)
		if hook == 0 {
			hook, _, err = procSetWindowsHookExW.Call(whKeyboardLL, kbHookProc, 0, 0)
		}
		if hook == 0 {
			done <- fmt.Errorf("SetWindowsHookExW 失败: %v", err)
			return
		}
		ok, _, uErr := procUnhookWindowsHookEx.Call(hook)
		if ok == 0 {
			done <- fmt.Errorf("UnhookWindowsHookEx 失败: %v", uErr)
			return
		}
		done <- nil
	}()
	return <-done
}

// testInstallMouseHookRoundTrip 仅用于自动化测试验证真实 WH_MOUSE_LL 可安装与干净卸载（测试期不拦截鼠标）。
func testInstallMouseHookRoundTrip() error {
	done := make(chan error, 1)
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()

		mouseHookMode.Store(mouseModeOff)
		hMod, _, _ := procGetModuleHandleW.Call(0)
		hook, _, err := procSetWindowsHookExW.Call(whMouseLL, mouseHookProc, hMod, 0)
		if hook == 0 {
			hook, _, err = procSetWindowsHookExW.Call(whMouseLL, mouseHookProc, 0, 0)
		}
		if hook == 0 {
			done <- fmt.Errorf("SetWindowsHookExW(WH_MOUSE_LL) 失败: %v", err)
			return
		}
		ok, _, uErr := procUnhookWindowsHookEx.Call(hook)
		if ok == 0 {
			done <- fmt.Errorf("UnhookWindowsHookEx(WH_MOUSE_LL) 失败: %v", uErr)
			return
		}
		done <- nil
	}()
	return <-done
}
