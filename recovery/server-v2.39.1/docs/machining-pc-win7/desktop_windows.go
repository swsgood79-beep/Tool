package main

import (
	"context"
	"fmt"
	"time"
	"unsafe"
)

// The shared connection window and popup renderer use this smaller desktop
// host. It handles machining alerts only and does not start the Alpha server.
type desktopEvent struct{ Notice TeamNotice }

func teamNoticeDesktop(n TeamNotice) desktopEvent { return desktopEvent{Notice: n} }

type desktopView struct {
	Connected bool
	Unread    int
	Events    []desktopEvent
}

type nativePopup struct {
	Notice       TeamNotice
	Saving       bool
	ConfirmError string
	Remaining    time.Duration
	LastTick     time.Time
}

type confirmResult struct {
	All    bool
	IDs    []int64
	ID     int64
	Target string
	Err    error
}

type winDesktop struct {
	confirmingAll, confirmAllFailed                  bool
	PCAlerts                                         *machiningPCWindow
	Stop                                             func()
	TaskbarMessage                                   uintptr
	Window, Badge, Instance, Icon, Font, Bold, Large uintptr
	Controls                                         map[int]uintptr
	Labels                                           map[int]string
	Popups                                           map[uintptr]*nativePopup
	Seen, ConfirmedTeamNotices                       map[int64]bool
	Last                                             desktopView
	Scale                                            float64
	TrayAdded                                        bool
	confirmResults                                   chan confirmResult
}

func (d *winDesktop) shutdown() {
	win("KillTimer", d.Window, 1)
	d.closePopups()
	if d.Badge != 0 {
		win("DestroyWindow", d.Badge)
	}
	win("DestroyWindow", d.Window)
	d.Stop()
}
func (d *winDesktop) open(_ string) { d.pcAlertOpen() }

func (d *winDesktop) applyDesktopSnapshot(v desktopView) {
	events := make([]desktopEvent, 0, len(v.Events))
	active := make(map[int64]bool, len(v.Events))
	for _, event := range v.Events {
		id := event.Notice.ID
		if !d.ConfirmedTeamNotices[id] {
			events = append(events, event)
			active[id] = true
		}
	}
	for id := range d.Seen {
		if !active[id] {
			delete(d.Seen, id)
		}
	}
	for h, p := range d.Popups {
		if !active[p.Notice.ID] {
			d.dismiss(h)
		}
	}
	v.Events, v.Unread = events, len(events)
	d.Last = v
	d.trayTip(fmt.Sprintf("%s · 안 읽음 %d", pcAlertTitle, v.Unread))
	d.updateBadge()
	d.showNextPopup(false)
}

func (d *winDesktop) updateBadge() {
	if d.Last.Unread == 0 {
		if d.Badge != 0 {
			win("DestroyWindow", d.Badge)
			d.Badge = 0
		}
		return
	}
	if d.Badge == 0 {
		d.Badge = win("CreateWindowExW", 0x08000088, uintptr(unsafe.Pointer(wide(badgeClass))), 0, 0x80000000, 0, 0, 0, 0, 0, 0, d.Instance, 0)
	}
	win("SetWindowTextW", d.Badge, uintptr(unsafe.Pointer(wide(fmt.Sprintf("안 읽음 %d", d.Last.Unread)))))
	area := d.workArea()
	width := d.unreadBadgeWidth(true)
	win("SetWindowPos", d.Badge, ^uintptr(0), signed(area.Right-width-d.px(18)), signed(area.Bottom-d.px(65)), uintptr(width), uintptr(d.px(48)), 0x50)
	win("InvalidateRect", d.Badge, 0, 1)
}

func (d *winDesktop) showNextPopup(replay bool) {
	if len(d.Popups) != 0 || d.PCAlerts.confirming {
		return
	}
	for _, event := range d.Last.Events {
		if replay || !d.Seen[event.Notice.ID] {
			d.showPopup(event.Notice)
			return
		}
	}
}
func (d *winDesktop) showPopup(notice TeamNotice) {
	area := d.workArea()
	width := min(int(d.px(420)), int(area.Right-area.Left-d.px(32)))
	height := int(d.px(452))
	h := win("CreateWindowExW", 0x08000088, uintptr(unsafe.Pointer(wide(toastClass))), uintptr(unsafe.Pointer(wide("가공 완료 알림"))), 0x80000000,
		signed(area.Right-int32(width)-d.px(18)), signed(area.Bottom-int32(height)-d.px(80)), uintptr(width), uintptr(height), 0, 0, d.Instance, 0)
	if h != 0 {
		d.Popups[h] = &nativePopup{Notice: notice, LastTick: time.Now(), Remaining: 12 * time.Second}
		d.Seen[notice.ID] = true
		win("ShowWindow", h, 4)
		win("InvalidateRect", h, 0, 1)
	}
}
func (d *winDesktop) dismiss(h uintptr) {
	delete(d.Popups, h)
	win("DestroyWindow", h)
}
func (d *winDesktop) closePopups() {
	for h := range d.Popups {
		d.dismiss(h)
	}
}
func (d *winDesktop) replay() { d.showNextPopup(true) }
func (d *winDesktop) refresh() {
	d.pcAlertTick()
	now := time.Now()
	var mouse winPoint
	win("GetCursorPos", uintptr(unsafe.Pointer(&mouse)))
	for h, p := range d.Popups {
		var r winRect
		win("GetWindowRect", h, uintptr(unsafe.Pointer(&r)))
		hover := mouse.X >= r.Left && mouse.X < r.Right && mouse.Y >= r.Top && mouse.Y < r.Bottom
		if !hover && !p.Saving && p.ConfirmError == "" {
			p.Remaining -= now.Sub(p.LastTick)
		}
		p.LastTick = now
		if p.Remaining <= 0 {
			d.dismiss(h)
		}
	}
	d.showNextPopup(false)
}

func (d *winDesktop) confirm(h uintptr, popup *nativePopup) {
	p := d.PCAlerts
	if p.client == nil || p.confirming || p.pairing {
		return
	}
	p.confirming = true
	popup.Saving = true
	popup.ConfirmError = ""
	win("InvalidateRect", h, 0, 1)
	if d.confirmResults == nil {
		d.confirmResults = make(chan confirmResult, 1)
	}
	client, window, results, id := p.client, d.Window, d.confirmResults, popup.Notice.ID
	go func() {
		ctx, cancel := context.WithTimeout(p.ctx, 18*time.Second)
		defer cancel()
		target, err := client.confirm(ctx, id)
		results <- confirmResult{ID: id, Err: err, Target: target}
		win("PostMessageW", window, wmTeamConfirmResult, 0, 0)
	}()
}
func (d *winDesktop) confirmAllMachining() {
	pc := d.PCAlerts
	if pc.client == nil || pc.confirming || pc.pairing {
		return
	}
	pc.confirming = true
	d.confirmingAll, d.confirmAllFailed = true, false
	win("InvalidateRect", d.Badge, 0, 1)
	if d.confirmResults == nil {
		d.confirmResults = make(chan confirmResult, 1)
	}
	client, window, results := pc.client, d.Window, d.confirmResults
	go func() {
		ctx, cancel := context.WithTimeout(pc.ctx, 18*time.Second)
		defer cancel()
		ids, err := client.confirmAll(ctx)
		results <- confirmResult{All: true, IDs: ids, Err: err}
		win("PostMessageW", window, wmTeamConfirmResult, 0, 0)
	}()
}

func (d *winDesktop) drainTeamConfirmResults() {
	select {
	case result := <-d.confirmResults:
		if result.All {
			d.finishMachiningConfirmAll(result.IDs, result.Err)
			d.refresh()
			return
		}
		d.PCAlerts.confirming = false
		if result.Err == nil {
			if d.ConfirmedTeamNotices == nil {
				d.ConfirmedTeamNotices = make(map[int64]bool)
			}
			d.ConfirmedTeamNotices[result.ID] = true
			d.applyDesktopSnapshot(d.Last)
			go openBrowser(result.Target)
			return
		}
		if h := machiningPopupWindow(d, result.ID); h != 0 {
			popup := d.Popups[h]
			popup.Saving = false
			popup.ConfirmError = "저장 실패 · 다시 확인"
			win("InvalidateRect", h, 0, 1)
		}
	default:
	}
}

func nativeWindowProc(h, message, w, l uintptr) uintptr {
	desktopMu.RLock()
	d := currentDesktop
	desktopMu.RUnlock()
	if d == nil {
		return win("DefWindowProcW", h, message, w, l)
	}
	if h == d.Window {
		if message == d.TaskbarMessage && d.TaskbarMessage != 0 {
			d.addTray()
			return 0
		}
		return d.pcAlertWindowMessage(h, message, w, l)
	}
	popup := d.Popups[h]
	if h != d.Badge && popup == nil {
		return win("DefWindowProcW", h, message, w, l)
	}
	switch message {
	case wmPaint:
		var paint winPaint
		dc := win("BeginPaint", h, uintptr(unsafe.Pointer(&paint)))
		var r winRect
		win("GetClientRect", h, uintptr(unsafe.Pointer(&r)))
		if popup == nil {
			d.paintUnreadBadge(dc, r, d.Last.Unread, true)
		} else {
			d.paintMachiningPopup(dc, r, popup.Notice)
		}
		win("EndPaint", h, uintptr(unsafe.Pointer(&paint)))
		return 0
	case wmLButtonUp:
		if popup == nil {
			if int32(int16(l&0xffff)) >= d.px(166) {
				d.confirmAllMachining()
			} else {
				d.replay()
			}
			return 0
		}
		var r winRect
		win("GetClientRect", h, uintptr(unsafe.Pointer(&r)))
		x, y := int(int16(l)), int(int16(l>>16))
		if x >= int(r.Right-d.px(42)) && y < int(d.px(54)) {
			if !popup.Saving {
				d.dismiss(h)
			}
		} else if d.teamConfirmBounds(r).contains(x, y) {
			d.confirm(h, popup)
		}
		return 0
	case wmClose:
		if popup != nil && !popup.Saving {
			d.dismiss(h)
		}
		return 0
	}
	return win("DefWindowProcW", h, message, w, l)
}
