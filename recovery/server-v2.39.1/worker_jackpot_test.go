package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestJackpotBrowser(t *testing.T) {
	if os.Getenv("JACKPOT_BROWSER") != "1" {
		t.Skip("browser")
	}
	a := fixture(t)
	a.state.Announcements = []Announcement{{ID: token(), Title: "작업장 안내", Text: "작업 전 안전 장비를 확인해 주세요.", Published: true, Pinned: true, CreatedAt: time.Now(), UpdatedAt: time.Now()}}
	srv := httptest.NewServer(a)
	defer srv.Close()
	cmd := exec.Command("node", "audit/browser-worker-jackpot-269.cjs", srv.URL, "/work/"+a.state.Board)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
}
func TestJackpot(t *testing.T) {
	g := jackpotPlayer{}
	if !g.refill("2026-01-01") || g.Coins != 30 {
		t.Fatal(g)
	}
	g.spin([3]int{3, 3, 3}, g.Played)
	if g.Peak != 39 || g.Coins != 39 || g.refill("2026-01-02") {
		t.Fatal(g)
	}
	g.spin([3]int{0, 0, 0}, g.Played)
	g.spin([3]int{2, 1, 2}, g.Played)
	g.spin([3]int{1, 3, 0}, g.Played)
	if g.Peak != 42 || g.Coins != 41 {
		t.Fatal(g)
	}
	g.Coins = 0
	if g.refill(g.Played) || !g.refill("2026-01-02") || g.Coins != 30 || g.Peak != 42 {
		t.Fatal(g)
	}
	a := fixture(t)
	var cookie *http.Cookie
	run := func(board, form string, status int) string {
		method := "GET"
		if form != "" {
			method = "POST"
		}
		r := httptest.NewRequest(method, "http://127.0.0.1:18791/worker-jackpot", strings.NewReader(form))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.Header.Set("X-Alpha-Board", board)
		if cookie != nil {
			r.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		a.ServeHTTP(w, r)
		if w.Code != status {
			t.Fatal(w.Code, w.Body.String())
		}
		if c := w.Result().Cookies(); len(c) > 0 {
			cookie = c[0]
		}
		return w.Body.String()
	}
	b := a.state.Board
	run("wrong", "", 403)
	run(b, "action=spin&turn=1", 403)
	run(b, "", 200)
	run(b, "action=spin&turn=2", 409)
	x := run(b, "action=spin&turn=1&coins=99999", 200)
	if x != run(b, "action=spin&turn=1", 200) || strings.Contains(x, "99999") {
		t.Fatal(x)
	}
	run(b, "action=save&name=%20", 400)
	run(b, "action=save&name="+url.QueryEscape("테스트"), 200)
	var saved map[string]jackpotPlayer
	data, err := os.ReadFile(filepath.Join(a.dir, "jackpot-v1.json"))
	if err != nil || json.Unmarshal(data, &saved) != nil || len(saved) != 1 {
		t.Fatal(err)
	}
	for id, p := range saved {
		if p.Name != "테스트" || p.Turn != 1 || p.Peak > 39 {
			t.Fatal(p)
		}
		cookie = nil
		y := run(b, "", 200)
		if !strings.Contains(y, "테스트") || strings.Contains(y, id) || strings.Contains(y, `"me":true`) {
			t.Fatal(y)
		}
	}
}

func TestJackpotOdds269(t *testing.T) {
	var cnt [11]int
	for a := 0; a < 6; a++ {
		for b := 0; b < 6; b++ {
			for c := 0; c < 6; c++ {
				cnt[jackpotPoints([3]int{a, b, c})]++
			}
		}
	}
	if cnt[0] != 120 || cnt[1] != 90 || cnt[4] != 5 || cnt[10] != 1 {
		t.Fatal(cnt)
	}
}
