package main

import (
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestPurchasingMachiningGrantPreservesPurchaseCalls(t *testing.T) {
	a := accountFixture(t)
	owner := adminCookie(a)
	u, buyer := purchaseAccount(t, a, owner, "buyer-machining")
	id := u.ID
	buyerSession := a.sessions[hashToken(buyer.Value)]
	ownerSession := a.sessions[hashToken(owner.Value)]
	if w := call(a, "GET", "/machining-admin", nil, buyer); w.Code != 403 {
		t.Fatal("machining access before grant", w.Code)
	}
	if w := purchaseSend(a, a.state.Projects[0].ID, "시험 작업자", token()); w.Code != 200 {
		t.Fatal("could not create purchase call", w.Code)
	}
	purchaseID := a.state.PurchasingCalls[0].ID
	form := url.Values{"action": {"menus"}, "id": {id}, "revision": {"1"}, "menu_revision": {"0"},
		"menu_machining": {"1"}, "menu_production": {"1"}, "menu_purchasing": {"1"}}
	form.Set("csrf", buyerSession.CSRF)
	if w := call(a, "POST", "/admin-accounts", form, buyer); w.Code != 403 {
		t.Fatal("buyer could self-grant", w.Code)
	}
	form.Set("csrf", ownerSession.CSRF)
	if w := call(a, "POST", "/admin-accounts", form, owner); w.Code != 303 {
		t.Fatal("grant failed", w.Code, w.Body.String())
	}
	if u = purchasingRecipient(&a.state); u == nil || u.ID != id || u.Revision != buyerSession.AccountRevision ||
		adminMenus(&a.state, buyerSession) != (AdminMenus{Machining: true}) {
		t.Fatal("grant altered purchasing recipient, login or unrelated rights")
	}
	for _, path := range []string{"/purchasing", "/purchasing/status", "/machining-admin", "/machining/status", "/machining-admin/history.csv", machiningPCSettings, "/team-alerts"} {
		if w := call(a, "GET", path, nil, buyer); w.Code != 200 {
			t.Fatal(path, w.Code, w.Body.String())
		}
	}
	for _, path := range []string{"/admin-accounts", "/purchasing-settings", "/machining-admin/erp-settings", "/inspection-requests", "/purchasing-admin", "/work/" + a.state.Board} {
		if w := call(a, "GET", path, nil, buyer); w.Code != 403 {
			t.Fatal("grant exposed unrelated route", path, w.Code)
		}
	}
	now := time.Now()
	run := MachiningRun{ID: token(), Quantity: 1, Started: now, Completed: &now}
	job := MachiningJob{ID: token(), Part: "TEST-BASE-420L", Purchase: "TEST-PO-206", Required: 1, Revision: 1, Workflow: 2, Milling: []MachiningRun{run}}
	a.state.MachiningJobs = append(a.state.MachiningJobs, job)
	machiningCompletionNotice(&a.state, &job, "milling2", run, now)
	notice := a.state.TeamNotices[0]
	if !teamNoticeVisible(&a.state, notice, buyerSession) {
		t.Fatal("buyer did not receive newly generated machining completion")
	}
	if _, err := validateTestRecipients(&a.state, []string{id}, "machining"); err != nil {
		t.Fatal(err)
	}
	if _, err := validateTestRecipients(&a.state, []string{id}, "assembly"); err == nil {
		t.Fatal("buyer could receive assembly test")
	}
	if os.Getenv("PC206_BROWSER") == "1" {
		server := httptest.NewServer(a)
		defer server.Close()
		cmd := exec.Command("node", "audit/browser-purchasing-machining-v1.4.206.cjs", server.URL, buyer.Name, buyer.Value)
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		if err := cmd.Run(); err != nil {
			t.Fatal(err)
		}
	}
	if w := call(a, "GET", "/team-alerts", nil, buyer); w.Code != 200 || !strings.Contains(w.Body.String(), job.Part) {
		t.Fatal("browser notice missing", w.Code)
	}
	if w := nativeCall(a, buyer, "/team-alerts", url.Values{"id": {fmtID(notice.ID)}}); w.Code != 200 ||
		!containsAccount(a.state.TeamNotices[0].ReadBy, id) || containsAccount(a.state.TeamNotices[0].ReadBy, "") {
		t.Fatal("machining notice was not acknowledged per account", w.Code)
	}
	if w := nativeCall(a, buyer, "/machining-admin/action", url.Values{"id": {job.ID}, "action": {"receipt"}, "run": {run.ID}, "revision": {"1"}}); w.Code != 200 {
		t.Fatal("machining receipt management failed", w.Code)
	}
	if w := purchaseFinish(a, buyer, purchaseID); w.Code != 200 || a.state.PurchasingCalls[0].CompletedAt == nil {
		t.Fatal("purchase call could not be completed after grant", w.Code)
	}
	form.Del("menu_machining")
	form.Set("menu_revision", "1")
	if w := call(a, "POST", "/admin-accounts", form, owner); w.Code != 303 {
		t.Fatal("revoke failed", w.Code)
	}
	if call(a, "GET", "/machining-admin", nil, buyer).Code != 403 || call(a, "GET", "/purchasing", nil, buyer).Code != 200 {
		t.Fatal("revocation did not isolate machining from purchasing")
	}
}
