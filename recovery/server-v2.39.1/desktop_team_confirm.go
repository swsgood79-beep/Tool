package main

import (
	"context"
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
		return a.saveTeamReceipt(n, session.AccountID)
	}
	return errors.New("알림을 찾을 수 없습니다")
}

// Invoked only by the local native desktop's explicit confirm button, not a GET/link.
func (a *App) confirmDesktopTeamNotice(e desktopEvent) error {
	if e.Machining == nil || e.ID <= 0 || e.ID != e.Machining.ID {
		return errors.New("가공 완료 알림을 확인해 주세요")
	}
	if e.receiptScope != (teamReceiptScope{}) {
		return a.confirmDesktopSnapshotNotice(e)
	}
	start := time.Now()
	if err := a.lockTeamConfirmation(context.Background()); err != nil {
		log.Printf("[team-confirm] wait timeout after %dms", time.Since(start).Milliseconds())
		return err
	}
	defer a.mu.Unlock()
	wait := time.Since(start)
	saved := time.Now()
	err := a.acknowledgeTeamNotice(e.ID, Session{})
	log.Printf("[team-confirm] lock_wait_ms=%d receipt_save_ms=%d success=%t", wait.Milliseconds(), time.Since(saved).Milliseconds(), err == nil)
	return err
}

func (a *App) confirmDesktopSnapshotNotice(e desktopEvent) error {
	n := *e.Machining
	if n.Withdrawn || !containsAccount(n.Recipients, "") {
		return errors.New("알림 확인 권한이 없습니다")
	}
	if err := a.storeTeamReceipt(e.receiptScope, n, ""); err != nil {
		return err
	}
	if a.mu.TryLock() {
		a.applyTeamReceipt(e.receiptScope, n, "")
		a.mu.Unlock()
	} else {
		go func() {
			a.mu.Lock()
			defer a.mu.Unlock()
			a.applyTeamReceipt(e.receiptScope, n, "")
		}()
	}
	return nil
}

// Caller holds App.mu. Use one durable write for all eligible receipts.
func (a *App) acknowledgeAllMachiningNotices(session Session) ([]int64, error) {
	var notices []TeamNotice
	var indices []int
	ids := make([]int64, 0)
	received := indexReceivedMachiningRuns(&a.state)
	for i, notice := range a.state.TeamNotices {
		if notice.TestKind == "assembly" || received.includes(notice) || !teamNoticeVisible(&a.state, notice, session) ||
			containsAccount(notice.ReadBy, session.AccountID) {
			continue
		}
		notices = append(notices, notice)
		indices = append(indices, i)
		ids = append(ids, notice.ID)
	}
	if len(notices) == 0 {
		return ids, nil
	}
	if err := a.storeTeamReceipts(teamReceiptScopeFor(&a.state), notices, session.AccountID); err != nil {
		return nil, err
	}
	for _, i := range indices {
		notice := &a.state.TeamNotices[i]
		notice.ReadBy = append(notice.ReadBy, session.AccountID)
	}
	return ids, nil
}

func (a *App) confirmAllDesktopMachiningNotices() ([]int64, error) {
	if err := a.lockTeamConfirmation(context.Background()); err != nil {
		return nil, err
	}
	defer a.mu.Unlock()
	return a.acknowledgeAllMachiningNotices(Session{})
}

func desktopTeamConfirmTarget(e desktopEvent) string {
	if e.Machining != nil && e.Machining.TestKind == "assembly" {
		return ""
	}
	return "/machining-admin?filter=receipt"
}

// A confirmation may wait for another save, but should return a retryable
// result rather than block indefinitely before reaching its receipt store.
func (a *App) lockTeamConfirmation(ctx context.Context) error {
	wait, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for {
		if wait.Err() != nil {
			return errTeamConfirmBusy
		}
		if a.mu.TryLock() {
			if wait.Err() != nil {
				a.mu.Unlock()
				return errTeamConfirmBusy
			}
			return nil
		}
		select {
		case <-wait.Done():
			return errTeamConfirmBusy
		case <-ticker.C:
		}
	}
}

type teamConfirmRect struct{ left, top, right, bottom int }

func desktopTeamConfirmBounds(width, height int, pixels func(int) int) teamConfirmRect {
	return teamConfirmRect{width - pixels(166), height - pixels(59), width - pixels(20), height - pixels(17)}
}

func (r teamConfirmRect) contains(x, y int) bool {
	return x >= r.left && y >= r.top && x < r.right && y < r.bottom
}
