package main

import (
	"errors"
	"net/url"
	"strings"
	"testing"
)

func TestQuickMachining180(t *testing.T) {
	a := fixture(t)
	owner := adminCookie(a)
	machine := teamManager(t, a, "quick180", &AdminMenus{Machining: true})
	path := "/machining-admin/test-items"
	form := url.Values{"csrf": {"admin-csrf"}, "action": {"machining-notice"}}
	if w := call(a, "POST", path, form, owner); w.Code != 409 || len(a.state.TeamNotices) != 0 {
		t.Fatal("missing recipients", w.Code)
	}
	a.state.MachiningTestRecipients = []string{machine.AccountID}
	for i := 0; i < 50; i++ {
		a.state.MachiningJobs = append(a.state.MachiningJobs, MachiningJob{ID: fmtID(int64(i + 10)), Test: true})
	}
	before := string(jsonRaw(a.state.MachiningJobs))
	for i := 0; i < 2; i++ {
		w := call(a, "POST", path, form, owner)
		if w.Code != 303 {
			t.Fatal(w.Code, w.Body.String())
		}
	}
	if len(a.state.TeamNotices) != 2 || a.state.TeamNotices[0].ID == a.state.TeamNotices[1].ID {
		t.Fatal("repeat fresh notice")
	}
	for _, n := range a.state.TeamNotices {
		if !n.Test || n.Phase != "가공 2차" || n.Completed != 8 || n.Required != 8 || len(n.Recipients) != 1 || n.Recipients[0] != machine.AccountID || !strings.HasPrefix(n.Part, "TEST-") {
			t.Fatal("notice", n)
		}
	}
	if before != string(jsonRaw(a.state.MachiningJobs)) || a.desktopSnapshot().Unread != 0 {
		t.Fatal("work changed or owner fallback")
	}
	restored, err := newApp(a.dir)
	if err != nil || len(restored.state.TeamNotices) != 2 {
		t.Fatal("restart", err)
	}
	w := call(a, "GET", path, nil, owner)
	if strings.Contains(w.Body.String(), "가공 1차 완료 테스트") || strings.Contains(w.Body.String(), `name="length"`) || !strings.Contains(w.Body.String(), "바로 테스트하기") {
		t.Fatal("old steps still visible")
	}
}
func TestQuickMachiningFailure180(t *testing.T) {
	a := fixture(t)
	owner := adminCookie(a)
	a.state.MachiningTestRecipients = []string{""}
	a.directHook = func(phase, name string) error {
		if phase == "written" {
			return errors.New("synthetic failure")
		}
		return nil
	}
	f := url.Values{"csrf": {"admin-csrf"}, "action": {"machining-notice"}}
	if w := call(a, "POST", "/machining-admin/test-items", f, owner); w.Code != 409 || len(a.state.TeamNotices) != 0 {
		t.Fatal("failed send persisted")
	}
	a.directHook = nil
	if w := call(a, "POST", "/machining-admin/test-items", f, owner); w.Code != 303 || len(a.state.TeamNotices) != 1 {
		t.Fatal("retry")
	}
	f.Del("csrf")
	if w := call(a, "POST", "/machining-admin/test-items", f, owner); w.Code != 403 {
		t.Fatal("csrf")
	}
}
