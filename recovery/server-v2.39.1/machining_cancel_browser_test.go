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
	run.ReceiptBy = &MachiningActor{Name: "입고 담당자"}
	job := MachiningJob{ID: "received-order", Part: "TEST-BASE-220L", Order: "TEST-190", Project: "입고 확인 테스트", Purchase: "TEST-PO-190",
		Workflow: 2, Required: 5, Revision: 1, Cutting: []MachiningRun{cut}, MillingFirst: []MachiningRun{first}, Milling: []MachiningRun{run}}
	bulk := job
	bulk.ID, bulk.Order, bulk.Purchase = "bulk-received", "TEST-190-ALL", "TEST-PO-190-ALL"
	part, rest := run, run
	part.ID, part.Quantity = "received-part", 2
	rest.ID, rest.Quantity = "received-rest", 3
	rest.ReceiptBy = nil
	bulk.Milling = []MachiningRun{part, rest}
	other := job
	other.ID, other.Order, other.Purchase = "other-received", "TEST-190-OTHER", "TEST-PO-190-OTHER"
	if err := a.commitAnnouncement(func(s *State) error {
		s.MachiningJobs = append(s.MachiningJobs, job, bulk, other)
		for _, entry := range []MachiningJob{job, bulk, other} {
			for _, finalRun := range entry.Milling {
				machiningCompletionNotice(s, &entry, "milling2", finalRun, now)
				s.TeamNotices[len(s.TeamNotices)-1].ReadBy = []string{""}
			}
		}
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
	reloaded, err := newApp(a.dir)
	if err != nil {
		t.Fatal(err)
	}
	reset := machiningFind(&reloaded.state, bulk.ID)
	if len(reset.Cutting)+len(reset.MillingFirst)+len(reset.Milling)+len(reset.Corrections) != 0 || reset.Required != 5 {
		t.Fatal("all-stage cancellation did not persist")
	}
	untouched := machiningFind(&reloaded.state, other.ID)
	if len(untouched.Milling) != 1 || untouched.Milling[0].ReceiptAt == nil || untouched.Revision != 1 {
		t.Fatal("other order's same part was modified")
	}
	for _, notice := range reloaded.state.TeamNotices {
		if notice.Withdrawn != (notice.JobID != other.ID) {
			t.Fatal("completion notice withdrawn for the wrong order")
		}
	}

}
