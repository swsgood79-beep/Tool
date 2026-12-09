package main

import (
	"fmt"
	"strings"
	"sync"
	"syscall"
	"unicode/utf16"
	"unsafe"
)

var (
	user32                            = syscall.NewLazyDLL("user32.dll")
	gdi32                             = syscall.NewLazyDLL("gdi32.dll")
	shell32                           = syscall.NewLazyDLL("shell32.dll")
	kernel32                          = syscall.NewLazyDLL("kernel32.dll")
	desktopMu                         sync.RWMutex
	currentDesktop                    *winDesktop
	nativeProc                        = syscall.NewCallback(nativeWindowProc)
	mainClass, toastClass, badgeClass string
)

const (
	wmPaint             = 0x0f
	wmClose             = 0x10
	wmDestroy           = 2
	wmSize              = 5
	wmCommand           = 0x111
	wmTimer             = 0x113
	wmLButtonUp         = 0x202
	wmLButtonDouble     = 0x203
	wmRButtonUp         = 0x205
	wmTray              = 0x8001
	wmNativeStop        = 0x8002
	wmTeamConfirmResult = 0x8006
	idAdmin             = 104
	idExit              = 107
	idUnread            = 108
	idStatus            = 111
)

//go:uintptrescapes
func win(name string, args ...uintptr) uintptr {
	result, _, _ := user32.NewProc(name).Call(args...)
	return result
}

//go:uintptrescapes
func gdi(name string, args ...uintptr) uintptr {
	result, _, _ := gdi32.NewProc(name).Call(args...)
	return result
}

func wide(text string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(strings.ReplaceAll(text, "\x00", ""))
	return p
}
func signed(v int32) uintptr        { return uintptr(uint32(v)) }
func colorref(r, g, b byte) uintptr { return uintptr(r) | uintptr(g)<<8 | uintptr(b)<<16 }

var (
	cBack   = colorref(242, 246, 250)
	cAccent = colorref(37, 99, 235)
	cWhite  = colorref(255, 255, 255)
)

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func fill(dc uintptr, r winRect, color uintptr) {
	brush := gdi("CreateSolidBrush", color)
	win("FillRect", dc, uintptr(unsafe.Pointer(&r)), brush)
	gdi("DeleteObject", brush)
}
func roundedFill(dc uintptr, r winRect, color, border uintptr, radius int32) {
	brush := gdi("CreateSolidBrush", color)
	pen := gdi("CreatePen", 0, 1, border)
	oldBrush := gdi("SelectObject", dc, brush)
	oldPen := gdi("SelectObject", dc, pen)
	gdi("RoundRect", dc, signed(r.Left), signed(r.Top), signed(r.Right), signed(r.Bottom), signed(radius), signed(radius))
	gdi("SelectObject", dc, oldBrush)
	gdi("SelectObject", dc, oldPen)
	gdi("DeleteObject", brush)
	gdi("DeleteObject", pen)
}
func drawText(dc uintptr, text string, r winRect, color, font, flags uintptr) {
	gdi("SetBkMode", dc, 1)
	gdi("SetTextColor", dc, color)
	old := gdi("SelectObject", dc, font)
	win("DrawTextW", dc, uintptr(unsafe.Pointer(wide(text))), ^uintptr(0), uintptr(unsafe.Pointer(&r)), flags)
	gdi("SelectObject", dc, old)
}
func makeNativeIcon(instance uintptr) uintptr {
	return win("CopyIcon", win("LoadIconW", 0, 32516))
}
func registerNativeClass(name string, instance, icon uintptr) error {
	class := winClass{Size: uint32(unsafe.Sizeof(winClass{})), Proc: nativeProc, Instance: instance, Icon: icon, SmallIcon: icon,
		Cursor: win("LoadCursorW", 0, 32512), Class: wide(name)}
	if result, _, err := user32.NewProc("RegisterClassExW").Call(uintptr(unsafe.Pointer(&class))); result == 0 {
		return fmt.Errorf("Windows 창 등록 실패: %w", err)
	}
	return nil
}
func (d *winDesktop) px(v int) int32 { return int32(float64(v) * d.Scale) }
func (d *winDesktop) makeFont(size, weight int) uintptr {
	return gdi("CreateFontW", signed(-d.px(size)), 0, 0, 0, uintptr(weight), 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(wide("맑은 고딕"))))
}
func (d *winDesktop) control(id int, kind, text string, style uintptr) {
	h := win("CreateWindowExW", 0, uintptr(unsafe.Pointer(wide(kind))), uintptr(unsafe.Pointer(wide(text))), 0x50000000|style, 0, 0, 0, 0, d.Window, uintptr(id), d.Instance, 0)
	d.Controls[id] = h
	d.Labels[id] = text
	win("SendMessageW", h, 0x30, d.Font, 1)
}
func (d *winDesktop) set(id int, text string) {
	if h := d.Controls[id]; h != 0 && d.Labels[id] != text {
		d.Labels[id] = text
		win("SetWindowTextW", h, uintptr(unsafe.Pointer(wide(text))))
	}
}
func (d *winDesktop) addTray() {
	d.TrayAdded = d.notifyTray(0, 7, pcAlertTitle)
}
func (d *winDesktop) trayTip(text string) { d.notifyTray(1, 4, text) }
func (d *winDesktop) removeTray() {
	if d.TrayAdded {
		d.notifyTray(2, 0, "")
		d.TrayAdded = false
	}
}
func (d *winDesktop) notifyTray(operation uintptr, flags uint32, text string) bool {
	n := winNotifyIcon{Size: uint32(unsafe.Sizeof(winNotifyIcon{})), Window: d.Window, ID: 1, Flags: flags, Callback: wmTray, Icon: d.Icon}
	copy(n.Tip[:len(n.Tip)-1], utf16.Encode([]rune(text)))
	result, _, _ := shell32.NewProc("Shell_NotifyIconW").Call(operation, uintptr(unsafe.Pointer(&n)))
	return result != 0
}
func (d *winDesktop) workArea() winRect {
	var r winRect
	if win("SystemParametersInfoW", 0x30, 0, uintptr(unsafe.Pointer(&r)), 0) == 0 {
		r = winRect{0, 0, int32(win("GetSystemMetrics", 0)), int32(win("GetSystemMetrics", 1)) - 48}
	}
	return r
}

type teamConfirmRect struct{ left, top, right, bottom int }

func desktopTeamConfirmBounds(width, height int, pixels func(int) int) teamConfirmRect {
	return teamConfirmRect{width - pixels(166), height - pixels(59), width - pixels(20), height - pixels(17)}
}

func (r teamConfirmRect) contains(x, y int) bool {
	return x >= r.left && y >= r.top && x < r.right && y < r.bottom
}
