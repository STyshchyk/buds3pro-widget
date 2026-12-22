//go:build windows

package main

import (
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

const (
	winWidth  = 520
	winHeight = 142

	wmDestroy     = 0x0002
	wmPaint       = 0x000F
	wmEraseBkgnd  = 0x0014
	wmActivate    = 0x0006
	wmKeyDown     = 0x0100
	wmCommand     = 0x0111
	wmTimer       = 0x0113
	wmMouseMove   = 0x0200
	wmLButtonUp   = 0x0202
	wmRButtonUp   = 0x0205
	wmMouseLeave  = 0x02A3
	wmHotKey      = 0x0312
	wmApp         = 0x8000
	wmTrayIcon    = wmApp + 1
	wmStateUpdate = wmApp + 2

	wsPopup      = 0x80000000
	wsExTopmost  = 0x00000008
	wsExToolWin  = 0x00000080
	swHide       = 0
	swShow       = 5
	swpNoSize    = 0x0001
	swpNoMove    = 0x0002
	hwndTopmost  = ^uintptr(0) // -1
	waInactive   = 0
	vkEscape     = 0x1B
	modAlt       = 0x0001
	modControl   = 0x0002
	modNoRepeat  = 0x4000
	hotkeyID     = 1
	hideTimerID  = 100

	nimAdd    = 0x00000000
	nimModify = 0x00000001
	nimDelete = 0x00000002
	nifMsg    = 0x00000001
	nifIcon   = 0x00000002
	nifTip    = 0x00000004

	mfString     = 0x00000000
	mfSeparator  = 0x00000800
	tpmRightBtn  = 0x0002
	tpmBottomAln = 0x0020

	menuOpen      = 1001
	menuReconnect = 1002
	menuExit      = 1003

	dwmwaCornerPref = 33
	dwmwcpRound     = 2

	idiApplication = 32512
	idcArrow       = 32512
	idcHand        = 32649
	smCxScreen     = 0
	smCyScreen     = 1

	tmeLeave = 0x00000002

	dtCenter     = 0x00000001
	dtVCenter    = 0x00000004
	dtSingleLine = 0x00000020
	dtLeft       = 0x00000000
	dtRight      = 0x00000002
	transparent  = 1

	psSolid          = 0
	fwNormal         = 400
	fwSemiBold       = 600
	cleartypeQuality = 5
)

var (
	modUser32   = syscall.NewLazyDLL("user32.dll")
	modGdi32    = syscall.NewLazyDLL("gdi32.dll")
	modKernel32 = syscall.NewLazyDLL("kernel32.dll")
	modShell32  = syscall.NewLazyDLL("shell32.dll")
	modDwmapi   = syscall.NewLazyDLL("dwmapi.dll")

	procRegisterClassExW      = modUser32.NewProc("RegisterClassExW")
	procCreateWindowExW       = modUser32.NewProc("CreateWindowExW")
	procDefWindowProcW        = modUser32.NewProc("DefWindowProcW")
	procGetMessageW           = modUser32.NewProc("GetMessageW")
	procTranslateMessage      = modUser32.NewProc("TranslateMessage")
	procDispatchMessageW      = modUser32.NewProc("DispatchMessageW")
	procPostQuitMessage       = modUser32.NewProc("PostQuitMessage")
	procPostMessageW          = modUser32.NewProc("PostMessageW")
	procShowWindow            = modUser32.NewProc("ShowWindow")
	procIsWindowVisible       = modUser32.NewProc("IsWindowVisible")
	procSetForegroundWindow   = modUser32.NewProc("SetForegroundWindow")
	procSetWindowPos          = modUser32.NewProc("SetWindowPos")
	procInvalidateRect        = modUser32.NewProc("InvalidateRect")
	procBeginPaint            = modUser32.NewProc("BeginPaint")
	procEndPaint              = modUser32.NewProc("EndPaint")
	procFillRect              = modUser32.NewProc("FillRect")
	procDrawTextW             = modUser32.NewProc("DrawTextW")
	procLoadIconW             = modUser32.NewProc("LoadIconW")
	procLoadCursorW           = modUser32.NewProc("LoadCursorW")
	procSetCursor             = modUser32.NewProc("SetCursor")
	procGetSystemMetrics      = modUser32.NewProc("GetSystemMetrics")
	procRegisterHotKey        = modUser32.NewProc("RegisterHotKey")
	procUnregisterHotKey      = modUser32.NewProc("UnregisterHotKey")
	procSetTimer              = modUser32.NewProc("SetTimer")
	procKillTimer             = modUser32.NewProc("KillTimer")
	procTrackMouseEvent       = modUser32.NewProc("TrackMouseEvent")
	procCreatePopupMenu       = modUser32.NewProc("CreatePopupMenu")
	procAppendMenuW           = modUser32.NewProc("AppendMenuW")
	procTrackPopupMenu        = modUser32.NewProc("TrackPopupMenu")
	procDestroyMenu           = modUser32.NewProc("DestroyMenu")
	procGetCursorPos          = modUser32.NewProc("GetCursorPos")
	procDestroyWindow         = modUser32.NewProc("DestroyWindow")
	procSetProcessDPIAware    = modUser32.NewProc("SetProcessDPIAware")
	procCreateIconIndirect    = modUser32.NewProc("CreateIconIndirect")
	procDestroyIcon           = modUser32.NewProc("DestroyIcon")
	procGetDC                 = modUser32.NewProc("GetDC")
	procReleaseDC             = modUser32.NewProc("ReleaseDC")
	procGetModuleHandleW      = modKernel32.NewProc("GetModuleHandleW")
	procShellNotifyIconW      = modShell32.NewProc("Shell_NotifyIconW")
	procDwmSetWindowAttribute = modDwmapi.NewProc("DwmSetWindowAttribute")

	procCreateCompatibleDC     = modGdi32.NewProc("CreateCompatibleDC")
	procCreateCompatibleBitmap = modGdi32.NewProc("CreateCompatibleBitmap")
	procCreateBitmap           = modGdi32.NewProc("CreateBitmap")
	procSelectObject           = modGdi32.NewProc("SelectObject")
	procDeleteObject           = modGdi32.NewProc("DeleteObject")
	procDeleteDC               = modGdi32.NewProc("DeleteDC")
	procBitBlt                 = modGdi32.NewProc("BitBlt")
	procCreateSolidBrush       = modGdi32.NewProc("CreateSolidBrush")
	procCreatePen              = modGdi32.NewProc("CreatePen")
	procRoundRect              = modGdi32.NewProc("RoundRect")
	procEllipse                = modGdi32.NewProc("Ellipse")
	procMoveToEx               = modGdi32.NewProc("MoveToEx")
	procLineTo                 = modGdi32.NewProc("LineTo")
	procCreateFontW            = modGdi32.NewProc("CreateFontW")
	procSetBkMode              = modGdi32.NewProc("SetBkMode")
	procSetTextColor           = modGdi32.NewProc("SetTextColor")
)

type wndClassExW struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   uintptr
	Icon       uintptr
	Cursor     uintptr
	Background uintptr
	MenuName   *uint16
	ClassName  *uint16
	IconSm     uintptr
}

type point struct {
	X, Y int32
}

type rect struct {
	Left, Top, Right, Bottom int32
}

type msg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
}

type paintStruct struct {
	Hdc        uintptr
	Erase      int32
	Paint      rect
	Restore    int32
	IncUpdate  int32
	Reserved   [32]byte
}

type trackMouseEventStruct struct {
	Size      uint32
	Flags     uint32
	HwndTrack uintptr
	HoverTime uint32
}

type notifyIconDataW struct {
	Size             uint32
	Hwnd             uintptr
	ID               uint32
	Flags            uint32
	CallbackMessage  uint32
	Icon             uintptr
	Tip              [128]uint16
	State            uint32
	StateMask        uint32
	Info             [256]uint16
	TimeoutOrVersion uint32
	InfoTitle        [64]uint16
	InfoFlags        uint32
	GuidItem         [16]byte
	BalloonIcon      uintptr
}

type tileDef struct {
	Mode  NoiseControlMode
	Label string
	Key   string
	Rect  rect
}

var tiles = []tileDef{
	{Mode: ModeANC, Label: "ANC", Key: "1"},
	{Mode: ModeAdaptive, Label: "Адаптивний", Key: "2"},
	{Mode: ModeOff, Label: "Звичайний", Key: "3"},
	{Mode: ModeAmbient, Label: "Прозорість", Key: "4"},
}

type iconInfo struct {
	FIcon    int32
	XHotspot uint32
	YHotspot uint32
	HbmMask  uintptr
	HbmColor uintptr
}

var (
	appHwnd              uintptr
	appClient            *BudsClient
	hoverIdx             = -1
	hoverConnect         = false
	trackingLeaf         = false
	nid                  notifyIconDataW
	fontTitle            uintptr
	fontStatus           uintptr
	trayIconConnected    uintptr
	trayIconDisconnected uintptr
	connectBtnRect       = rect{Left: winWidth - 118, Top: 5, Right: winWidth - 14, Bottom: 27}
)

func createTrayIcon(connected bool) uintptr {
	const sz = 16
	screenDC, _, _ := procGetDC.Call(0)
	defer procReleaseDC.Call(0, screenDC)

	memDC, _, _ := procCreateCompatibleDC.Call(screenDC)
	defer procDeleteDC.Call(memDC)

	colorBmp, _, _ := procCreateCompatibleBitmap.Call(screenDC, sz, sz)
	oldBmp, _, _ := procSelectObject.Call(memDC, colorBmp)

	// Fill background
	bgColor := rgb(100, 116, 139) // slate gray when disconnected
	if connected {
		bgColor = rgb(16, 185, 129) // emerald green when connected
	}
	bgBrush, _, _ := procCreateSolidBrush.Call(bgColor)
	bgPen, _, _ := procCreatePen.Call(psSolid, 1, bgColor)
	ob, _, _ := procSelectObject.Call(memDC, bgBrush)
	op, _, _ := procSelectObject.Call(memDC, bgPen)
	procEllipse.Call(memDC, 1, 1, sz-1, sz-1)
	procSelectObject.Call(memDC, ob)
	procSelectObject.Call(memDC, op)
	procDeleteObject.Call(bgBrush)
	procDeleteObject.Call(bgPen)

	// Draw minimal white earbuds/sound bars mark in center
	whitePen, _, _ := procCreatePen.Call(psSolid, 2, rgb(255, 255, 255))
	op2, _, _ := procSelectObject.Call(memDC, whitePen)
	drawLine(memDC, 5, 6, 5, 10)
	drawLine(memDC, 8, 4, 8, 12)
	drawLine(memDC, 11, 6, 11, 10)
	procSelectObject.Call(memDC, op2)
	procDeleteObject.Call(whitePen)

	procSelectObject.Call(memDC, oldBmp)

	// Monochrome mask bitmap (all zeros = opaque circle)
	maskBmp, _, _ := procCreateBitmap.Call(sz, sz, 1, 1, 0)
	ii := iconInfo{
		FIcon:    1,
		HbmMask:  maskBmp,
		HbmColor: colorBmp,
	}
	hIcon, _, _ := procCreateIconIndirect.Call(uintptr(unsafe.Pointer(&ii)))
	procDeleteObject.Call(colorBmp)
	procDeleteObject.Call(maskBmp)
	return hIcon
}

func modeLabel(m NoiseControlMode) string {
	switch m {
	case ModeANC:
		return "ANC"
	case ModeAdaptive:
		return "Адаптивний"
	case ModeOff:
		return "Звичайний"
	case ModeAmbient:
		return "Прозорість"
	default:
		return "Невідомо"
	}
}

func updateTrayIcon() {
	if appHwnd == 0 {
		return
	}
	connected, _, devName, _, mode := appClient.State()
	if connected && trayIconConnected != 0 {
		nid.Icon = trayIconConnected
	} else if !connected && trayIconDisconnected != 0 {
		nid.Icon = trayIconDisconnected
	}

	tipText := "Galaxy Buds3 Pro — Відключено (Ctrl+Alt+B)"
	if connected {
		name := devName
		if name == "" {
			name = "Galaxy Buds3 Pro"
		}
		tipText = name + " — " + modeLabel(mode) + " (Ctrl+Alt+B)"
	}
	for i := range nid.Tip {
		nid.Tip[i] = 0
	}
	tip, _ := syscall.UTF16FromString(tipText)
	copy(nid.Tip[:], tip)
	procShellNotifyIconW.Call(nimModify, uintptr(unsafe.Pointer(&nid)))
}

func rgb(r, g, b byte) uintptr {
	return uintptr(uint32(r) | uint32(g)<<8 | uint32(b)<<16)
}

func computeTileRects() {
	padX := int32(14)
	gap := int32(10)
	top := int32(34)
	bottom := int32(winHeight - 14)
	tileW := (int32(winWidth) - 2*padX - gap*int32(len(tiles)-1)) / int32(len(tiles))
	for i := range tiles {
		x := padX + int32(i)*(tileW+gap)
		tiles[i].Rect = rect{Left: x, Top: top, Right: x + tileW, Bottom: bottom}
	}
}

func hitTestTile(x, y int32) int {
	for i, t := range tiles {
		if x >= t.Rect.Left && x <= t.Rect.Right && y >= t.Rect.Top && y <= t.Rect.Bottom {
			return i
		}
	}
	return -1
}

func hitTestConnect(x, y int32) bool {
	return x >= connectBtnRect.Left && x <= connectBtnRect.Right && y >= connectBtnRect.Top && y <= connectBtnRect.Bottom
}

func toggleWidget() {
	vis, _, _ := procIsWindowVisible.Call(appHwnd)
	if vis != 0 {
		procShowWindow.Call(appHwnd, swHide)
		return
	}
	// Trigger background connect if not connected
	connected, _, _, _, _ := appClient.State()
	if !connected {
		go func() { _ = appClient.Connect() }()
	}
	procShowWindow.Call(appHwnd, swShow)
	procSetWindowPos.Call(appHwnd, hwndTopmost, 0, 0, 0, 0, swpNoMove|swpNoSize)
	procSetForegroundWindow.Call(appHwnd)
	procInvalidateRect.Call(appHwnd, 0, 0)
}

func selectMode(mode NoiseControlMode) {
	go func() {
		_ = appClient.SetNoiseControl(mode)
	}()
	// Auto-hide after brief visual feedback
	procSetTimer.Call(appHwnd, hideTimerID, 220, 0)
}

func showTrayMenu() {
	menu, _, _ := procCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	defer procDestroyMenu.Call(menu)

	tOpen, _ := syscall.UTF16PtrFromString("Відкрити віджет (Ctrl+Alt+B)")
	tReconn, _ := syscall.UTF16PtrFromString("Перепідключити Buds3 Pro")
	tExit, _ := syscall.UTF16PtrFromString("Вихід")

	procAppendMenuW.Call(menu, mfString, menuOpen, uintptr(unsafe.Pointer(tOpen)))
	procAppendMenuW.Call(menu, mfString, menuReconnect, uintptr(unsafe.Pointer(tReconn)))
	procAppendMenuW.Call(menu, mfSeparator, 0, 0)
	procAppendMenuW.Call(menu, mfString, menuExit, uintptr(unsafe.Pointer(tExit)))

	var pt point
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	procSetForegroundWindow.Call(appHwnd)
	procTrackPopupMenu.Call(menu, tpmRightBtn|tpmBottomAln, uintptr(pt.X), uintptr(pt.Y), 0, appHwnd, 0)
}

func drawLine(hdc uintptr, x1, y1, x2, y2 int32) {
	procMoveToEx.Call(hdc, uintptr(x1), uintptr(y1), 0)
	procLineTo.Call(hdc, uintptr(x2), uintptr(y2))
}

func drawModeIcon(hdc uintptr, mode NoiseControlMode, cx, cy int32, color uintptr) {
	pen, _, _ := procCreatePen.Call(psSolid, 2, color)
	oldPen, _, _ := procSelectObject.Call(hdc, pen)
	defer func() {
		procSelectObject.Call(hdc, oldPen)
		procDeleteObject.Call(pen)
	}()

	switch mode {
	case ModeANC:
		// Sound bars + diagonal slash
		bars := []struct{ dx, h int32 }{{-10, 4}, {-5, 8}, {0, 12}, {5, 8}, {10, 4}}
		for _, b := range bars {
			drawLine(hdc, cx+b.dx, cy-b.h, cx+b.dx, cy+b.h)
		}
		drawLine(hdc, cx-12, cy-11, cx+12, cy+11)

	case ModeAdaptive:
		// Adaptive waves with top dot
		bars := []struct{ dx, h int32 }{{-9, 6}, {-3, 10}, {3, 6}, {9, 10}}
		for _, b := range bars {
			drawLine(hdc, cx+b.dx, cy-b.h+2, cx+b.dx, cy+b.h+2)
		}
		brush, _, _ := procCreateSolidBrush.Call(color)
		oldBrush, _, _ := procSelectObject.Call(hdc, brush)
		procEllipse.Call(hdc, uintptr(cx-2), uintptr(cy-14), uintptr(cx+3), uintptr(cy-9))
		procSelectObject.Call(hdc, oldBrush)
		procDeleteObject.Call(brush)

	case ModeOff:
		// Circle with horizontal minus (like screenshot)
		nullBrush, _, _ := procCreateSolidBrush.Call(rgb(0, 0, 0))
		_ = nullBrush
		// Draw circle using hollow fill? Use background-matched ellipse or just arcs:
		// Simpler: draw circle outline with transparent brush via GetStockObject(NULL_BRUSH=5)
		modGdi := modGdi32.NewProc("GetStockObject")
		hollow, _, _ := modGdi.Call(5)
		oldBrush, _, _ := procSelectObject.Call(hdc, hollow)
		procEllipse.Call(hdc, uintptr(cx-11), uintptr(cy-11), uintptr(cx+11), uintptr(cy+11))
		procSelectObject.Call(hdc, oldBrush)
		drawLine(hdc, cx-5, cy, cx+5, cy)

	case ModeAmbient:
		// Sound wave bars (like screenshot)
		bars := []struct{ dx, h int32 }{{-10, 4}, {-5, 8}, {0, 12}, {5, 8}, {10, 4}}
		for _, b := range bars {
			drawLine(hdc, cx+b.dx, cy-b.h, cx+b.dx, cy+b.h)
		}
	}
}

func paintWindow(hwnd uintptr) {
	var ps paintStruct
	hdc, _, _ := procBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
	defer procEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))

	// Double buffer to avoid flicker
	memDC, _, _ := procCreateCompatibleDC.Call(hdc)
	bmp, _, _ := procCreateCompatibleBitmap.Call(hdc, winWidth, winHeight)
	oldBmp, _, _ := procSelectObject.Call(memDC, bmp)
	defer func() {
		procSelectObject.Call(memDC, oldBmp)
		procDeleteObject.Call(bmp)
		procDeleteDC.Call(memDC)
	}()

	// Card background
	bgBrush, _, _ := procCreateSolidBrush.Call(rgb(248, 249, 251))
	fullRect := rect{0, 0, winWidth, winHeight}
	procFillRect.Call(memDC, uintptr(unsafe.Pointer(&fullRect)), bgBrush)
	procDeleteObject.Call(bgBrush)

	connected, connecting, _, statusText, currentMode := appClient.State()

	// Top status dot
	dotColor := rgb(234, 179, 8) // amber
	if connected {
		dotColor = rgb(16, 185, 129) // green
	}
	dotBrush, _, _ := procCreateSolidBrush.Call(dotColor)
	dotPen, _, _ := procCreatePen.Call(psSolid, 1, dotColor)
	oldB, _, _ := procSelectObject.Call(memDC, dotBrush)
	oldP, _, _ := procSelectObject.Call(memDC, dotPen)
	procEllipse.Call(memDC, 16, 12, 24, 20)
	procSelectObject.Call(memDC, oldB)
	procSelectObject.Call(memDC, oldP)
	procDeleteObject.Call(dotBrush)
	procDeleteObject.Call(dotPen)

	// Status text (left) & either Hotkey hint (when connected) or Connect button (when disconnected)
	procSetBkMode.Call(memDC, transparent)
	oldFont, _, _ := procSelectObject.Call(memDC, fontStatus)
	procSetTextColor.Call(memDC, rgb(75, 85, 99))

	statusRect := rect{Left: 30, Top: 7, Right: winWidth - 126, Bottom: 26}
	stUTF16, _ := syscall.UTF16FromString(statusText)
	procDrawTextW.Call(memDC, uintptr(unsafe.Pointer(&stUTF16[0])), uintptr(len(stUTF16)-1), uintptr(unsafe.Pointer(&statusRect)), dtLeft|dtVCenter|dtSingleLine)

	if connected {
		procSetTextColor.Call(memDC, rgb(148, 163, 184))
		hintRect := rect{Left: winWidth - 120, Top: 7, Right: winWidth - 16, Bottom: 26}
		hintUTF16, _ := syscall.UTF16FromString("Ctrl+Alt+B")
		procDrawTextW.Call(memDC, uintptr(unsafe.Pointer(&hintUTF16[0])), uintptr(len(hintUTF16)-1), uintptr(unsafe.Pointer(&hintRect)), dtRight|dtVCenter|dtSingleLine)
	} else {
		btnFill := rgb(16, 185, 129)
		btnBorder := rgb(5, 150, 105)
		btnLabel := "Підключити"
		if connecting {
			btnFill = rgb(203, 213, 225)
			btnBorder = rgb(148, 163, 184)
			btnLabel = "Підключення..."
		} else if hoverConnect {
			btnFill = rgb(5, 150, 105)
		}
		bBrush, _, _ := procCreateSolidBrush.Call(btnFill)
		bPen, _, _ := procCreatePen.Call(psSolid, 1, btnBorder)
		ob, _, _ := procSelectObject.Call(memDC, bBrush)
		op, _, _ := procSelectObject.Call(memDC, bPen)
		procRoundRect.Call(memDC, uintptr(connectBtnRect.Left), uintptr(connectBtnRect.Top), uintptr(connectBtnRect.Right), uintptr(connectBtnRect.Bottom), 12, 12)
		procSelectObject.Call(memDC, ob)
		procSelectObject.Call(memDC, op)
		procDeleteObject.Call(bBrush)
		procDeleteObject.Call(bPen)

		if connecting {
			procSetTextColor.Call(memDC, rgb(51, 65, 85))
		} else {
			procSetTextColor.Call(memDC, rgb(255, 255, 255))
		}
		lblUTF16, _ := syscall.UTF16FromString(btnLabel)
		procDrawTextW.Call(memDC, uintptr(unsafe.Pointer(&lblUTF16[0])), uintptr(len(lblUTF16)-1), uintptr(unsafe.Pointer(&connectBtnRect)), dtCenter|dtVCenter|dtSingleLine)
	}

	// Draw 4 mode tiles
	procSelectObject.Call(memDC, fontTitle)
	for i, t := range tiles {
		isActive := currentMode == t.Mode
		isHover := i == hoverIdx

		fillColor := rgb(236, 239, 244)
		borderColor := rgb(226, 232, 240)
		textColor := rgb(31, 41, 55)

		if isActive {
			fillColor = rgb(159, 227, 206) // mint green highlight like screenshot
			borderColor = rgb(110, 205, 178)
			textColor = rgb(15, 23, 42)
		} else if isHover {
			fillColor = rgb(224, 231, 240)
			borderColor = rgb(203, 213, 225)
		}

		tileBrush, _, _ := procCreateSolidBrush.Call(fillColor)
		tilePen, _, _ := procCreatePen.Call(psSolid, 1, borderColor)
		ob, _, _ := procSelectObject.Call(memDC, tileBrush)
		op, _, _ := procSelectObject.Call(memDC, tilePen)
		procRoundRect.Call(memDC, uintptr(t.Rect.Left), uintptr(t.Rect.Top), uintptr(t.Rect.Right), uintptr(t.Rect.Bottom), 20, 20)
		procSelectObject.Call(memDC, ob)
		procSelectObject.Call(memDC, op)
		procDeleteObject.Call(tileBrush)
		procDeleteObject.Call(tilePen)

		cx := (t.Rect.Left + t.Rect.Right) / 2
		cy := t.Rect.Top + 34
		drawModeIcon(memDC, t.Mode, cx, cy, textColor)

		procSetTextColor.Call(memDC, textColor)
		lblRect := rect{Left: t.Rect.Left + 4, Top: t.Rect.Top + 56, Right: t.Rect.Right - 4, Bottom: t.Rect.Bottom - 8}
		lblUTF16, _ := syscall.UTF16FromString(t.Label)
		procDrawTextW.Call(memDC, uintptr(unsafe.Pointer(&lblUTF16[0])), uintptr(len(lblUTF16)-1), uintptr(unsafe.Pointer(&lblRect)), dtCenter|dtVCenter|dtSingleLine)
	}

	procSelectObject.Call(memDC, oldFont)
	procBitBlt.Call(hdc, 0, 0, winWidth, winHeight, memDC, 0, 0, 0x00CC0020) // SRCCOPY
}

func wndProc(hwnd uintptr, umsg uint32, wParam, lParam uintptr) uintptr {
	switch umsg {
	case wmEraseBkgnd:
		return 1

	case wmPaint:
		paintWindow(hwnd)
		return 0

	case wmStateUpdate:
		updateTrayIcon()
		procInvalidateRect.Call(hwnd, 0, 0)
		return 0

	case wmHotKey:
		if wParam == hotkeyID {
			toggleWidget()
		}
		return 0

	case wmTimer:
		if wParam == hideTimerID {
			procKillTimer.Call(hwnd, hideTimerID)
			procShowWindow.Call(hwnd, swHide)
		}
		return 0

	case wmActivate:
		if (wParam & 0xFFFF) == waInactive {
			procShowWindow.Call(hwnd, swHide)
		}
		return 0

	case wmKeyDown:
		switch wParam {
		case vkEscape:
			procShowWindow.Call(hwnd, swHide)
		case '1':
			selectMode(ModeANC)
		case '2':
			selectMode(ModeAdaptive)
		case '3':
			selectMode(ModeOff)
		case '4':
			selectMode(ModeAmbient)
		}
		return 0

	case wmMouseMove:
		if !trackingLeaf {
			tme := trackMouseEventStruct{
				Size:      uint32(unsafe.Sizeof(trackMouseEventStruct{})),
				Flags:     tmeLeave,
				HwndTrack: hwnd,
			}
			procTrackMouseEvent.Call(uintptr(unsafe.Pointer(&tme)))
			trackingLeaf = true
		}
		x := int32(int16(lParam & 0xFFFF))
		y := int32(int16((lParam >> 16) & 0xFFFF))
		idx := hitTestTile(x, y)
		connected, _, _, _, _ := appClient.State()
		overConn := !connected && hitTestConnect(x, y)
		if idx != hoverIdx || overConn != hoverConnect {
			hoverIdx = idx
			hoverConnect = overConn
			procInvalidateRect.Call(hwnd, 0, 0)
		}
		if idx >= 0 || overConn {
			cur, _, _ := procLoadCursorW.Call(0, idcHand)
			procSetCursor.Call(cur)
		} else {
			cur, _, _ := procLoadCursorW.Call(0, idcArrow)
			procSetCursor.Call(cur)
		}
		return 0

	case wmMouseLeave:
		trackingLeaf = false
		if hoverIdx != -1 || hoverConnect {
			hoverIdx = -1
			hoverConnect = false
			procInvalidateRect.Call(hwnd, 0, 0)
		}
		return 0

	case wmLButtonUp:
		x := int32(int16(lParam & 0xFFFF))
		y := int32(int16((lParam >> 16) & 0xFFFF))
		connected, _, _, _, _ := appClient.State()
		if !connected && hitTestConnect(x, y) {
			go func() { _ = appClient.Connect() }()
			return 0
		}
		idx := hitTestTile(x, y)
		if idx >= 0 {
			selectMode(tiles[idx].Mode)
		}
		return 0

	case wmTrayIcon:
		switch lParam {
		case wmLButtonUp:
			toggleWidget()
		case wmRButtonUp:
			showTrayMenu()
		}
		return 0

	case wmCommand:
		switch wParam & 0xFFFF {
		case menuOpen:
			toggleWidget()
		case menuReconnect:
			go func() {
				appClient.Disconnect()
				time.Sleep(200 * time.Millisecond)
				_ = appClient.Connect()
			}()
		case menuExit:
			procDestroyWindow.Call(hwnd)
		}
		return 0

	case wmDestroy:
		procUnregisterHotKey.Call(hwnd, hotkeyID)
		procShellNotifyIconW.Call(nimDelete, uintptr(unsafe.Pointer(&nid)))
		if trayIconConnected != 0 {
			procDestroyIcon.Call(trayIconConnected)
		}
		if trayIconDisconnected != 0 {
			procDestroyIcon.Call(trayIconDisconnected)
		}
		appClient.Disconnect()
		procPostQuitMessage.Call(0)
		return 0
	}

	ret, _, _ := procDefWindowProcW.Call(hwnd, uintptr(umsg), wParam, lParam)
	return ret
}

func createFont(height int32, weight int32, face string) uintptr {
	faceUTF16, _ := syscall.UTF16PtrFromString(face)
	f, _, _ := procCreateFontW.Call(
		uintptr(height), 0, 0, 0,
		uintptr(weight), 0, 0, 0,
		1, 0, 0, cleartypeQuality, 0,
		uintptr(unsafe.Pointer(faceUTF16)),
	)
	return f
}

func main() {
	runtime.LockOSThread()
	procSetProcessDPIAware.Call()

	if err := initWinsock(); err != nil {
		return
	}

	computeTileRects()

	appClient = NewBudsClient(func() {
		if appHwnd != 0 {
			procPostMessageW.Call(appHwnd, wmStateUpdate, 0, 0)
		}
	})

	hInst, _, _ := procGetModuleHandleW.Call(0)
	hIcon, _, _ := procLoadIconW.Call(0, idiApplication)
	hCursor, _, _ := procLoadCursorW.Call(0, idcArrow)

	className, _ := syscall.UTF16PtrFromString("Buds3ProWidgetClass")
	wc := wndClassExW{
		Size:      uint32(unsafe.Sizeof(wndClassExW{})),
		WndProc:   syscall.NewCallback(wndProc),
		Instance:  hInst,
		Icon:      hIcon,
		Cursor:    hCursor,
		ClassName: className,
		IconSm:    hIcon,
	}
	procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	screenW, _, _ := procGetSystemMetrics.Call(smCxScreen)
	screenH, _, _ := procGetSystemMetrics.Call(smCyScreen)
	posX := (int32(screenW) - winWidth) / 2
	posY := int32(screenH) - winHeight - 90

	title, _ := syscall.UTF16PtrFromString("Galaxy Buds3 Pro")
	appHwnd, _, _ = procCreateWindowExW.Call(
		wsExTopmost|wsExToolWin,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(title)),
		wsPopup,
		uintptr(posX), uintptr(posY), winWidth, winHeight,
		0, 0, hInst, 0,
	)
	if appHwnd == 0 {
		return
	}

	// Enable native Windows 11 rounded corners
	pref := uint32(dwmwcpRound)
	procDwmSetWindowAttribute.Call(appHwnd, dwmwaCornerPref, uintptr(unsafe.Pointer(&pref)), 4)

	fontTitle = createFont(-14, fwSemiBold, "Segoe UI")
	fontStatus = createFont(-12, fwNormal, "Segoe UI")

	// Register global hotkey: Ctrl + Alt + B
	procRegisterHotKey.Call(appHwnd, hotkeyID, modControl|modAlt|modNoRepeat, 'B')

	trayIconConnected = createTrayIcon(true)
	trayIconDisconnected = createTrayIcon(false)
	initialIcon := trayIconDisconnected
	if initialIcon == 0 {
		initialIcon = hIcon
	}

	// Add system tray icon
	nid = notifyIconDataW{
		Size:            uint32(unsafe.Sizeof(notifyIconDataW{})),
		Hwnd:            appHwnd,
		ID:              1,
		Flags:           nifMsg | nifIcon | nifTip,
		CallbackMessage: wmTrayIcon,
		Icon:            initialIcon,
	}
	tip, _ := syscall.UTF16FromString("Galaxy Buds3 Pro — ANC Віджет (Ctrl+Alt+B)")
	copy(nid.Tip[:], tip)
	procShellNotifyIconW.Call(nimAdd, uintptr(unsafe.Pointer(&nid)))

	// Show widget briefly on first launch and start connecting
	procShowWindow.Call(appHwnd, swShow)
	procSetForegroundWindow.Call(appHwnd)
	appClient.StartAutoConnect()

	var m msg
	for {
		ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(ret) <= 0 {
			break
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
}
