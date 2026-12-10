package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"reflect"
	"testing"
)

func TestMachiningReceiptClearsSharedAlerts(t *testing.T) {
	a, event := desktopConfirmFixture179(t)
	owner := adminCookie(a)
	manager := memberInspectorCookie(a, "other179")
	var secondID int64
	if err := a.commitAnnouncement(func(s *State) error {
		job := &s.MachiningJobs[0]
		run := job.Milling[0]
		run.ID = "second-run"
		job.Milling = append(job.Milling, run)
		job.Required = 16
		machiningCompletionNotice(s, job, "milling2", run, *run.Completed)
		secondID = s.TeamNotices[1].ID
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	assertUnread := func(app *App, account *http.Cookie, want ...int64) {
		t.Helper()
		response := call(app, "GET", "/team-alerts", nil, account)
		var result struct{ Notices []TeamNotice }
		if response.Code != 200 || json.Unmarshal(response.Body.Bytes(), &result) != nil {
			t.Fatalf("could not list alerts: %d %s", response.Code, response.Body)
		}
		var ids []int64
		for _, notice := range result.Notices {
			ids = append(ids, notice.ID)
		}
		if !reflect.DeepEqual(ids, want) {
			t.Fatalf("unread IDs: got %v, want %v", ids, want)
		}
	}

	if response := nativeCall(a, owner, "/team-alerts", url.Values{"id": {fmtID(event.ID)}}); response.Code != 200 {
		t.Fatal("alert acknowledgement failed", response.Code)
	}
	assertUnread(a, owner, secondID)
	assertUnread(a, manager, event.ID, secondID)

	action := url.Values{"id": {event.Machining.JobID}, "run": {event.Machining.RunID}, "revision": {"0"}, "action": {"receipt"}}
	if response := nativeCall(a, owner, "/machining-admin/action", action); response.Code != 200 {
		t.Fatal("ERP receipt confirmation failed", response.Code, response.Body.String())
	}
	assertUnread(a, manager, secondID)

	restarted, err := newApp(a.dir)
	if err != nil {
		t.Fatal(err)
	}
	manager = memberInspectorCookie(restarted, "other179")
	assertUnread(restarted, manager, secondID)
	if len(restarted.state.TeamNotices) != 2 || containsAccount(restarted.state.TeamNotices[0].ReadBy, "other179") {
		t.Fatal("suppressing a received alert changed its history")
	}

	owner = adminCookie(restarted)
	action.Set("revision", "1")
	action.Set("action", "receipt-cancel")
	if response := nativeCall(restarted, owner, "/machining-admin/action", action); response.Code != 200 {
		t.Fatal("ERP receipt cancellation failed", response.Code, response.Body.String())
	}
	assertUnread(restarted, owner, secondID)
	assertUnread(restarted, manager, event.ID, secondID)
}

func TestMachiningReceiptClosesOtherBrowserAlert(t *testing.T) {
	if os.Getenv("RECEIPT223_BROWSER") != "1" {
		t.Skip("optional Chromium")
	}
	a, _ := desktopConfirmFixture179(t)
	a.state.MachiningJobs[0].Part = a.state.TeamNotices[0].Part
	owner := adminCookie(a)
	manager := memberInspectorCookie(a, "other179")
	server := httptest.NewServer(a)
	defer server.Close()
	cmd := exec.Command("node", "audit/browser-shared-receipt-alert-v1.4.223.cjs",
		server.URL, owner.Name, owner.Value, manager.Name, manager.Value)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
}
