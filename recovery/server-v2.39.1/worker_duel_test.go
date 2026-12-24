package main

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestDuel274(t *testing.T) {
	a := fixture(t)
	b := a.state.Board
	if w := call(a, "GET", "/work/wrong/duel", nil); w.Code != 403 {
		t.Fatal(w.Code)
	}
	w := call(a, "GET", "/work/"+b+"/duel", nil)
	if w.Code != 200 || !strings.Contains(w.Body.String(), "/worker-duel") || !strings.Contains(w.Header().Get("Content-Security-Policy"), "nonce-") {
		t.Fatal(w.Code)
	}
	post := httptest.NewRequest("POST", "/worker-duel", strings.NewReader("{}"))
	post.Header.Set("Content-Type", "application/json")
	blocked := httptest.NewRecorder()
	a.duelHTTP(blocked, post)
	if blocked.Code != 403 {
		t.Fatal(blocked.Code)
	}
	d := &a.duel
	ask := func(user string, q map[string]any, bad bool) map[string]any {
		t.Helper()
		data, _ := json.Marshal(q)
		s, err := d.call(a.dir, b, user, string(data))
		if err != nil {
			t.Fatal(err)
		}
		var v map[string]any
		if json.Unmarshal([]byte(s), &v) != nil || (v["error"] != nil) != bad || strings.Contains(s, "\"ids\"") {
			t.Fatalf("%v %v %.180s", user, q, s)
		}
		return v
	}
	ask("host", map[string]any{"action": "create", "name": "<x>", "map": 0, "unit": 0}, true)
	v := ask("host", map[string]any{"action": "create", "name": "호스트", "map": 0, "unit": 1}, false)
	code := v["code"]
	q := map[string]any{"code": code, "action": "join", "unit": 2, "name": "도전자"}
	ask("guest", q, false)
	ask("third", q, true)
	q = map[string]any{"code": code, "action": "fire", "gun": 0, "turn": 1, "round": 1, "power": 70, "angle": 33}
	ask("third", q, true)
	ask("guest", q, true)
	time.Sleep(time.Second)
	ask("host", q, false)
	ask("host", q, true)
	v = ask("third", map[string]any{"code": code, "action": "watch"}, false)
	if v["me"] != float64(-1) || v["game"].(map[string]any)["turn"] != float64(2) {
		t.Fatal("turn")
	}
	q = map[string]any{"code": code, "action": "quit", "round": 1}
	ask("guest", q, false)
	ask("guest", q, true)
	q["action"] = "again"
	ask("host", q, false)
	if ask("guest", q, false)["game"].(map[string]any)["round"] != float64(2) {
		t.Fatal("rematch")
	}
	d = &duelStore{}
	v = ask("host", map[string]any{"action": "rank"}, false)
	if len(v["ranks"].([]any)) != 2 {
		t.Fatal(v)
	}
}
func TestDuelBrowser274(t *testing.T) {
	if os.Getenv("DUEL_BROWSER") != "1" {
		t.Skip("browser")
	}
	a := fixture(t)
	srv := httptest.NewServer(a)
	defer srv.Close()
	cmd := exec.Command("node", "audit/browser-duel-274.cjs", srv.URL, "/work/"+a.state.Board)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
}

func TestDuelWeapons274(t *testing.T) {
	var d duelStore
	if err := d.init("trial", t.TempDir()); err != nil {
		t.Fatal(err)
	}
	n := 0
	for unit := 0; unit < 4; unit++ {
		for gun := 0; gun < 3; gun++ {
			n++
			code := "AAAAB" + string(rune('A'+n))
			send := func(key string, ms int64, q map[string]any) map[string]any {
				t.Helper()
				q["code"] = code
				buf, _ := json.Marshal(q)
				reply, err := d.dispatch(string(buf), key, ms, code)
				var v map[string]any
				if err != nil || json.Unmarshal([]byte(reply), &v) != nil || v["error"] != nil {
					t.Fatalf("%d %d %v %.110s", unit, gun, err, reply)
				}
				return v
			}
			send("a", 100, map[string]any{"action": "create", "name": "A", "map": n % 5, "unit": unit})
			send("b", 200, map[string]any{"action": "join", "name": "B", "unit": (unit + 1) % 4})
			result := send("a", 1500, map[string]any{"action": "fire", "turn": 1, "round": 1, "angle": 41, "power": 82, "gun": gun})
			if unit == 3 && gun == 0 {
				result = send("a", 1600, map[string]any{"action": "dive", "turn": 1, "round": 1})
			}
			g := result["game"].(map[string]any)
			if g["turn"] != float64(2) && g["winner"] == float64(-1) {
				t.Fatal("shot not resolved", unit, gun)
			}
		}
	}
}
