package main

import (
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"testing"
	"time"
)

func TestAccountEditRoleAndDelete(t *testing.T) {
	a := accountFixture(t)
	owner := adminCookie(a)
	u := createAccount(t, a, owner, "edit-operator")
	id, passwordHash := u.ID, u.PasswordHash
	member, _ := accountLogin(t, a, u.Username, accountMemberPassword)
	actor := MachiningActor{ID: id, Name: u.Name}
	a.state.MachiningJobs = []MachiningJob{{ID: "role-history-test", Cutting: []MachiningRun{{ID: "kept", Started: time.Now(), StartedBy: actor}}}}
	a.state.NativeAdminLogins = []NativeAdminLogin{{ID: "old-login", AccountID: id}, {ID: "owner-login"}}
	a.state.NativeAdminPush = &NativeAdminPushConfig{Devices: []NativeAdminDevice{{ID: "old-device", AccountID: id}, {ID: "owner-device"}}}
	a.state.MachiningTestRecipients = []string{"", id}
	edit := url.Values{"action": {"edit"}, "id": {id}, "name": {"시험 작업자"}, "username": {"edit-operator"}, "role": {"worker"},
		"revision": {"1"}, "menu_revision": {"0"}}
	if w := accountManageCall(a, member, edit); w.Code != 403 {
		t.Fatal("non-owner can edit an account", w.Code)
	}
	if w := accountManageCall(a, owner, edit); w.Code != 303 {
		t.Fatal("role update failed", w.Code, w.Body.String())
	}
	updated := adminAccount(&a.state, id)
	if updated == nil || updated.Role != "worker" || updated.PasswordHash != passwordHash || !updated.Enabled || updated.Menus != nil {
		t.Fatal("wrong account after role update")
	}
	if len(a.state.NativeAdminLogins) != 1 || a.state.NativeAdminLogins[0].AccountID != "" ||
		len(a.state.NativeAdminPush.Devices) != 1 || a.state.NativeAdminPush.Devices[0].AccountID != "" {
		t.Fatal("role update did not disconnect only the affected account")
	}
	if w := call(a, "GET", "/inspection-requests", nil, member); w.Code != 303 {
		t.Fatal("prior administrator session still works", w.Code)
	}
	worker, login := accountLogin(t, a, updated.Username, accountMemberPassword)
	if login.Code != 303 || login.Header().Get("Location") != "/work/"+a.state.Board || worker == nil || worker.MaxAge >= 0 {
		t.Fatal("ordinary worker login issued admin credentials or used the wrong screen", login.Code)
	}
	del := url.Values{"action": {"delete"}, "id": {id}, "revision": {"2"}, "menu_revision": {"1"}}
	if w := accountManageCall(a, owner, del); w.Code != 200 || adminAccount(&a.state, id) == nil {
		t.Fatal("unconfirmed deletion succeeded", w.Code)
	}
	del.Set("confirm_delete", "1")
	del.Set("revision", "1")
	if w := accountManageCall(a, owner, del); w.Code != 200 || adminAccount(&a.state, id) == nil {
		t.Fatal("stale deletion succeeded", w.Code)
	}
	del.Set("revision", "2")
	if w := accountManageCall(a, owner, del); w.Code != 303 {
		t.Fatal("confirmed deletion failed", w.Code)
	}
	reloaded, err := newApp(a.dir)
	if err != nil {
		t.Fatal(err)
	}
	if adminAccount(&reloaded.state, id) != nil || containsAccount(reloaded.state.MachiningTestRecipients, id) {
		t.Fatal("deleted account or test recipient persisted")
	}
	if job := machiningFind(&reloaded.state, "role-history-test"); job == nil || job.Cutting[0].StartedBy != actor {
		t.Fatal("historical attribution changed when deleting the account")
	}
}

func TestAccountEditBrowser210(t *testing.T) {
	if os.Getenv("PC210_ACCOUNT_BROWSER") != "1" {
		t.Skip("optional Chromium")
	}
	a := accountFixture(t)
	owner := adminCookie(a)
	member := createAccount(t, a, owner, "synthetic-operator")
	member.Name, member.Enabled = "시험 계정", false
	srv := httptest.NewServer(a)
	defer srv.Close()
	cmd := exec.Command("node", "audit/browser-account-edit-v1.4.210.cjs", srv.URL, owner.Name, owner.Value)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
}
