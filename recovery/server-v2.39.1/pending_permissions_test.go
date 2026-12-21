package main

import (
	"net/url"
	"strings"
	"testing"
)

func TestPendingAccountToggle(t *testing.T) {
	a := accountFixture(t)
	a.erpDBProbe = pendingFixture
	owner := adminCookie(a)
	teamManager(t, a, "legacy", nil)
	member := memberInspectorCookie(a, "legacy")
	id := createAccount(t, a, owner, "newinspector").ID
	newcomer := memberInspectorCookie(a, id)
	if w := call(a, "GET", "/pending-orders", nil, newcomer); w.Code != 403 {
		t.Fatal("new inspector automatically granted", w.Code)
	}
	page := call(a, "GET", "/admin-accounts", nil, owner).Body.String()
	if strings.Count(page, `name="menu_pending"`) != 2 || strings.Count(page, `name="menu_pending" value="1" checked`) != 1 {
		t.Fatal("wrong initial checkbox defaults")
	}
	check := func(allow bool) {
		t.Helper()
		for _, path := range []string{"/pending-orders", "/pending-orders/data", "/pending-orders/vendors"} {
			w := call(a, "GET", path, nil, member)
			if (allow && w.Code != 200) || (!allow && w.Code != 403) {
				t.Fatalf("grant=%v %s %d", allow, path, w.Code)
			}
		}
		if w := call(a, "GET", "/team-menu", nil, member); w.Code != 200 || strings.Contains(w.Body.String(), `href="/pending-orders"`) != allow {
			t.Fatal("menu", allow)
		}
		if w := call(a, "GET", "/team-alerts", nil, member); w.Code != 200 || !strings.Contains(w.Body.String(), `"pending":`+fmtBool(allow)) {
			t.Fatal("poll", allow)
		}
		if w := call(a, "GET", "/pending-orders/data", nil, owner); w.Code != 200 {
			t.Fatal("owner lost access")
		}
	}
	check(true)
	v := url.Values{"action": {"menus"}, "id": {"legacy"}, "revision": {"1"}, "menu_revision": {"0"}, "menu_production": {"1"}, "menu_pending_present": {"1"}}
	if w := accountManageCall(a, owner, v); w.Code != 303 {
		t.Fatal("revoke", w.Code)
	}
	check(false)
	v.Set("menu_pending", "1")
	accountManageCall(a, owner, v)
	check(false)
	fresh, err := newApp(a.dir)
	if err != nil {
		t.Fatal(err)
	}
	if pendingMenu(&fresh.state, Session{AccountID: "legacy"}) || pendingMenu(&fresh.state, Session{AccountID: id}) {
		t.Fatal("grant changed across restart")
	}
	v.Set("menu_revision", "1")
	if w := accountManageCall(a, member, v); w.Code != 403 {
		t.Fatal("self grant", w.Code)
	}
	check(false)
	v.Del("menu_pending")
	v.Del("menu_pending_present")
	if w := accountManageCall(a, owner, v); w.Code != 303 {
		t.Fatal("older form", w.Code)
	}
	check(false)
	v.Set("menu_revision", "2")
	v.Set("menu_pending_present", "1")
	v.Set("menu_pending", "1")
	if w := accountManageCall(a, owner, v); w.Code != 303 {
		t.Fatal("restore", w.Code)
	}
	check(true)
	if pendingMenu(&a.state, Session{AccountID: "legacy", MachiningDeviceID: "test"}) {
		t.Fatal("machine grant")
	}
}
