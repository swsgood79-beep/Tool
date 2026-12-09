package main

import (
	"bytes"
	"net/url"
	"testing"
	"time"
)

func TestMachiningReceiptCancelPreservesWorkAndOtherReceipts(t *testing.T) {
	a := fixture(t)
	owner := adminCookie(a)
	worker, _ := machiningWorker(t, a, "receipt-cancel-worker")
	now := time.Now().Truncate(time.Second)
	operator := MachiningActor{Name: "시험 작업자"}
	first := MachiningRun{ID: "received-2", Quantity: 2, Started: now, Completed: &now, CompletedBy: &operator, ReceiptAt: &now, ReceiptBy: &operator}
	second := first
	second.ID, second.Quantity = "received-3", 3
	stage := MachiningRun{ID: "earlier-stage", Quantity: 5, Started: now, Completed: &now, CompletedBy: &operator}
	job := MachiningJob{ID: "receipt-cancel-work", Part: "TEST-BASE-320L", Required: 5, Revision: 3,
		Workflow: 2, Cutting: []MachiningRun{stage}, MillingFirst: []MachiningRun{stage}, Milling: []MachiningRun{first, second},
		Sources: []MachiningSource{{Quantity: 3}}, ReportOutstanding: 3, SourceChanged: true}
	if err := a.commitAnnouncement(func(s *State) error {
		s.MachiningJobs = append(s.MachiningJobs, job)
		machiningCompletionNotice(s, &job, "milling2", second, now)
		s.TeamNotices[0].ReadBy = []string{""}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	notices := jsonRaw(a.state.TeamNotices)
	form := url.Values{"id": {job.ID}, "action": {"receipt-cancel"}, "run": {second.ID}, "revision": {"3"}}
	post := func(want int) {
		t.Helper()
		if response := nativeCall(a, owner, "/machining-admin/action", form); response.Code != want {
			t.Fatalf("got %d, want %d: %s", response.Code, want, response.Body)
		}
	}
	if response := nativeCall(a, worker, "/machining-admin/action", form); response.Code != 403 {
		t.Fatal("worker can undo an ERP receipt", response.Code)
	}
	form.Set("revision", "2")
	post(409)
	form.Set("revision", "3")
	post(200)
	form.Set("revision", "4")
	post(409)

	reloaded, err := newApp(a.dir)
	if err != nil {
		t.Fatal(err)
	}
	want := job
	want.Revision, want.SourceChanged = 4, false
	want.Milling = []MachiningRun{first, second}
	want.Milling[1].ReceiptAt, want.Milling[1].ReceiptBy = nil, nil
	if got := machiningFind(&reloaded.state, job.ID); !bytes.Equal(jsonRaw(got), jsonRaw(want)) {
		t.Fatal("receipt cancellation modified other job data or failed to persist")
	}
	if !bytes.Equal(notices, jsonRaw(reloaded.state.TeamNotices)) || machiningUnreceived(&reloaded.state) != second.Quantity {
		t.Fatal("receipt cancellation changed completion notices or did not reopen the receipt queue")
	}
	form.Set("action", "receipt")
	post(200)
	if got := machiningFind(&a.state, job.ID); got.Milling[1].ReceiptAt == nil || got.Milling[0].ReceiptAt == nil {
		t.Fatal("receipt could not be reconfirmed")
	}
}
