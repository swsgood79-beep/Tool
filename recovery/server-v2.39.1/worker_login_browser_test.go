package main

import (
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestWorkerHeaderLoginBrowser(t *testing.T) {
	if os.Getenv("WORKER_LOGIN_BROWSER") != "1" {
		t.Skip("optional Chromium")
	}
	a := fixture(t)
	hash, err := bcrypt.GenerateFromPassword([]byte(accountMemberPassword), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	a.state.PasswordHash = string(hash)
	for _, role := range []string{"purchasing", "machining", "admin"} {
		a.state.AdminAccounts = append(a.state.AdminAccounts, AdminAccount{
			ID: role, Username: "qa_" + role, Name: "시험 " + role, Role: role,
			Enabled: true, PasswordHash: string(hash), Revision: 1, Menus: &AdminMenus{Machining: true},
		})
	}
	srv := httptest.NewServer(a)
	defer srv.Close()
	cmd := exec.Command("node", "audit/browser-worker-login-v1.4.202.cjs", srv.URL, a.state.Board, accountMemberPassword)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err = cmd.Run(); err != nil {
		t.Fatal(err)
	}
}

func TestWorkerLoginEntryRespectsRemoteAccess(t *testing.T) {
	a := fixture(t)
	a.state.Integration.Connection.PublicURL = "https://worker-login.test"
	local := call(a, "GET", "/work/"+a.state.Board, nil)
	if local.Code != 200 || !strings.Contains(local.Body.String(), `worker-login-button" href="/login"`) {
		t.Fatal("login entry absent on local PC")
	}
	for _, enabled := range []bool{false, true} {
		a.state.Integration.MobileEnabled = enabled
		request := httptest.NewRequest("GET", "https://worker-login.test/work/"+a.state.Board, nil)
		response := httptest.NewRecorder()
		a.ServeHTTP(response, request)
		button := strings.Contains(response.Body.String(), `worker-login-button" href="/login"`)
		if response.Code != 200 || button != enabled {
			t.Fatalf("remote login entry must follow the mobile access switch (enabled=%t, status=%d)", enabled, response.Code)
		}
	}
}

func TestWorkerMachiningShortcut199(t *testing.T) {
	a := fixture(t)
	teamManager(t, a, "shortcut-allowed", &AdminMenus{Machining: true})
	teamManager(t, a, "shortcut-denied", &AdminMenus{Production: true})
	allowed := memberInspectorCookie(a, "shortcut-allowed")
	denied := memberInspectorCookie(a, "shortcut-denied")
	path := "/work/" + a.state.Board
	const shortcut = `class="worker-login-button worker-machining-admin-button" href="/machining-admin"`
	guest := call(a, "GET", path, nil)
	manager := call(a, "GET", path, nil, allowed)
	other := call(a, "GET", path, nil, denied)
	if guest.Code != 200 || manager.Code != 200 || other.Code != 200 ||
		strings.Contains(guest.Body.String(), shortcut) ||
		!strings.Contains(manager.Body.String(), shortcut) || strings.Contains(other.Body.String(), shortcut) {
		t.Fatal("machining shortcut should only appear for a permitted manager")
	}
	if w := call(a, "GET", "/machining-admin", nil, denied); w.Code != 403 {
		t.Fatal("management permissions changed")
	}
	if w := call(a, "GET", "/", nil, allowed); w.Code != 303 || w.Header().Get("Location") != path {
		t.Fatal("machining-only manager did not land on the public worker screen")
	}
	const workerLink = `class="button quiet" href="`
	limited := call(a, "GET", "/machining-admin", nil, allowed)
	owner := call(a, "GET", "/machining-admin", nil, adminCookie(a))
	if limited.Code != 200 || !strings.Contains(limited.Body.String(), workerLink+path+`">작업자 화면</a>`) ||
		strings.Contains(limited.Body.String(), `href="/">관리자 화면</a>`) {
		t.Fatal("machining-only manager must see a worker link in place of the admin link")
	}
	if owner.Code != 200 || strings.Contains(owner.Body.String(), workerLink+path+`">작업자 화면</a>`) ||
		!strings.Contains(owner.Body.String(), `href="/">관리자 화면</a>`) {
		t.Fatal("owner navigation changed")
	}
	if w := call(a, "GET", "/team-menu", nil, allowed); w.Code != 200 ||
		!strings.Contains(w.Body.String(), `href="`+path+`">작업자 화면</a>`) {
		t.Fatal("team menu missing worker shortcut")
	}
	if os.Getenv("WORKER199_BROWSER") != "1" {
		return
	}
	srv := httptest.NewServer(a)
	defer srv.Close()
	cmd := exec.Command("node", "audit/browser-worker-machining-v1.4.199.cjs", srv.URL, path, allowed.Name, allowed.Value, denied.Value)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
}
