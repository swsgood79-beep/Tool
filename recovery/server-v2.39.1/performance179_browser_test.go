package main

import (
	"golang.org/x/crypto/bcrypt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"testing"
)

func TestDesktopAlert179Browser(t *testing.T) {
	if os.Getenv("ALERT179_BROWSER") != "1" {
		t.Skip("optional native handoff Chromium")
	}
	a, e := desktopConfirmFixture179(t)
	if err := a.commitAnnouncement(func(s *State) error {
		n := s.TeamNotices[0]
		n.ID = s.next()
		n.ReadBy = nil
		s.TeamNotices = append(s.TeamNotices, n)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	second := teamNoticeDesktop(a.state.TeamNotices[1])
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/__synthetic-native-confirm" && r.Method == "POST" {
			if err := a.confirmDesktopTeamNotice(second); err != nil {
				http.Error(w, err.Error(), 500)
				return
			}
			jsonReply(w, map[string]any{"ok": true})
			return
		}

		a.ServeHTTP(w, r)
	}))
	defer srv.Close()
	a.localURL = srv.URL
	// bcrypt enables the same one-use handoff as the Windows desktop.
	hash, _ := bcrypt.GenerateFromPassword([]byte("synthetic-native-password"), bcrypt.MinCost)
	a.state.PasswordHash = string(hash)
	cfg := map[string]any{"url": a.nativeAdminURL(e.Target), "id": e.ID}
	cmd := exec.Command("node", "audit/browser-alert-confirm-v1.4.179.cjs", srv.URL, string(jsonRaw(cfg)))
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	for _, n := range a.state.TeamNotices {
		if !containsAccount(n.ReadBy, "") {
			t.Fatal("owner ack missing")
		}
	}
	if a.desktopSnapshot().Unread != 0 {
		t.Fatal("native count")
	}
}
