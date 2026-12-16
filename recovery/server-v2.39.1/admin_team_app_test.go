package main

import (
	"net/http/httptest"
	"os"
	"os/exec"
	"testing"
)

func TestAdminTeamAppBrowser247(t *testing.T) {
	if os.Getenv("ALPHA247_BROWSER") != "1" {
		t.Skip("optional administrator WebView browser check")
	}
	a := accountFixture(t)
	a.state.Integration.MobileEnabled = true
	owner := adminCookie(a)
	u := createAccount(t, a, owner, "teamcheck")
	u.Menus = &AdminMenus{Production: true}
	member, _ := accountLogin(t, a, "teamcheck", accountMemberPassword)
	if member == nil {
		t.Fatal("test login failed")
	}
	srv := httptest.NewServer(a)
	defer srv.Close()
	cmd := exec.Command("node", "audit/browser-admin-teams-v1.4.247.cjs", srv.URL, owner.Name, owner.Value, member.Value, a.state.Board)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
}
