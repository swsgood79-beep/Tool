package main

import "errors"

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
		return a.commitAnnouncement(func(s *State) error {
			for i := range s.TeamNotices {
				if s.TeamNotices[i].ID == id {
					s.TeamNotices[i].ReadBy = append(s.TeamNotices[i].ReadBy, session.AccountID)
				}
			}
			return nil
		})
	}
	return errors.New("알림을 찾을 수 없습니다")
}

// Invoked only by the local native desktop's explicit confirm button, not a GET/link.
func (a *App) confirmDesktopTeamNotice(e desktopEvent) error {
	if e.Machining == nil || e.ID <= 0 || e.ID != e.Machining.ID {
		return errors.New("가공 완료 알림을 확인해 주세요")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.acknowledgeTeamNotice(e.ID, Session{})
}
func desktopTeamConfirmHit(e desktopEvent, x, y, width, height int) bool {
	return e.Machining != nil && x >= width-166 && x <= width-20 && y >= height-59 && y <= height-17
}
