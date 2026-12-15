package main

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func TestMachiningUrgentRowOnly(t *testing.T) {
	a := fixture(t)
	manager := adminCookie(a)
	worker, session := machiningWorker(t, a, "operator-a")
	other, _ := machiningWorker(t, a, "operator-b")
	a.state.MachiningJobs = []MachiningJob{
		{ID: "one", Part: "PART-A", Purchase: "PO-1", Order: "SO", Required: 2, Workflow: 2, Revision: 1},
		{ID: "two", Part: "PART-A", Purchase: "PO-2", Order: "SO", Required: 2, Workflow: 2, Revision: 1},
	}
	const path = "/machining-admin/urgent"
	change := func(c *http.Cookie, csrf, action string, expected int) {
		t.Helper()
		w := call(a, "POST", path, url.Values{"csrf": {csrf}, "job": {"two"}, "action": {action}}, c)
		if w.Code != expected {
			t.Fatalf("%s: expected %d, got %d %s", action, expected, w.Code, w.Body)
		}
	}
	change(worker, session.CSRF, "mark", 403)
	change(manager, "wrong", "mark", 403)
	change(manager, "admin-csrf", "assign", 409)
	change(manager, "admin-csrf", "mark", 200)
	change(manager, "admin-csrf", "mark", 200)
	if len(a.state.TeamNotices) != 0 || a.state.MachiningJobs[0].Urgent || !a.state.MachiningJobs[1].Urgent || a.state.MachiningJobs[1].Revision != 1 {
		t.Fatal("marker must only affect one job without a notice or change to the work revision")
	}
	for _, account := range []*http.Cookie{worker, other, manager} {
		w := call(a, "GET", "/machining/status", nil, account)
		if w.Code != 200 || strings.Count(w.Body.String(), `"Urgent":true`) != 1 || strings.Contains(w.Body.String(), "urgent_") {
			t.Fatal("expected one shared marker and no inbox", w.Body)
		}
	}
	loaded, err := newApp(a.dir)
	if err != nil || !machiningFind(&loaded.state, "two").Urgent {
		t.Fatal("marker missing after restart", err)
	}
	change(manager, "admin-csrf", "clear", 200)
	if a.state.MachiningJobs[1].Urgent || len(a.state.TeamNotices) != 0 {
		t.Fatal("manual unmark failed")
	}
	change(manager, "admin-csrf", "mark", 200)
	for _, phase := range []string{"cutting", "milling1", "milling2", "milling2"} {
		j := machiningFind(&a.state, "two")
		quantity := 2
		if phase == "milling2" {
			quantity = 1
		}
		if err := a.actMachining(session, j.ID, phase, "start", "", j.Revision, quantity); err != nil {
			t.Fatal(err)
		}
		j = machiningFind(&a.state, "two")
		runs := map[string][]MachiningRun{"cutting": j.Cutting, "milling1": j.MillingFirst, "milling2": j.Milling}
		if err := a.actMachining(session, j.ID, phase, "complete", machiningActive(runs[phase]).ID, j.Revision, quantity); err != nil {
			t.Fatal(err)
		}
		j = machiningFind(&a.state, "two")
		if j.Urgent != (machiningDone(j.Milling) < j.Required) {
			t.Fatal("expected label until full second milling completion", phase)
		}
	}
	change(manager, "admin-csrf", "mark", 409)
}
