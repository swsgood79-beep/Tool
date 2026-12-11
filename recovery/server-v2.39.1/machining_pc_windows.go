//go:build windows

package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

const (
	pcAlertTitle = "알파 · 가공 PC 알림"
	pcAlertPair  = 301
	pcAlertCode  = 302
	pcAlertHelp  = 303
)

var machiningPCShowPairResult bool

type machiningPCWindow struct {
	ctx                          context.Context
	path                         string
	client                       *machiningPCClient
	updates                      chan machiningPCUpdate
	nextPoll                     time.Time
	polling, pairing, confirming bool
}

type machiningPCUpdate struct {
	link    *machiningPCLink
	notices []TeamNotice
	err     error
	pair    bool
}

func runMachiningPC(home string) error {
	dir := filepath.Join(home, "AlphaMachiningPC")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	unlock, err := lockData(filepath.Join(dir, "running.lock"))
	if err != nil {
		return errors.New("가공 PC 알림이 이미 실행 중입니다. 작업표시줄 알림 영역에서 확인해 주세요")
	}
	defer unlock()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	pc := &machiningPCWindow{ctx: ctx, path: filepath.Join(dir, "connection.dpapi"), updates: make(chan machiningPCUpdate, 2)}
	if link, err := loadMachiningPCLink(pc.path); err == nil {
		pc.client = &machiningPCClient{link: link}
	}
	d := &winDesktop{PCAlerts: pc, Stop: cancel, Controls: map[int]uintptr{}, Labels: map[int]string{}, Popups: map[uintptr]*nativePopup{}, Seen: map[int64]bool{}, Scale: 1}
	return d.runMachiningPCWindow()
}

func (d *winDesktop) runMachiningPCWindow() error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if p := user32.NewProc("SetProcessDPIAware"); p.Find() == nil {
		p.Call()
	}
	mainClass, toastClass, badgeClass = "AlphaMachiningPCMain", "AlphaMachiningPCPopup", "AlphaMachiningPCUnread"
	d.Instance, _, _ = kernel32.NewProc("GetModuleHandleW").Call(0)
	d.Icon = makeNativeIcon(d.Instance)
	if d.Icon != 0 {
		defer win("DestroyIcon", d.Icon)
	}
	for _, class := range []string{mainClass, toastClass, badgeClass} {
		if err := registerNativeClass(class, d.Instance, d.Icon); err != nil {
			return err
		}
	}
	desktopMu.Lock()
	currentDesktop = d
	desktopMu.Unlock()
	defer func() {
		desktopMu.Lock()
		currentDesktop = nil
		desktopMu.Unlock()
	}()
	d.Window = win("CreateWindowExW", 0, uintptr(unsafe.Pointer(wide(mainClass))), uintptr(unsafe.Pointer(wide(pcAlertTitle))), 0x00ca0000, 0x80000000, 0x80000000, 540, 260, 0, 0, d.Instance, 0)
	if d.Window == 0 {
		return errors.New("가공 PC 알림 창을 열 수 없습니다")
	}
	if p := user32.NewProc("GetDpiForWindow"); p.Find() == nil {
		if dpi, _, _ := p.Call(d.Window); dpi > 0 {
			d.Scale = float64(dpi) / 96
		}
	}
	win("SetWindowPos", d.Window, 0, 0, 0, uintptr(d.px(530)), uintptr(d.px(250)), 0x06)
	d.Font = d.makeFont(14, 400)
	d.Bold = d.makeFont(15, 700)
	d.Large = d.makeFont(23, 700)
	defer func() {
		for _, font := range []uintptr{d.Font, d.Bold, d.Large} {
			gdi("DeleteObject", font)
		}
	}()
	d.TaskbarMessage = win("RegisterWindowMessageW", uintptr(unsafe.Pointer(wide("TaskbarCreated"))))
	d.control(pcAlertHelp, "STATIC", "가공 관리 → 가공 PC 알림 연결에서 만든 코드를 붙여 넣으세요.", 0)
	d.control(pcAlertCode, "EDIT", "", 0x008100a0)
	d.control(pcAlertPair, "BUTTON", "연결", 0x10000)
	d.control(idStatus, "STATIC", "연결 코드를 입력해 주세요.", 0)
	d.control(idAdmin, "BUTTON", "가공 관리 열기", 0x10000)
	d.control(idExit, "BUTTON", "종료", 0x10000)
	d.pcAlertLayout()
	d.addTray()
	win("SetTimer", d.Window, 1, 250, 0)
	if d.PCAlerts.client == nil || !d.TrayAdded {
		win("ShowWindow", d.Window, 5)
	}
	d.refresh()
	var message winMessage
	for {
		r := win("GetMessageW", uintptr(unsafe.Pointer(&message)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		win("TranslateMessage", uintptr(unsafe.Pointer(&message)))
		win("DispatchMessageW", uintptr(unsafe.Pointer(&message)))
	}
	return nil
}

func (d *winDesktop) pcAlertLayout() {
	for _, row := range [][5]int{
		{pcAlertHelp, 18, 14, 490, 26}, {pcAlertCode, 18, 48, 382, 32}, {pcAlertPair, 411, 48, 91, 32},
		{idStatus, 18, 96, 490, 34}, {idAdmin, 18, 155, 158, 32}, {idExit, 411, 155, 91, 32},
	} {
		if h := d.Controls[row[0]]; h != 0 {
			win("MoveWindow", h, uintptr(d.px(row[1])), uintptr(d.px(row[2])), uintptr(d.px(row[3])), uintptr(d.px(row[4])), 1)
		}
	}
}

func (d *winDesktop) pcAlertCommand(id int) {
	p := d.PCAlerts
	switch id {
	case pcAlertPair:
		if p.pairing {
			return
		}
		if p.polling || p.confirming {
			d.set(idStatus, "서버를 확인 중입니다. 잠시 뒤 다시 눌러 주세요.")
			return
		}
		buf := make([]uint16, 1024)
		win("GetWindowTextW", d.Controls[pcAlertCode], uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
		code := syscall.UTF16ToString(buf)
		d.set(idStatus, "연결 중…")
		p.pairing = true
		go func() {
			ctx, cancel := context.WithTimeout(p.ctx, 10*time.Second)
			defer cancel()
			link, err := pairMachiningPC(ctx, code)
			if err == nil {
				err = saveMachiningPCLink(p.path, link)
			}
			p.updates <- machiningPCUpdate{link: &link, err: err, pair: true}
		}()
	case idAdmin:
		d.open(machiningPCTarget)
	case idUnread:
		d.replay()
	case idExit:
		d.shutdown()
	}
}

func (d *winDesktop) pcAlertTick() {
	p := d.PCAlerts
	select {
	case update := <-p.updates:
		if update.pair {
			p.pairing = false
			if update.err != nil {
				d.set(idStatus, machiningPCStatus(update.err))
				return
			}
			p.client = &machiningPCClient{link: *update.link}
			p.nextPoll = time.Time{}
			d.Seen = map[int64]bool{}
			d.ConfirmedTeamNotices = nil
			d.applyDesktopSnapshot(desktopView{})
			win("SetWindowTextW", d.Controls[pcAlertCode], uintptr(unsafe.Pointer(wide(""))))
			if machiningPCShowPairResult {
				d.set(idStatus, "코드 확인 완료 · 알림 서버 확인 중…")
			} else if d.TrayAdded {
				win("ShowWindow", d.Window, 0)
			}
		} else {
			p.polling = false
			if update.err != nil {
				d.set(idStatus, machiningPCStatus(update.err))
				d.trayTip(pcAlertTitle + " · 연결 대기")
				if errors.Is(update.err, errMachiningPCDisconnected) {
					d.applyDesktopSnapshot(desktopView{})
					p.nextPoll = time.Now().Add(30 * time.Second)
				}
				return
			}
			v := desktopView{Connected: true, Unread: len(update.notices)}
			for _, n := range update.notices {
				v.Events = append(v.Events, teamNoticeDesktop(n))
			}
			d.applyDesktopSnapshot(v)
			d.set(idStatus, fmt.Sprintf("연결됨 · 안 읽음 %d", d.Last.Unread))
		}
	default:
	}
	if p.client != nil && !p.polling && !p.pairing && !p.confirming && !time.Now().Before(p.nextPoll) {
		p.polling = true
		p.nextPoll = time.Now().Add(6 * time.Second)
		client := p.client
		go func() {
			ctx, cancel := context.WithTimeout(p.ctx, 18*time.Second)
			defer cancel()
			notices, err := client.notices(ctx)
			p.updates <- machiningPCUpdate{notices: notices, err: err}
		}()
	}
}

func (d *winDesktop) pcAlertWindowMessage(h, m, w, l uintptr) uintptr {
	switch m {
	case wmSize:
		d.pcAlertLayout()
	case wmCommand:
		d.pcAlertCommand(int(w & 0xffff))
	case wmClose:
		if d.TrayAdded {
			win("ShowWindow", h, 0)
		} else {
			d.shutdown()
		}
	case wmNativeStop:
		d.shutdown()
	case wmDestroy:
		d.removeTray()
		win("PostQuitMessage", 0)
	case wmTimer:
		d.drainTeamConfirmResults()
		d.refresh()
	case wmTray:
		if l&0xffff == wmRButtonUp {
			d.pcAlertTrayMenu()
		} else if l&0xffff == wmLButtonDouble || l&0xffff == wmLButtonUp {
			win("ShowWindow", h, 9)
			win("SetForegroundWindow", h)
		}
	case wmTeamConfirmResult:
		d.drainTeamConfirmResults()
	case wmPaint:
		var ps winPaint
		dc := win("BeginPaint", h, uintptr(unsafe.Pointer(&ps)))
		var r winRect
		win("GetClientRect", h, uintptr(unsafe.Pointer(&r)))
		fill(dc, r, cBack)
		win("EndPaint", h, uintptr(unsafe.Pointer(&ps)))
	default:
		return win("DefWindowProcW", h, m, w, l)
	}
	return 0
}

func (d *winDesktop) pcAlertTrayMenu() {
	menu := win("CreatePopupMenu")
	defer win("DestroyMenu", menu)
	for _, item := range []struct {
		id    uintptr
		label string
	}{
		{201, "연결 창 열기"}, {idUnread, "안 읽은 알림 다시 보기"}, {idAdmin, "가공 관리 열기"}, {idExit, "종료"},
	} {
		win("AppendMenuW", menu, 0, item.id, uintptr(unsafe.Pointer(wide(item.label))))
	}
	var p winPoint
	win("GetCursorPos", uintptr(unsafe.Pointer(&p)))
	win("SetForegroundWindow", d.Window)
	id := win("TrackPopupMenu", menu, 0x102, signed(p.X), signed(p.Y), 0, d.Window, 0)
	if id == 201 {
		win("ShowWindow", d.Window, 9)
	} else if id != 0 {
		d.pcAlertCommand(int(id))
	}
	win("PostMessageW", d.Window, 0, 0, 0)
}

func (d *winDesktop) pcAlertOpen() {
	if c := d.PCAlerts.client; c != nil {
		go func() {
			c.mu.Lock()
			target := c.link.Origin + machiningPCTarget
			c.mu.Unlock()
			d.ReceiptWindow.open(target, func() string { return target })
		}()
	}
}
