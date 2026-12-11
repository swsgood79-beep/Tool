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

func TestReceiptWindowReuseBrowser(t *testing.T) {
	if os.Getenv("RECEIPT_WINDOW_BROWSER") != "1" {
		t.Skip("optional Chromium")
	}
	a, _ := desktopConfirmFixture179(t)
	if err := a.commitAnnouncement(func(s *State) error {
		for _, order := range []string{"두 번째 알림", "세 번째 알림"} {
			n := s.TeamNotices[0]
			n.ID, n.Order = s.next(), order
			s.TeamNotices = append(s.TeamNotices, n)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	cookie := adminCookie(a)
	server := httptest.NewServer(a)
	defer server.Close()
	cmd := exec.Command("node", "audit/browser-receipt-window-v1.4.238.cjs", server.URL, cookie.Name, cookie.Value)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
}

func TestTeamAlertConfirmationFeedbackBrowser(t *testing.T) {
	if os.Getenv("ALERT200_BROWSER") != "1" {
		t.Skip("optional Chromium")
	}
	a, _ := desktopConfirmFixture179(t)
	a.state.TeamNotices[0].Order = "TEST-ORDER-199"
	a.state.TeamNotices[0].Project = "가공 알림 시험 프로젝트"
	a.state.MachiningJobs[0].Order = a.state.TeamNotices[0].Order
	a.state.MachiningJobs[0].Project = a.state.TeamNotices[0].Project
	a.state.MachiningJobs[0].Part = a.state.TeamNotices[0].Part
	batched := a.state.MachiningJobs[0]
	batched.ID = "synthetic-receipt-batches"
	batched.Order = "TEST-ORDER-BATCHES"
	batched.Project = "분할 가공 확인 시험"
	batched.Part = "TEST-BASE-450L"
	batched.Required = 5
	first, second := batched.Milling[0], batched.Milling[0]
	first.ID, first.Quantity = "test-first-batch", 2
	second.ID, second.Quantity = "test-second-batch", 3
	batched.Workflow = 2
	batched.Milling = []MachiningRun{first, second}
	finishedBy := &MachiningActor{Name: "시험 가공 작업자"}
	batched.Milling[0].CompletedBy, batched.Milling[1].CompletedBy = finishedBy, finishedBy
	phase := first
	phase.Quantity, phase.CompletedBy = 5, finishedBy
	batched.Cutting = []MachiningRun{phase}
	batched.MillingFirst = []MachiningRun{phase}
	batched.Corrections = []MachiningCorrection{{Action: "stage-cancel", Phase: "cutting", Reason: "이전 취소 이력 시험"}}
	running := batched
	running.ID, running.Part = "synthetic-running", "TEST-BASE-520L"
	running.Cutting = []MachiningRun{{ID: "active-cut", Quantity: 5, Started: first.Started}}
	running.MillingFirst, running.Milling = nil, nil
	a.state.OwnerName = "시험 입고 관리자"
	a.state.MachiningJobs = append(a.state.MachiningJobs, batched, running)
	cookie := adminCookie(a)
	server := httptest.NewServer(a)
	defer server.Close()
	cmd := exec.Command("node", "audit/browser-alert-feedback-v1.4.209.cjs", server.URL, cookie.Name, cookie.Value)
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
	quiet := memberInspectorCookie(a, "other179")
	server := httptest.NewServer(a)
	defer server.Close()
	cmd := exec.Command("node", "audit/browser-team-home-v1.4.198.cjs", server.URL, owner.Name, owner.Value, member.Value, a.state.Board, quiet.Value)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
}

func TestMachiningWorkerAlerts203(t *testing.T) {
	a, _ := desktopConfirmFixture179(t)
	a.teamNativeDesktop = true
	adminAccount(&a.state, "other179").Menus = &AdminMenus{Machining: true}
	recipient := memberInspectorCookie(a, "other179")
	teamManager(t, a, "production203", &AdminMenus{Production: true})
	production := memberInspectorCookie(a, "production203")
	a.state.TeamNotices[0].Order = "TEST-ORDER-203"
	a.state.TeamNotices[0].Project = "브라우저 알림 시험"
	a.state.MachiningJobs[0].Part = a.state.TeamNotices[0].Part
	path := "/work/" + a.state.Board
	const marker = `id="team-admin-config"`
	for _, page := range []struct {
		body string
		want bool
	}{
		{call(a, "GET", path, nil).Body.String(), false},
		{call(a, "GET", path, nil, production).Body.String(), false},
		{call(a, "GET", path, nil, recipient).Body.String(), true},
	} {
		if strings.Contains(page.body, marker) != page.want {
			t.Fatal("wrong worker-page alert permissions")
		}
	}
	if os.Getenv("ALERT203_BROWSER") != "1" {
		return
	}
	server := httptest.NewServer(a)
	defer server.Close()
	cmd := exec.Command("node", "audit/browser-worker-alert-v1.4.203.cjs", server.URL, path, recipient.Name, recipient.Value)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	readBy := a.state.TeamNotices[0].ReadBy
	if !containsAccount(readBy, "other179") || containsAccount(readBy, "") {
		t.Fatal("worker view acknowledgement must affect only the signed-in manager")
	}
}

func TestMachiningAlertsPCOnlyBrowser214(t *testing.T) {
	if os.Getenv("ALERT214_BROWSER") != "1" {
		t.Skip("optional Chromium")
	}
	a, _ := desktopConfirmFixture179(t)
	a.state.TeamNotices[0].Order = "TEST-214"
	a.state.TeamNotices[0].Project = "가공 알림 수신 시험"
	owner := adminCookie(a)
	server := httptest.NewServer(a)
	defer server.Close()
	cmd := exec.Command("node", "audit/browser-machining-pc-only-v1.4.214.cjs", server.URL, owner.Name, owner.Value)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
}
