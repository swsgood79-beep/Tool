package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBrowserSessionCrossesGracefulRestartOnSameOrigin(t *testing.T) {
	a := accountFixture(t)
	owner, login := accountLogin(t, a, ownerUsername, accountOwnerPassword)
	if owner == nil {
		t.Fatal(login.Code)
	}
	createAccount(t, a, owner, "restart_manager")
	member, login := accountLogin(t, a, "restart_manager", accountMemberPassword)
	if member == nil {
		t.Fatal(login.Code)
	}
	memberKey := hashToken(member.Value)
	expected := a.sessions[memberKey]
	if e := a.saveBrowserSessions(); e != nil {
		t.Fatal(e)
	}
	after, e := newApp(a.dir)
	if e != nil {
		t.Fatal(e)
	}
	for _, cookie := range []*http.Cookie{owner, member} {
		if w := call(after, "GET", "/", nil, cookie); w.Code != 200 {
			t.Fatal(w.Code)
		}
	}
	if actual := after.sessions[memberKey]; !actual.Expires.Equal(expected.Expires) || actual.CSRF != expected.CSRF {
		t.Fatal("restored session changed its expiry or CSRF token")
	}
	if _, e = os.Stat(filepath.Join(a.dir, browserSessionFile)); !os.IsNotExist(e) {
		t.Fatal("checkpoint not consumed", e)
	}
	request := httptest.NewRequest("GET", "http://localhost:18791/", nil)
	request.AddCookie(member)
	other := httptest.NewRecorder()
	after.ServeHTTP(other, request)
	if other.Code != 303 {
		t.Fatal("session replay at another origin", other.Code)
	}
	if w := call(after, "POST", "/logout", url.Values{"csrf": {expected.CSRF}}, member); w.Code != 303 {
		t.Fatal(w.Code)
	}
	if e := after.saveBrowserSessions(); e != nil {
		t.Fatal(e)
	}
	final, e := newApp(a.dir)
	if e != nil {
		t.Fatal(e)
	}
	if w := call(final, "GET", "/", nil, member); w.Code != 303 {
		t.Fatal("logout was restored", w.Code)
	}
}

func TestBrowserSessionsSkipExpiredRevokedAndAndroid(t *testing.T) {
	a := fixture(t)
	a.state.PasswordHash = "test-owner-fingerprint"
	const origin = "http://127.0.0.1:18791"
	a.state.AdminAccounts = append(a.state.AdminAccounts, AdminAccount{ID: "account", Enabled: true, Revision: 2})
	a.sessions["expired"] = Session{BrowserOrigin: origin, Expires: time.Now().Add(-time.Minute)}
	a.sessions["revised"] = Session{BrowserOrigin: origin, AccountID: "account", AccountRevision: 1, Expires: time.Now().Add(time.Hour)}
	a.sessions["android"] = Session{BrowserOrigin: origin, NativeGrantID: "android", Expires: time.Now().Add(time.Hour)}
	a.sessions["owner"] = Session{BrowserOrigin: origin, Expires: time.Now().Add(time.Hour)}
	if e := a.saveBrowserSessions(); e != nil {
		t.Fatal(e)
	}
	a.state.PasswordHash = "changed-owner-fingerprint"
	a.sessions = map[string]Session{}
	a.restoreBrowserSessions()
	if len(a.sessions) != 0 {
		t.Fatal("restored a revoked session")
	}
}
