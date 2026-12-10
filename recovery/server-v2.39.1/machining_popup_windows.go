//go:build windows

package main

import (
	"fmt"
	"strings"
	"time"
)

func (d *winDesktop) paintMachiningPopup(dc uintptr, r winRect, n TeamNotice) {
	s := d.px
	navy := colorref(7, 30, 66)
	bg, edge := colorref(148, 54, 0), colorref(255, 152, 0)
	kind := "일부 완료"
	if n.Required > 0 && n.Completed >= n.Required {
		bg, edge = colorref(0, 98, 62), colorref(165, 239, 0)
		kind = "전량 완료"
	}
	title := n.Phase + " · " + kind
	if n.Test {
		title = "테스트 · " + title
	}
	if n.TestKind == "assembly" {
		title = "조립 알림 테스트"
	}
	fill(dc, r, edge)
	roundedFill(dc, winRect{s(4), s(4), r.Right - s(4), r.Bottom - s(4)}, bg, edge, s(14))
	fill(dc, winRect{s(8), s(8), r.Right - s(8), s(54)}, navy)
	drawText(dc, title, winRect{s(18), s(15), r.Right - s(46), s(48)}, cWhite, d.Bold, 0x20|4|0x8000)
	drawText(dc, "×", winRect{r.Right - s(42), s(15), r.Right - s(15), s(46)}, cWhite, d.Bold, 0x20|1|4)
	quantity := fmt.Sprintf("이번 완료 %d개", n.Quantity)
	progress := fmt.Sprintf("누적 %d/%d개 · 남음 %d개", n.Completed, n.Required, max(0, n.Required-n.Completed))
	type popupField struct {
		label, value string
		y, h         int
	}
	fields := []popupField{{"작업자", n.Worker, 321, 28}, {"발주번호", n.Purchase, 353, 28}}
	if n.TestKind == "assembly" {
		drawText(dc, quantity, winRect{s(18), s(65), r.Right - s(18), s(107)}, cWhite, d.Large, 0x20|4)
		fill(dc, winRect{s(16), s(117), r.Right - s(16), s(157)}, navy)
		drawText(dc, progress, winRect{s(24), s(120), r.Right - s(24), s(153)}, colorref(224, 255, 0), d.Bold, 0x20|4)
		drawText(dc, n.Part, winRect{s(18), s(169), r.Right - s(18), s(220)}, cWhite, d.Bold, 0x10|0x8000)
		fields = []popupField{{"수주", n.Order, 230, 28}, {"프로젝트", n.Project, 264, 45}, {"작업자", n.Worker, 316, 28}, {"발주번호", n.Purchase, 350, 28}}
	} else {
		order, project := strings.TrimSpace(n.Order), strings.TrimSpace(n.Project)
		if order == "" {
			order = "수주번호 확인 필요"
		}
		if project == "" {
			project = "프로젝트명 확인 필요"
		}
		drawText(dc, order, winRect{s(18), s(63), r.Right - s(18), s(98)}, cWhite, d.Large, 0x20|4|0x8000|0x800)
		drawText(dc, project, winRect{s(18), s(101), r.Right - s(18), s(180)}, cWhite, d.Large, 0x10|0x8000|0x800)
		fill(dc, winRect{s(16), s(187), r.Right - s(16), s(251)}, navy)
		drawText(dc, quantity, winRect{s(24), s(190), r.Right - s(24), s(218)}, cWhite, d.Bold, 0x20|4)
		drawText(dc, progress, winRect{s(24), s(220), r.Right - s(24), s(248)}, colorref(224, 255, 0), d.Bold, 0x20|4)
		drawText(dc, n.Part, winRect{s(18), s(263), r.Right - s(18), s(313)}, cWhite, d.Bold, 0x10|0x8000|0x800)
	}
	for _, field := range fields {
		value := field.value
		if value == "" {
			value = "확인 필요"
		}
		drawText(dc, field.label, winRect{s(18), s(field.y), s(98), s(field.y + field.h)}, cWhite, d.Font, 0x20|4)
		drawText(dc, value, winRect{s(102), s(field.y), r.Right - s(18), s(field.y + field.h)}, cWhite, d.Bold, 0x10|0x8000)
	}
	when, label := n.At.In(kst).Format("01.02 15:04"), "확인"
	if p := d.Popups[machiningPopupWindow(d, n.ID)]; p != nil {
		if p.Saving {
			label = "저장 중…"
		}
		if p.ConfirmError != "" {
			when = p.ConfirmError
			label = "다시 확인"
		}
	}
	drawText(dc, when, winRect{s(18), r.Bottom - s(49), r.Right - s(170), r.Bottom - s(20)}, cWhite, d.Font, 0x20|4)
	bounds := d.teamConfirmBounds(r)
	roundedFill(dc, winRect{int32(bounds.left), int32(bounds.top), int32(bounds.right), int32(bounds.bottom)}, navy, cWhite, s(8))
	drawText(dc, label, winRect{r.Right - s(160), r.Bottom - s(54), r.Right - s(26), r.Bottom - s(21)}, cWhite, d.Bold, 0x20|1|4)
}

// Native UI thread only.
func machiningPopupWindow(d *winDesktop, id int64) uintptr {
	for h, p := range d.Popups {
		if p.Notice.ID == id {
			return h
		}
	}
	return 0
}

func (d *winDesktop) teamConfirmBounds(client winRect) teamConfirmRect {
	return desktopTeamConfirmBounds(int(client.Right), int(client.Bottom), func(dp int) int { return int(d.px(dp)) })
}

func (d *winDesktop) unreadBadgeWidth(hasMachining bool) int32 {
	if hasMachining {
		return d.px(296)
	}
	return d.px(166)
}

func (d *winDesktop) paintUnreadBadge(dc uintptr, r winRect, unread int, hasMachining bool) {
	fill(dc, r, cAccent)
	if hasMachining {
		button := winRect{d.px(166), 0, r.Right, r.Bottom}
		r.Right = button.Left
		fill(dc, button, colorref(23, 58, 105))
		label := "모두 읽음"
		switch {
		case d.confirmingAll:
			label = "저장 중…"
		case d.confirmAllFailed:
			label = "다시 시도"
		}
		drawText(dc, label, button, cWhite, d.Bold, 0x20|1|4)
	}
	drawText(dc, fmt.Sprintf("안 읽음 %d", unread), r, cWhite, d.Bold, 0x20|1|4)
}

func (d *winDesktop) finishMachiningConfirmAll(ids []int64, err error) {
	d.confirmingAll = false
	d.confirmAllFailed = err != nil
	if d.PCAlerts != nil {
		d.PCAlerts.confirming = false
		d.PCAlerts.nextPoll = time.Time{}
	}
	if err == nil {
		if d.ConfirmedTeamNotices == nil {
			d.ConfirmedTeamNotices = make(map[int64]bool)
		}
		for _, id := range ids {
			d.ConfirmedTeamNotices[id] = true
		}
		d.applyDesktopSnapshot(d.Last)
	}
	if d.Badge != 0 {
		win("InvalidateRect", d.Badge, 0, 1)
	}
}
