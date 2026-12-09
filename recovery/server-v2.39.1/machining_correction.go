package main

import (
	"errors"
	"strings"
	"time"
)

type MachiningCorrection struct {
	Phase, Action, Reason string
	Before                MachiningRun
	After                 *MachiningRun `json:",omitempty"`
	Actor                 MachiningActor
	At                    time.Time
	Notices               []TeamNotice `json:",omitempty"`
}

func (a *App) correctMachining(session Session, id, phase, runID, action, reason string, revision int64, quantity int) error {
	if !validAccountSession(&a.state, session) || !managerAccount(&a.state, session) || !adminMenus(&a.state, session).Machining {
		return errors.New("가공 관리 권한이 필요합니다")
	}
	reason = strings.TrimSpace(reason)
	if action == "stage-quantity" && (reason == "" || len([]rune(reason)) > 300) {
		return errors.New("수량 정정 사유를 300자 이내로 입력해 주세요")
	}
	return a.commitAnnouncement(func(s *State) error {
		j := machiningFind(s, id)
		if j == nil || j.Revision != revision {
			return errors.New("작업이 변경됐습니다. 다시 열어 확인해 주세요")
		}
		if action == "stage-cancel-all" {
			if len(j.Cutting)+len(j.MillingFirst)+len(j.Milling) == 0 {
				return errors.New("취소할 가공 작업이 없습니다")
			}
			j.Cutting, j.MillingFirst, j.Milling = nil, nil, nil
			j.LegacyMilling = nil
			j.Workflow = 2
			refreshMachiningSourceMatch(j)
			for i := range s.TeamNotices {
				if s.TeamNotices[i].JobID == id {
					s.TeamNotices[i].Withdrawn = true
				}
			}
			j.Revision++
			return nil
		}
		var runs *[]MachiningRun
		var upper int
		switch phase {
		case "cutting":
			runs = &j.Cutting
			upper = j.Required
			if len(j.MillingFirst) > 0 || len(j.Milling) > 0 {
				return errors.New("후속 가공 기록이 있습니다. 2차·1차 순서로 먼저 정리해 주세요")
			}
		case "milling1":
			runs = &j.MillingFirst
			upper = machiningDone(j.Cutting) - machiningFirstCredit(j, false)
			if len(j.Milling) > 0 {
				return errors.New("2차 가공 기록을 먼저 정리해 주세요")
			}
		case "milling2":
			runs = &j.Milling
			upper = machiningFirstDone(j)
		default:
			return errors.New("공정을 확인해 주세요")
		}
		if len(*runs) == 0 || (*runs)[len(*runs)-1].ID != runID {
			return errors.New("해당 공정의 가장 최근 작업부터 수정·취소해 주세요")
		}
		index := len(*runs) - 1
		r := &(*runs)[index]
		// Legacy cross-stage credit cannot be safely rewritten as a modern second stage.
		if phase == "milling2" && machiningLegacy(j, r.ID) {
			return errors.New("기존 공정 이력이 연결된 작업은 직접 수정할 수 없습니다")
		}
		audit := MachiningCorrection{Phase: phase, Action: action, Reason: reason, Before: *r, Actor: machiningActor(s, session), At: time.Now()}
		switch action {
		case "stage-cancel":
			*runs = append([]MachiningRun{}, (*runs)[:index]...)
		case "stage-quantity":
			if r.Completed == nil {
				return errors.New("진행 중인 작업은 취소 후 실제 수량으로 다시 완료해 주세요")
			}
			others := machiningDone((*runs)[:index])
			if quantity < 1 || quantity > upper-others {
				return errors.New("완료 수량은 앞 공정과 전체 수량 범위 안에서 입력해 주세요")
			}
			if r.Quantity != quantity {
				// An acknowledgement applies to the original quantity.
				// Keep it in Before and let staff confirm the corrected quantity.
				r.ReceiptAt, r.ReceiptBy = nil, nil
			}
			r.Quantity = quantity
			after := *r
			audit.After = &after
		default:
			return errors.New("수정·취소 요청을 확인해 주세요")
		}
		for i := range s.TeamNotices {
			n := &s.TeamNotices[i]
			if n.JobID == id && n.RunID == runID && !n.Withdrawn {
				if audit.After != nil {
					audit.Notices = append(audit.Notices, *n)
				}
				n.Withdrawn = true
			}
		}
		if phase == "milling2" && audit.After != nil {
			machiningCompletionNotice(s, j, phase, *audit.After, audit.At)
			s.TeamNotices[len(s.TeamNotices)-1].Phase = "가공 2차 정정"
		}
		if audit.After != nil {
			j.Corrections = append(j.Corrections, audit)
		}
		if phase == "milling2" && audit.Before.ReceiptAt != nil {
			refreshMachiningSourceMatch(j)
		}
		j.Revision++
		return nil
	})
}
