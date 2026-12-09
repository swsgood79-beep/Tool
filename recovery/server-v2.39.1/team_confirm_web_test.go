package main

import (
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"testing"
	"time"
)

func TestTeamAlertConfirmationReturnsRetryWhenSaveBusy(t *testing.T) {
	a, event := desktopConfirmFixture179(t)
	cookie := adminCookie(a)
	form := url.Values{"csrf": {"admin-csrf"}, "id": {fmtID(event.ID)}}
	a.mu.Lock()
	start := time.Now()
	response := call(a, "POST", "/team-alerts", form, cookie)
	a.mu.Unlock()
	if response.Code != 503 || time.Since(start) > 4500*time.Millisecond || len(a.state.TeamNotices[0].ReadBy) != 0 {
		t.Fatal("busy confirmation did not return a retryable failure", response.Code)
	}
	if response := call(a, "POST", "/team-alerts", form, cookie); response.Code != 200 || !containsAccount(a.state.TeamNotices[0].ReadBy, "") {
		t.Fatal("retry did not record receipt", response.Code)
	}
}

func TestTeamAlertConfirmationFeedbackBrowser(t *testing.T) {
	if os.Getenv("ALERT199_BROWSER") != "1" {
		t.Skip("optional Chromium")
	}
	a, _ := desktopConfirmFixture179(t)
	a.state.TeamNotices[0].Order = "TEST-ORDER-199"
	a.state.TeamNotices[0].Project = "가공 알림 시험 프로젝트"
	a.state.MachiningJobs[0].Order = a.state.TeamNotices[0].Order
	a.state.MachiningJobs[0].Project = a.state.TeamNotices[0].Project
	a.state.MachiningJobs[0].Part = a.state.TeamNotices[0].Part
	cookie := adminCookie(a)
	server := httptest.NewServer(a)
	defer server.Close()
	cmd := exec.Command("node", "audit/browser-alert-feedback-v1.4.199.cjs", server.URL, cookie.Name, cookie.Value)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
}

func TestTeamHome198Browser(t *testing.T) {
	if os.Getenv("TEAM198_BROWSER") != "1" {
		t.Skip("optional Chromium")
	}
	a, _ := desktopConfirmFixture179(t)
	owner := adminCookie(a)
	a.state.OwnerName = "시험 관리자"
	teamManager(t, a, "production198", &AdminMenus{Production: true})
	member := memberInspectorCookie(a, "production198")
	server := httptest.NewServer(a)
	defer server.Close()
	cmd := exec.Command("node", "audit/browser-team-home-v1.4.198.cjs", server.URL, owner.Name, owner.Value, member.Value, a.state.Board)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
}
