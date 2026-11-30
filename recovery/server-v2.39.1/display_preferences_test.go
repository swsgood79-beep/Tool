package main

import (
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDisplayPreferencesOwnerSaveUndoAndIsolation(t *testing.T) {
	a := fixture(t)
	owner := adminCookie(a)
	member := talkMember139(a)
	before := a.state
	oldOrders, oldAccounts, oldEvents := string(jsonRaw(before.Projects)), string(jsonRaw(before.AdminAccounts)), string(jsonRaw(before.Events))
	for _, c := range []struct {
		path string
		code int
	}{{"/ui-display/wrong", 404}, {"/ui-display/" + a.state.Board, 200}, {"/ui-display-settings", 303}} {
		if w := call(a, "GET", c.path, nil); w.Code != c.code {
			t.Fatalf("%s: %d", c.path, w.Code)
		}
	}
	if w := call(a, "GET", "/ui-display-settings", nil, member); w.Code != 403 {
		t.Fatal("member editor", w.Code)
	}
	if w := call(a, "GET", "/ui-display-settings", nil, owner); w.Code != 200 || !strings.Contains(w.Body.String(), "display-studio-v1.4.142.js") {
		t.Fatal("owner page", w.Code, w.Body.String())
	}
	form := url.Values{"csrf": {"admin-csrf"}, "revision": {"0"}, "action": {"save"}, "preferences": {`{"texts":{"out.due":"입고날짜"},"fonts":{"table":13.5},"colors":{"dark":{"robot-text":"#99ddff"}}}`}}
	bad := url.Values{}
	for k, v := range form {
		bad[k] = append([]string(nil), v...)
	}
	bad.Set("csrf", "bad")
	if w := call(a, "POST", "/ui-display-settings", bad, owner); w.Code != 403 {
		t.Fatal("csrf", w.Code)
	}
	if w := call(a, "POST", "/ui-display-settings", form, owner); w.Code != 200 {
		t.Fatal("save", w.Code, w.Body.String())
	}
	if a.state.DisplayRevision != 1 || a.state.Display.Texts["out.due"] != "입고날짜" {
		t.Fatal("not persisted")
	}
	if w := call(a, "POST", "/ui-display-settings", form, owner); w.Code != 409 {
		t.Fatal("stale", w.Code)
	}
	restarted, e := newApp(a.dir)
	if e != nil || restarted.state.Display.Texts["out.due"] != "입고날짜" {
		t.Fatal("restart", e)
	}
	form.Set("revision", "1")
	form.Set("preferences", `{"texts":{"out.due":"날짜"}}`)
	if w := call(a, "POST", "/ui-display-settings", form, owner); w.Code != 200 {
		t.Fatal(w.Body.String())
	}
	form.Set("revision", "2")
	form.Set("action", "undo")
	if w := call(a, "POST", "/ui-display-settings", form, owner); w.Code != 200 || a.state.Display.Texts["out.due"] != "입고날짜" {
		t.Fatal("undo", w.Body.String())
	}
	if oldOrders != string(jsonRaw(a.state.Projects)) || oldAccounts != string(jsonRaw(a.state.AdminAccounts)) || oldEvents != string(jsonRaw(a.state.Events)) {
		t.Fatal("appearance changed operational data")
	}
	// A failed atomic persistence cannot publish preview preferences.
	originalDir := a.dir
	a.dir = filepath.Join(t.TempDir(), "not-a-directory")
	if e := os.WriteFile(a.dir, []byte("block"), 0600); e != nil {
		t.Fatal(e)
	}
	form.Set("revision", "3")
	form.Set("action", "save")
	form.Set("preferences", `{}`)
	if w := call(a, "POST", "/ui-display-settings", form, owner); w.Code != 500 || a.state.DisplayRevision != 3 || a.state.Display.Texts["out.due"] != "입고날짜" {
		t.Fatal("failed save changed state", w.Code)
	}
	a.dir = originalDir
}
func TestDisplayPreferencesRejectUnsafeOrInvalidSettings(t *testing.T) {
	a := fixture(t)
	owner := adminCookie(a)
	for _, raw := range []string{`{"texts":{"out.due":"다섯글자야"}}`, `{"texts":{"unknown":"x"}}`, `{"texts":{"out.item":""}}`, `{"fonts":{"table":100}}`, `{"fonts":{"table":12.3}}`, `{"colors":{"dark":{"text":"url(x)"}}}`, `{"colors":{"other":{"text":"#000000"}}}`, `{"html":"x"}`, `{} {}`} {
		w := call(a, "POST", "/ui-display-settings", url.Values{"csrf": {"admin-csrf"}, "revision": {"0"}, "action": {"save"}, "preferences": {raw}}, owner)
		if w.Code != 400 || a.state.DisplayRevision != 0 {
			t.Fatal("accepted invalid config", raw, w.Code)
		}
	}
	a.state.Display = &DisplayPreferences{Texts: map[string]string{"orders.title": `<img src=x onerror=alert(1)>`}}
	html := call(a, "GET", "/", nil, owner).Body.String()
	if strings.Contains(html, `data-values="{"`) || strings.Contains(html, `<img src=x onerror=alert(1)>`) {
		t.Fatal("unescaped config")
	}
	w := call(a, "GET", "/ui-display/"+a.state.Board, nil)
	var p map[string]any
	if json.Unmarshal(w.Body.Bytes(), &p) != nil {
		t.Fatal("bad payload")
	}
	login := call(a, "GET", "/login", nil).Body.String()
	if strings.Contains(login, "alpha-display-config") {
		t.Fatal("config exposed login")
	}
}
