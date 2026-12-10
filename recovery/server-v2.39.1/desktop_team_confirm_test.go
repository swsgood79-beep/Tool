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
func TestDesktopTeamConfirmBoundsAtFractionalDPI(t *testing.T) {
	for _, scale := range []float64{1, 1.25, 1.5, 1.75, 2} {
		pixels := func(dp int) int { return int(float64(dp) * scale) }
		w, h := pixels(420), pixels(456)
		bounds := desktopTeamConfirmBounds(w, h, pixels)
		if !bounds.contains(bounds.left, bounds.top) || !bounds.contains(bounds.right-1, bounds.bottom-1) {
			t.Fatal("painted confirm button is not fully clickable", scale)
		}
		if bounds.contains(bounds.right, bounds.bottom) || bounds.contains(bounds.left-1, bounds.top) || bounds.contains(w-pixels(30), pixels(25)) {
			t.Fatal("activated confirm in the margin or close button", scale)
		}
	}
}

func TestDesktopPopupCanConfirmWhileAnotherTaskHoldsAppLock(t *testing.T) {
	a, _ := desktopConfirmFixture179(t)
	event := a.desktopSnapshot().Events[0]
	a.mu.Lock()
	done := make(chan error, 1)
	go func() { done <- a.confirmDesktopTeamNotice(event) }()
	select {
	case err := <-done:
		if err != nil {
			a.mu.Unlock()
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		a.mu.Unlock()
		t.Fatal("native confirmation waited for the busy application lock")
	}
	receipt, err := a.readTeamReceiptStore(event.receiptScope)
	a.mu.Unlock()
	if err != nil || len(receipt.Receipts) != 1 || !containsAccount(receipt.Receipts[0].ReadBy, "") {
		t.Fatal("receipt wasn't durable before confirming", err)
	}
	reloaded, err := newApp(a.dir)
	if err != nil || reloaded.desktopSnapshot().Unread != 0 {
		t.Fatal("confirmation did not survive restart", err)
	}
	if target := desktopTeamConfirmTarget(event); target != "/machining-admin?filter=receipt" || safeNext(target) != target {
		t.Fatal("confirmation opens the wrong destination")
	}
}

func TestDesktopConfirmAllMachining211(t *testing.T) {
	a, _ := desktopConfirmFixture179(t)
	if err := a.commitAnnouncement(func(s *State) error {
		base := s.TeamNotices[0]
		for _, kind := range []string{"machining", "machining", "assembly", "withdrawn", "private"} {
			n := base
			n.ID = s.next()
			n.TestKind = kind
			n.Withdrawn = kind == "withdrawn"
			if kind == "private" {
				n.Recipients = []string{"other179"}
			}
			s.TeamNotices = append(s.TeamNotices, n)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	before := string(jsonRaw(a.state.MachiningJobs))
	writes := 0
	a.directHook = func(phase, _ string) error {
		if phase == "team-receipt-prepared" {
			writes++
			if writes == 1 {
				return errors.New("synthetic save failure")
			}
		}
		return nil
	}
	if ids, err := a.confirmAllDesktopMachiningNotices(); err == nil || len(ids) != 0 || a.desktopSnapshot().Unread != 4 {
		t.Fatal("failed save changed unread state", ids, err)
	}
	if ids, err := a.confirmAllDesktopMachiningNotices(); err != nil || len(ids) != 3 || writes != 2 {
		t.Fatal("expected three acknowledgments in one write", ids, err, writes)
	}
	if ids, err := a.confirmAllDesktopMachiningNotices(); err != nil || len(ids) != 0 || writes != 2 {
		t.Fatal("retry was not idempotent", ids, err, writes)
	}
	restored, err := newApp(a.dir)
	if err != nil {
		t.Fatal(err)
	}
	remaining := restored.desktopSnapshot().Events
	if len(remaining) != 1 || remaining[0].Machining.TestKind != "assembly" {
		t.Fatal("unexpected unread state after restart", remaining)
	}
	for i, n := range restored.state.TeamNotices {
		if containsAccount(n.ReadBy, "") != (i < 3) || containsAccount(n.ReadBy, "other179") {
			t.Fatal("bulk acknowledgment affected another recipient or alert", i)
		}
	}
	if string(jsonRaw(restored.state.MachiningJobs)) != before {
		t.Fatal("machining records changed")
	}
}
