package main

import (
	"fmt"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestTeamHome260(t *testing.T) {
	a := fixture(t)
	owner := adminCookie(a)
	args := []string{owner.Name, owner.Value}
	for mask := 0; mask <= 16; mask++ {
		id := fmt.Sprintf("demo%d", mask)
		m := &AdminMenus{Purchasing: mask&1 != 0, Production: mask&2 != 0, Machining: mask&4 != 0}
		if mask == 16 {
			m = nil
		}
		teamManager(t, a, id, m)
		adminAccount(&a.state, id).PendingOff = mask < 8
		cookie := memberInspectorCookie(a, id)
		args = append(args, cookie.Value)
		for _, path := range []string{"/", "/mobile-admin"} {
			w := call(a, "GET", path, nil, cookie)
			if w.Code == 303 {
				w = call(a, "GET", w.Header().Get("Location"), nil, cookie)
			}
			_, rest, ok := strings.Cut(w.Body.String(), `id="team-home-menu"`)
			nav, _, end := strings.Cut(rest, "</nav>")
			if w.Code != 200 || !ok || !end {
				t.Fatalf("missing toolbar on %s for %d (%d)", path, mask, w.Code)
			}
			for href, allowed := range map[string]bool{"/purchasing-admin": mask&1 != 0, "/": mask&2 != 0 || mask == 16, "/machining-admin": mask&4 != 0 || mask == 16, "/pending-orders": mask >= 8} {
				if strings.Contains(nav, `href="`+href+`"`) != allowed {
					t.Fatalf("incorrect shortcut %s on %s for %d", href, path, mask)
				}
			}
			if strings.Contains(w.Body.String(), `class="team-home-settings"`) {
				t.Fatal("owner settings exposed")
			}
		}
	}
	if w := call(a, "GET", "/work/"+a.state.Board, nil); strings.Contains(w.Body.String(), `id="team-home-menu"`) {
		t.Fatal("guest toolbar exposed")
	}
	if os.Getenv("TEAM260_BROWSER") != "1" {
		return
	}
	srv := httptest.NewServer(a)
	defer srv.Close()
	cmd := exec.Command("node", append([]string{"audit/browser-team-home-v1.4.260.cjs", srv.URL}, args...)...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
}
