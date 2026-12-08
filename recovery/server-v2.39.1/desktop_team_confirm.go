package main

import (
	"errors"
	"log"
	"time"
)

var errTeamConfirmBusy = errors.New("다른 작업 저장 대기 · 다시 확인")

// Caller holds a.mu. Confirmation records this recipient only; it never changes work.
func (a *App) acknowledgeTeamNotice(id int64, session Session) error {
	for _, n := range a.state.TeamNotices {
		if n.ID != id {
			continue
		}
		if !teamNoticeVisible(&a.state, n, session) {
			return errors.New("알림 확인 권한이 없습니다")
		}
		if containsAccount(n.ReadBy, session.AccountID) {
			return nil
		}
		return a.saveTeamReceipt(id, session.AccountID)
	}
	return errors.New("알림을 찾을 수 없습니다")
}

// Invoked only by the local native desktop's explicit confirm button, not a GET/link.
func (a *App) confirmDesktopTeamNotice(e desktopEvent) error {
	if e.Machining == nil || e.ID <= 0 || e.ID != e.Machining.ID {
		return errors.New("가공 완료 알림을 확인해 주세요")
	}
	start := time.Now()
	deadline := start.Add(3 * time.Second)
	for !a.mu.TryLock() {
		if time.Now().After(deadline) {
			log.Printf("[team-confirm] wait timeout after %dms", time.Since(start).Milliseconds())
			return errTeamConfirmBusy
		}
		time.Sleep(10 * time.Millisecond)
	}
	defer a.mu.Unlock()
	wait := time.Since(start)
	saved := time.Now()
	err := a.acknowledgeTeamNotice(e.ID, Session{})
	log.Printf("[team-confirm] lock_wait_ms=%d receipt_save_ms=%d success=%t", wait.Milliseconds(), time.Since(saved).Milliseconds(), err == nil)
	return err
}
func desktopTeamConfirmHit(e desktopEvent, x, y, width, height int) bool {
	return e.Machining != nil && x >= width-166 && x <= width-20 && y >= height-59 && y <= height-17
}
