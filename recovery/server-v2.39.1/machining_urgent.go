package main

import "errors"

func canMarkMachiningUrgent(s *State, session Session) bool {
	return managerAccount(s, session) && adminMenus(s, session).Machining
}

func (j *MachiningJob) clearUrgencyIfComplete() {
	if j.Urgent && machiningDone(j.Milling) >= j.Required {
		j.Urgent = false
	}
}

// A label belongs to the exact ERP job. Do not change the process revision
// while a worker is entering completion quantities.
func (a *App) markMachiningUrgent(id, action string) error {
	if action != "mark" && action != "clear" {
		return errors.New("긴급 표시 작업을 확인해 주세요")
	}
	return a.commitWithoutInspectionReport(machiningWork, func(s *State) error {
		j := machiningFind(s, id)
		if j == nil || j.Test {
			return errors.New("가공 작업을 찾을 수 없습니다")
		}
		if action == "mark" && machiningDone(j.Milling) >= j.Required {
			return errors.New("가공이 완료된 작업입니다. 목록을 새로고침해 주세요")
		}
		j.Urgent = action == "mark"
		return nil
	})
}
