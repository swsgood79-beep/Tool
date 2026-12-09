package main

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestBrowserReconnectRestoresOriginalRoleAfterRestart(t *testing.T) {
	const oldOrigin = "https://old-machine-test.trycloudflare.com"
	const newOrigin = "https://new-machine-test.trycloudflare.com"
	a := accountFixture(t)
	a.state.Integration.Connection.Provider = "pages"
	a.state.Integration.Connection.PublicURL = oldOrigin
	a.state.Integration.MobileEnabled = true
	worker, _ := machiningWorker(t, a, "machining-test")
	expiry := time.Now().Add(time.Hour).Truncate(time.Second)
	s := a.sessions[hashToken(worker.Value)]
	s.BrowserOrigin, s.Expires = oldOrigin, expiry
	a.sessions[hashToken(worker.Value)] = s
	if err := a.persist(&a.state); err != nil {
		t.Fatal(err)
	}
	old := httptest.NewRequest("GET", oldOrigin+"/machining", nil)
	old.AddCookie(worker)
	page := httptest.NewRecorder()
	a.ServeHTTP(page, old)
	proof := hashToken("browser-reconnect-proof:" + worker.Value)
	if page.Code != 200 || !strings.Contains(page.Body.String(), `data-proof="`+proof) || strings.Contains(page.Body.String(), a.state.Board) {
		t.Fatal("isolated reconnect proof missing from worker page", page.Code)
	}
	if err := a.saveBrowserSessions(); err != nil {
		t.Fatal(err)
	}
	restarted, err := newApp(a.dir)
	if err != nil {
		t.Fatal(err)
	}
	restarted.state.Integration.Connection.PublicURL = newOrigin
	request := func(method, origin, path, form string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, newOrigin+path, strings.NewReader(form))
		r.Header.Set("Origin", origin)
		if method == "POST" {
			r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		}
		w := httptest.NewRecorder()
		restarted.ServeHTTP(w, r)
		return w
	}
	nonce := token()
	verified := request("GET", oldOrigin, browserReconnectChallengePath+"?nonce="+nonce, "")
	var challenge map[string]string
	if verified.Code != 200 || verified.Header().Get("Access-Control-Allow-Origin") != oldOrigin || json.Unmarshal(verified.Body.Bytes(), &challenge) != nil {
		t.Fatal("challenge failed", verified.Code)
	}
	signature, err := base64.RawURLEncoding.DecodeString(challenge["signature"])
	message := "alpha-reconnect-v1\n" + oldOrigin + "\n" + newOrigin + "\n" + nonce
	if err != nil || !ed25519.Verify(browserReconnectKey(&a.state).Public().(ed25519.PublicKey), []byte(message), signature) {
		t.Fatal("server key changed on restart", err)
	}
	body := url.Values{"proof": {proof}, "next": {"/admin-accounts"}}.Encode()
	if bad := request("POST", "https://wrong-origin.trycloudflare.com", browserReconnectPath, body); len(bad.Result().Cookies()) != 0 {
		t.Fatal("proof accepted from wrong origin")
	}
	good := request("POST", oldOrigin, browserReconnectPath, body)
	cookies := good.Result().Cookies()
	if good.Code != 303 || good.Header().Get("Location") != "/machining" || len(cookies) != 1 || cookies[0].Value == worker.Value || !cookies[0].Expires.Equal(expiry) {
		t.Fatal("session role, token rotation, or expiry", good.Code, good.Header().Get("Location"))
	}
	check := func(path string, cookie *http.Cookie) int {
		r := httptest.NewRequest("GET", newOrigin+path, nil)
		r.AddCookie(cookie)
		w := httptest.NewRecorder()
		restarted.ServeHTTP(w, r)
		return w.Code
	}
	if check("/machining", cookies[0]) != 200 || check("/admin-accounts", cookies[0]) != 403 || check("/machining", worker) != 303 {
		t.Fatal("wrong permissions or old cookie retained")
	}
	if replay := request("POST", oldOrigin, browserReconnectPath, body); len(replay.Result().Cookies()) != 0 {
		t.Fatal("reconnect proof reused")
	}
}
