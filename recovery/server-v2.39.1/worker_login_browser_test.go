package main

import (
	"net/http/httptest"
	"os"
	"os/exec"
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
