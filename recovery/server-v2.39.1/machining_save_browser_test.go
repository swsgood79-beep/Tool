package main

import (
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestMachiningStartsWithoutUnrelatedPhotosBrowser(t *testing.T) {
	if os.Getenv("MACHINING_SAVE_BROWSER") != "1" {
		t.Skip("optional Chromium")
	}
	a := clientPhotoFixture(t)
	cookie, _ := machiningWorker(t, a, "machining_tester")
	job := MachiningJob{ID: token(), Order: "TEST-185", Part: "TEST-BASE-1965L", Project: "가상 가공 작업", Purchase: "TEST-PO-185", Required: 2, Revision: 1, Workflow: 2}
	if err := a.commitAnnouncement(func(s *State) error {
		s.MachiningJobs = append(s.MachiningJobs, job)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	photo := a.state.ClientNotes[0].Photos[0]
	imagePath := filepath.Join(a.dir, "project-photos", photo.ID+".dat")
	if err := os.Rename(imagePath, imagePath+".held"); err != nil {
		t.Fatal(err)
	}

	server := httptest.NewServer(a)
	cmd := exec.Command("node", "audit/browser-machining-save-v1.4.185.cjs", server.URL, cookie.Name, cookie.Value)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	err := cmd.Run()
	server.Close()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(imagePath+".held", imagePath); err != nil {
		t.Fatal(err)
	}
	reloaded, err := newApp(a.dir)
	if err != nil {
		t.Fatal(err)
	}
	saved := machiningFind(&reloaded.state, job.ID)
	if saved == nil || saved.Revision != 6 || len(saved.Milling) != 1 {
		t.Fatal("missing committed work after restart")
	}
	for _, runs := range [][]MachiningRun{saved.Cutting, saved.MillingFirst, saved.Milling} {
		if len(runs) != 1 || runs[0].Started.IsZero() || runs[0].StartedBy.ID != "machining_tester" {
			t.Fatal("missing stage start time or worker")
		}
	}
	if machiningDone(saved.Cutting) != 2 || machiningDone(saved.MillingFirst) != 2 || saved.Milling[0].Completed != nil {
		t.Fatal("unexpected stage completion after starting second milling")
	}
}
