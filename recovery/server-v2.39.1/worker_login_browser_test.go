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
	cmd := exec.Command("node", "audit/browser-worker-login-v1.4.184.cjs", srv.URL, a.state.Board, accountMemberPassword)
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
