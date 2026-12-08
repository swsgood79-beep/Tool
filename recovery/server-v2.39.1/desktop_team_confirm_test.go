package main

import (
	"errors"
	"testing"
	"time"
)

func desktopConfirmFixture179(t *testing.T) (*App, desktopEvent) {
	t.Helper()
	a := fixture(t)
	teamManager(t, a, "other179", nil)
	now := time.Now()
	if err := a.commitAnnouncement(func(s *State) error {
		s.MachiningJobs = []MachiningJob{{ID: "synthetic-confirm-job", Required: 8, Milling: []MachiningRun{{ID: "run179", Quantity: 8, Started: now, Completed: &now}}}}
		s.TeamNotices = append(s.TeamNotices, TeamNotice{ID: s.next(), JobID: "synthetic-confirm-job", RunID: "run179", Phase: "가공 2차", Part: "TEST-BASE-220L", Recipients: []string{"", "other179"}, Quantity: 8, Completed: 8, Required: 8, At: now})
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	return a, teamNoticeDesktop(a.state.TeamNotices[0])
}
func TestDesktopTeamConfirm179(t *testing.T) {
	a, e := desktopConfirmFixture179(t)
	jobs := string(jsonRaw(a.state.MachiningJobs))
	if a.desktopSnapshot().Unread != 1 {
		t.Fatal("initial native badge")
	}
	if err := a.confirmDesktopTeamNotice(e); err != nil {
		t.Fatal(err)
	}
	if a.desktopSnapshot().Unread != 0 || len(a.desktopSnapshot().Events) != 0 {
		t.Fatal("native badge not cleared")
	}
	n := a.state.TeamNotices[0]
	if !containsAccount(n.ReadBy, "") || containsAccount(n.ReadBy, "other179") {
		t.Fatal("recipient isolation")
	}
	if jobs != string(jsonRaw(a.state.MachiningJobs)) {
		t.Fatal("work changed")
	}
	if err := a.confirmDesktopTeamNotice(e); err != nil {
		t.Fatal("idempotent retry", err)
	}
	if len(a.state.TeamNotices[0].ReadBy) != 1 {
		t.Fatal("duplicate receipt")
	}
	restored, err := newApp(a.dir)
	if err != nil || restored.desktopSnapshot().Unread != 0 {
		t.Fatal("restart", err)
	}
}
func TestDesktopTeamConfirmFailure179(t *testing.T) {
	a, e := desktopConfirmFixture179(t)
	before := string(jsonRaw(a.state.MachiningJobs))
	a.directHook = func(phase, name string) error {
		if phase == "team-receipt-prepared" {
			return errors.New("synthetic save failure")
		}
		return nil
	}
	if err := a.confirmDesktopTeamNotice(e); err == nil {
		t.Fatal("failure hidden")
	}
	if a.desktopSnapshot().Unread != 1 || len(a.state.TeamNotices[0].ReadBy) != 0 || before != string(jsonRaw(a.state.MachiningJobs)) {
		t.Fatal("failed ack changed state")
	}
	a.directHook = nil
	if err := a.confirmDesktopTeamNotice(e); err != nil {
		t.Fatal("retry", err)
	}
}
func TestDesktopTeamConfirmGuards179(t *testing.T) {
	for _, kind := range []string{"withdrawn", "not-recipient", "inspection", "wrong-id"} {
		t.Run(kind, func(t *testing.T) {
			a, e := desktopConfirmFixture179(t)
			switch kind {
			case "withdrawn":
				a.state.TeamNotices[0].Withdrawn = true
			case "not-recipient":
				a.state.TeamNotices[0].Recipients = []string{"other179"}
			case "inspection":
				e.Machining = nil
			case "wrong-id":
				e.ID++
			}
			before := string(jsonRaw(a.state.TeamNotices))
			if err := a.confirmDesktopTeamNotice(e); err == nil {
				t.Fatal("unsafe ack")
			}
			if before != string(jsonRaw(a.state.TeamNotices)) {
				t.Fatal("guard changed notices")
			}
		})
	}
}
func TestDesktopTeamConfirmHit179(t *testing.T) {
	e := desktopEvent{Machining: &TeamNotice{}}
	if !desktopTeamConfirmHit(e, 320, 420, 420, 456) {
		t.Fatal("confirm button not recognized")
	}
	for _, p := range [][2]int{{20, 200}, {400, 20}, {5, 430}, {320, 455}} {
		if desktopTeamConfirmHit(e, p[0], p[1], 420, 456) {
			t.Fatal("body/close/margin confirmed", p)
		}
	}
	e.Machining = nil
	if desktopTeamConfirmHit(e, 320, 420, 420, 456) {
		t.Fatal("inspection ack intercepted")
	}
}
