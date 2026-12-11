package main

import "errors"

type testRecipientChoice struct {
	ID, Name                                                   string
	Production, Machining, AssemblySelected, MachiningSelected bool
}

func testRecipientChoices(s *State) []testRecipientChoice {
	choices := []testRecipientChoice{}
	owner := Session{}
	m := adminMenus(s, owner)
	choices = append(choices, testRecipientChoice{ID: "", Name: ownerDisplayName(s) + " (대표)", Production: m.Production, Machining: m.Machining, AssemblySelected: containsAccount(s.AssemblyTestRecipients, ""), MachiningSelected: containsAccount(s.MachiningTestRecipients, "")})
	for _, u := range s.AdminAccounts {
		ss := Session{AccountID: u.ID}
		m := adminMenus(s, ss)
		if !u.Enabled || (!managerAccount(s, ss) && !m.Machining) {
			continue
		}
		choices = append(choices, testRecipientChoice{ID: u.ID, Name: u.Name, Production: m.Production, Machining: m.ReceivesMachiningAlerts(), AssemblySelected: containsAccount(s.AssemblyTestRecipients, u.ID), MachiningSelected: containsAccount(s.MachiningTestRecipients, u.ID)})
	}
	return choices
}
func validateTestRecipients(s *State, ids []string, kind string) ([]string, error) {
	out := []string{}
	for _, id := range ids {
		found := false
		for _, choice := range testRecipientChoices(s) {
			if choice.ID == id && (kind == "assembly" && choice.Production || kind == "machining" && choice.Machining) {
				found = true
				break
			}
		}
		if !found {
			return nil, errors.New("선택한 관리자의 활성 상태와 해당 팀 메뉴 권한을 확인해 주세요")
		}
		if !containsAccount(out, id) {
			out = append(out, id)
		}
	}
	return out, nil
}
func testRecipients(s *State, kind string) []string {
	ids := s.MachiningTestRecipients
	if kind == "assembly" {
		ids = s.AssemblyTestRecipients
	}
	out := []string{}
	for _, id := range ids {
		if valid, e := validateTestRecipients(s, []string{id}, kind); e == nil {
			out = append(out, valid...)
		}
	}
	return out
}
