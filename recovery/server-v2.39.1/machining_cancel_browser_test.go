package main

import (
	"net/http/httptest"
	"os"
	"os/exec"
	"testing"
	"time"
)

func TestMachiningCancelAfterReceiptBrowser(t *testing.T) {
	if os.Getenv("MACHINING_CANCEL_BROWSER") != "1" {
		t.Skip("optional Chromium")
	}
	a := fixture(t)
	owner := adminCookie(a)
	now := time.Now()
	cut := MachiningRun{ID: "cut", Quantity: 5, Started: now, Completed: &now}
	first := cut
	first.ID = "first"
	run := MachiningRun{ID: "received", Quantity: 5, Started: now, Completed: &now, ReceiptAt: &now}
	job := MachiningJob{ID: "received-order", Part: "TEST-BASE-220L", Order: "TEST-190", Project: "입고 확인 테스트", Purchase: "TEST-PO-190",
		Workflow: 2, Required: 5, Revision: 1, Cutting: []MachiningRun{cut}, MillingFirst: []MachiningRun{first}, Milling: []MachiningRun{run}}
	if err := a.commitAnnouncement(func(s *State) error {
		s.MachiningJobs = append(s.MachiningJobs, job)
		machiningCompletionNotice(s, &job, "milling2", run, now)
		s.TeamNotices[len(s.TeamNotices)-1].ReadBy = []string{""}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(a)
	cmd := exec.Command("node", "audit/browser-machining-cancel-v1.4.190.cjs", server.URL, owner.Name, owner.Value)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	err := cmd.Run()
	server.Close()
	if err != nil {
		t.Fatal(err)
	}
	saved := machiningFind(&a.state, job.ID)
	if len(saved.Milling) != 0 || len(saved.Corrections) != 0 || !a.state.TeamNotices[0].Withdrawn {
		t.Fatal("cancelled job or its completion notice remained active")
	}
}
