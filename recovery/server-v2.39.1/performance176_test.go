package main

import (
	"fmt"
	"os"
	"testing"
	"time"
)

func TestPerformanceSample176(t *testing.T) {
	if os.Getenv("PERF176") != "1" {
		t.Skip("synthetic timing")
	}
	a := fixture(t)
	now := time.Now()
	if e := a.commitAnnouncement(func(s *State) error {
		for i := 0; i < 1200; i++ {
			s.MachiningJobs = append(s.MachiningJobs, MachiningJob{ID: fmt.Sprintf("perf-job-%d", i), Purchase: fmt.Sprintf("TEST-PO-%d", i), Order: fmt.Sprintf("TEST-ORDER-%d", i), Project: "성능 시험 프로젝트", Part: "TEST-BASE-1965L-V3", Required: 8, Revision: 1, Workflow: 2})
		}
		for i := 0; i < 1200; i++ {
			s.Events = append(s.Events, Event{ID: s.next(), ProjectID: s.Projects[0].ID, Revision: 1, Worker: "시험 작업자", Inspection: "shipping", Order: "TEST-001", Project: "성능 시험 프로젝트", Completed: &now, RequestedAt: &now})
		}
		return nil
	}); e != nil {
		t.Fatal(e)
	}
	for _, kind := range []string{"machining-state", "inspection-with-xlsx"} {
		var sum time.Duration
		for i := 0; i < 3; i++ {
			start := time.Now()
			var e error
			if kind == "machining-state" {
				e = a.commitAnnouncement(func(s *State) error { s.MachiningJobs[0].Revision++; return nil })
			} else {
				e = a.transaction(func(s *State) error { s.Projects[0].Revision++; return nil })
			}
			if e != nil {
				t.Fatal(e)
			}
			sum += time.Since(start)
		}
		t.Logf("synthetic1200jobs1200events %s average=%s", kind, sum/3)
	}
}
