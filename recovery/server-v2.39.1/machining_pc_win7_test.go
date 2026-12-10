package main

import (
	"fmt"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"regexp"
	"testing"
)

// Uses the installed Win7 client and the regular Alpha handlers with synthetic
// data. The optional Wine probe runs in the same isolated desktop as the client.
func TestMachiningPCWin7Compatibility(t *testing.T) {
	wine, probe := os.Getenv("PC_WIN7_WINE"), os.Getenv("PC_WIN7_PROBE")
	if wine == "" || probe == "" {
		t.Skip("optional Windows 7 compatibility fixture")
	}
	a, _ := desktopConfirmFixture179(t)
	u := adminAccount(&a.state, "other179")
	u.Role, u.Menus = "purchasing", &AdminMenus{Machining: true}
	first := &a.state.TeamNotices[0]
	first.Order, first.Project, first.Worker, first.Purchase = "TEST-206", "가공 알림 호환 시험", "시험 작업자", "TEST-PO-206"
	second := *first
	second.ID, second.Part = a.state.next(), "TEST-BASE-420L"
	a.state.TeamNotices = append(a.state.TeamNotices, second)
	cookie := memberInspectorCookie(a, u.ID)
	session := a.sessions[hashToken(cookie.Value)]
	server := httptest.NewServer(a)
	defer server.Close()

	w := call(a, "POST", machiningPCSettings, url.Values{"action": {"pair"}, "csrf": {session.CSRF}}, cookie)
	code := regexp.MustCompile(`id="code" readonly value="[^"]+#([A-Za-z0-9_-]+)"`).FindStringSubmatch(w.Body.String())
	if w.Code != 200 || len(code) != 2 {
		t.Fatal("synthetic connection code unavailable", w.Code)
	}
	runProbe := func(args ...string) {
		t.Helper()
		cmd := exec.Command(wine, append([]string{probe}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("probe %s: %v\n%s", args[0], err, out)
		}
	}
	if os.Getenv("PC_WIN7_EXPECT_STATUS") == "1" {
		runProbe("pair", server.URL+"#"+token())
		runProbe("status", "새 연결 코드를 만들어 다시 시도해 주세요")
	}
	runProbe("pair", server.URL+"#"+code[1])
	runProbe("popup")
	runProbe("badge", "2")
	if os.Getenv("PC_WIN7_EXPECT_STATUS") == "1" {
		runProbe("status", "연결됨 · 안 읽음 2")
	}
	if target := os.Getenv("PC_WIN7_SCREENSHOT"); target != "" {
		if err := exec.Command("import", "-window", "root", target).Run(); err != nil {
			t.Fatal(err)
		}
	}
	if os.Getenv("PC_WIN7_BULK_READ") == "1" {
		runProbe("confirm-all")
		a.mu.Lock()
		defer a.mu.Unlock()
		for _, n := range a.state.TeamNotices {
			if !containsAccount(n.ReadBy, u.ID) || containsAccount(n.ReadBy, "") {
				t.Fatal("bulk confirmation did not preserve independent read status")
			}
		}
		runProbe("stop")
		fmt.Println("PASS: Windows alert client acknowledged both machining alerts and closed the badge and popup.")
		return
	}
	runProbe("confirm")
	runProbe("badge", "1")
	a.mu.Lock()
	read := append([]string(nil), a.state.TeamNotices[0].ReadBy...)
	secondRead := append([]string(nil), a.state.TeamNotices[1].ReadBy...)
	a.mu.Unlock()
	if !containsAccount(read, u.ID) || containsAccount(read, "") || containsAccount(secondRead, u.ID) {
		t.Fatal("confirmation did not preserve independent read status")
	}
	runProbe("stop")
	fmt.Println("PASS: Win7 compatibility client paired with Alpha and unread badge changed 2 → 1.")
}
