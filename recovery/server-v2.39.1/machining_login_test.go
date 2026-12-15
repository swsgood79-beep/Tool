package main

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"
)

func machiningLoginFixture(t *testing.T) *App {
	t.Helper()
	a := fixture(t)
	hash, err := bcrypt.GenerateFromPassword([]byte(accountMemberPassword), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	if err = a.commitAnnouncement(func(st *State) error {
		st.PasswordHash = string(hash)
		st.Integration.MobileEnabled = true
		st.AdminAccounts = append(st.AdminAccounts, AdminAccount{ID: "mach242", Role: "machining", Name: "가공 테스트", Username: "mach242", PasswordHash: string(hash), Enabled: true, Revision: 1})
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	return a
}

func TestMachiningRememberBrowser(t *testing.T) {
	a := machiningLoginFixture(t)
	cookie, w := accountLogin(t, a, "mach242", accountMemberPassword)
	if cookie == nil || cookie.MaxAge != 365*86400 || !cookie.HttpOnly || cookie.SameSite != http.SameSiteLaxMode || w.Header().Get("Location") != "/machining" {
		t.Fatal("missing persistent browser cookie", w.Code)
	}
	key := hashToken(cookie.Value)
	s := a.sessions[key]
	if !s.MachiningRemember || s.NativeGrantID != "" {
		t.Fatal("browser principal")
	}
	s.Expires = time.Now().Add(300 * 24 * time.Hour)
	a.sessions[key] = s
	w = call(a, "GET", "/machining", nil, cookie)
	if w.Code != 200 || time.Until(a.sessions[key].Expires) < 364*24*time.Hour || len(w.Result().Cookies()) == 0 {
		t.Fatal("active worker visit did not renew")
	}
	if w = call(a, "GET", "/login", nil, cookie); w.Code != 303 || w.Header().Get("Location") != "/machining" {
		t.Fatal("login page did not resume work")
	}
	a.sessions["owner-test"] = Session{BrowserOrigin: s.BrowserOrigin, Expires: time.Now().Add(8 * time.Hour), CSRF: token()}
	if err := a.saveBrowserSessions(); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(a.dir, browserSessionFile)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := unprotect(data)
	if err != nil {
		t.Fatal(err)
	}
	var check browserSessionCheckpoint
	if err = json.Unmarshal(raw, &check); err != nil {
		t.Fatal(err)
	}
	check.SavedAt = time.Now().Add(-2 * time.Hour)
	data, err = protect(jsonRaw(check))
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	fresh, err := newApp(a.dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := fresh.sessions["owner-test"]; ok {
		t.Fatal("extended unrelated owner session")
	}
	if w = call(fresh, "GET", "/machining", nil, cookie); w.Code != 200 {
		t.Fatal("browser restart", w.Code)
	}
	user := adminAccount(&fresh.state, s.AccountID)
	user.Enabled = false
	if w = call(fresh, "GET", "/machining", nil, cookie); w.Code != 303 {
		t.Fatal("disabled user")
	}
	user.Enabled = true
	user.Revision++
	if w = call(fresh, "GET", "/machining", nil, cookie); w.Code != 303 {
		t.Fatal("changed credentials")
	}
	user.Revision--
	if w = call(fresh, "POST", "/logout", url.Values{"csrf": {s.CSRF}}, cookie); w.Code != 303 {
		t.Fatal("logout", w.Code)
	}
	if w = call(fresh, "GET", "/machining", nil, cookie); w.Code != 303 {
		t.Fatal("reused old cookie")
	}
}

func TestMachiningRememberNative(t *testing.T) {
	a := machiningLoginFixture(t)
	device := token()
	r := httptest.NewRequest("POST", "https://127.0.0.1:18791/login", nil)
	rec := httptest.NewRecorder()
	a.issueAccountSession(rec, r, adminAccount(&a.state, "mach242"))
	cookie := rec.Result().Cookies()[0]
	if !cookie.Secure {
		t.Fatal("missing secure cookie")
	}
	s := a.sessions[hashToken(cookie.Value)]
	grant := enrollNativeLogin(t, a, cookie, device)
	grant.Set("csrf_hint", s.CSRF)
	if a.sessions[hashToken(cookie.Value)].MachiningRemember {
		t.Fatal("native login must be separate")
	}
	fresh, err := newApp(a.dir)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		cookie = restoredCookie(t, nativeLoginCall(fresh, nil, "/native-admin/session/restore", grant))
		check := call(fresh, "GET", "/native-admin/bootstrap?device="+device, nil, cookie)
		var proof struct {
			Role  string `json:"account_role"`
			Saved bool   `json:"persistent_login"`
		}
		if json.Unmarshal(check.Body.Bytes(), &proof) != nil || proof.Role != "machining" || !proof.Saved {
			t.Fatal("native login bootstrap", check.Code)
		}
		w := call(fresh, "GET", "/mobile-admin", nil, cookie)
		if w.Code != 303 || w.Header().Get("Location") != "/machining" {
			t.Fatal("wrong start route", w.Code)
		}
		if w = call(fresh, "GET", "/machining", nil, cookie); w.Code != 200 {
			t.Fatal("machine page", w.Code)
		}
	}
	if w := nativeLoginCall(fresh, cookie, "/logout", url.Values{"csrf": {s.CSRF}}); w.Code != 303 {
		t.Fatal("logout", w.Code)
	}
	if w := nativeLoginCall(fresh, nil, "/native-admin/session/restore", grant); w.Code != 403 {
		t.Fatal("revoked grant restored")
	}
}

func TestMachiningRememberChromium(t *testing.T) {
	if os.Getenv("MACHINING242_BROWSER") != "1" {
		t.Skip("optional Chromium profile restart")
	}
	a := machiningLoginFixture(t)
	srv := httptest.NewServer(a)
	defer srv.Close()
	cmd := exec.Command("node", "audit/browser-login-v1.4.242.cjs", srv.URL, t.TempDir(), accountMemberPassword)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	} else {
		t.Log(string(out))
	}
}

func TestMachiningRememberPWA(t *testing.T) {
	if os.Getenv("MACHINING242_BROWSER") != "1" {
		t.Skip("optional installed web app login")
	}
	a := machiningLoginFixture(t)
	a.state.Integration.Connection.Provider = "pages"
	a.state.Integration.Connection.PublicURL = "https://pwa-fixture.trycloudflare.com"
	srv := httptest.NewTLSServer(a)
	pin := sha256.Sum256(srv.Certificate().RawSubjectPublicKeyInfo)
	defer srv.Close()
	cmd := exec.Command("node", "audit/browser-machining-pwa-v1.4.242.cjs", srv.URL, t.TempDir(), accountMemberPassword, a.state.Board, base64.StdEncoding.EncodeToString(pin[:]))
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	} else {
		t.Log(string(out))
	}
}
