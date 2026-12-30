package main

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"html/template"
	"net/http"
	"strings"
	"time"
)

const browserReconnectServiceWorker = "/browser-reconnect-sw-v1.4.188.js"
const browserReconnectPath = "/browser-reconnect/restore"
const browserReconnectChallengePath = "/browser-reconnect/challenge"

func browserReconnectInstallation(board string) string {
	return hashToken("browser-reconnect-installation:" + board)
}

func validBrowserReconnectOrigin(origin string) bool {
	return origin == fixedOrigin || origin != "" && cloudURL.FindString(origin) == origin
}

// The old PC page pins the public key. A different tunnel cannot receive a
// session proof unless it signs a fresh, origin-specific challenge.
func browserReconnectKey(s *State) ed25519.PrivateKey {
	seed := sha256.Sum256([]byte("alpha-browser-reconnect-v1:" + s.Board + ":" + s.PasswordHash))
	return ed25519.NewKeyFromSeed(seed[:])
}

func (a *App) browserReconnectChallenge(w http.ResponseWriter, r *http.Request, from, to string) {
	nonce := r.URL.Query().Get("nonce")
	if r.Method != "GET" || !validPhotoID.MatchString(nonce) {
		http.Error(w, "잘못된 연결 확인 요청입니다.", http.StatusBadRequest)
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	c := a.state.Integration.Connection
	if c.Provider != "pages" || c.PublicURL != to || !a.state.Integration.MobileEnabled || a.state.PasswordHash == "" {
		http.Error(w, "다시 접속해 주세요.", http.StatusForbidden)
		return
	}
	message := "alpha-reconnect-v1\n" + from + "\n" + to + "\n" + nonce
	signature := ed25519.Sign(browserReconnectKey(&a.state), []byte(message))
	w.Header().Set("Access-Control-Allow-Origin", from)
	w.Header().Set("Vary", "Origin")
	jsonReply(w, map[string]string{"signature": base64.RawURLEncoding.EncodeToString(signature)})
}

// Add reconnect data only to authenticated top-level browser pages on the
// published HTTPS tunnel. Each proof belongs to the session that loaded it.
func (a *App) browserReconnectPresentation(w http.ResponseWriter, r *http.Request) http.ResponseWriter {
	origin := browserSessionOrigin(r)
	c := a.state.Integration.Connection
	if a.testMode || r.Method != "GET" || c.Provider != "pages" || c.PublicURL != origin || a.state.PasswordHash == "" ||
		!validBrowserReconnectOrigin(origin) || nativeAdminAgent(r) || r.Header.Get("Sec-Fetch-Dest") == "iframe" ||
		r.URL.Path == "/login" || r.URL.Path == "/mobile-admin/login" {
		return w
	}
	s, ok := a.session(r)
	if !ok || s.NativeGrantID != "" || s.BrowserOrigin != origin {
		return w
	}
	cookie, err := r.Cookie(a.sessionCookie())
	if err != nil {
		return w
	}
	proof := hashToken("browser-reconnect-proof:" + cookie.Value)
	s.BrowserReconnectHash = hashToken(proof)
	a.sessions[hashToken(cookie.Value)] = s
	escape := template.HTMLEscapeString
	markup := `<div id="browser-reconnect" hidden data-origin="` + escape(origin) + `" data-installation="` +
		escape(browserReconnectInstallation(a.state.Board)) + `" data-key="` +
		escape(base64.RawURLEncoding.EncodeToString(browserReconnectKey(&a.state).Public().(ed25519.PublicKey))) +
		`" data-proof="` + escape(proof) + `" data-return="` + escape(browserReconnectNext(r.URL.Path, s, &a.state)) +
		`"></div><link rel="stylesheet" href="/worker-reconnect-v1.4.42.css"><script defer src="/browser-reconnect-v1.4.188.js"></script>`
	return &browserReconnectWriter{ResponseWriter: w, markup: markup}
}

func browserReconnectNext(path string, session Session, state *State) string {
	if machiningSession(state, session) {
		return "/machining"
	}
	if purchasingSession(state, session) {
		if path == "/machining-admin" && adminMenus(state, session).Machining {
			return path
		}
		return "/purchasing"
	}
	switch path {
	case "/mobile-admin", "/team-menu", "/machining-admin", "/machining-admin/erp-settings",
		"/purchasing-admin", "/shipping-archive-admin":
		return path
	}
	return safeNext(path)
}

type browserReconnectWriter struct {
	http.ResponseWriter
	markup string
}

func (w *browserReconnectWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }
func (w *browserReconnectWriter) Write(data []byte) (int, error) {
	if !strings.HasPrefix(w.Header().Get("Content-Type"), "text/html") {
		return w.ResponseWriter.Write(data)
	}
	page := strings.Replace(string(data), "</body>", w.markup+"</body>", 1)
	w.Header().Del("Content-Length")
	_, err := w.ResponseWriter.Write([]byte(page))
	return len(data), err
}

// The previous origin may POST its one-use proof to the new published origin.
// The browser's normal login remains available if that proof is stale.
func (a *App) browserReconnectHTTP(w http.ResponseWriter, r *http.Request) bool {
	if r.URL.Path == "/browser-reconnect/ping" {
		a.mu.Lock()
		ok := r.Method == "GET" && validBrowserReconnectOrigin(browserSessionOrigin(r)) &&
			a.state.Integration.Connection.PublicURL == browserSessionOrigin(r)
		a.mu.Unlock()
		if ok {
			w.WriteHeader(http.StatusNoContent)
		} else {
			http.NotFound(w, r)
		}
		return true
	}
	if r.URL.Path != browserReconnectPath && r.URL.Path != browserReconnectChallengePath {
		return false
	}
	from, to := r.Header.Get("Origin"), browserSessionOrigin(r)
	if a.testMode || from == to || !validBrowserReconnectOrigin(from) || !validBrowserReconnectOrigin(to) {
		http.Error(w, "다시 접속해 주세요.", http.StatusForbidden)
		return true
	}
	if r.URL.Path == browserReconnectChallengePath {
		a.browserReconnectChallenge(w, r, from, to)
		return true
	}
	if r.Method != "POST" {
		http.Error(w, "다시 접속해 주세요.", http.StatusMethodNotAllowed)
		return true
	}
	r.Body = http.MaxBytesReader(w, r.Body, 2048)
	if r.ParseForm() != nil || !validPhotoID.MatchString(r.PostForm.Get("proof")) {
		http.Error(w, "다시 접속해 주세요.", http.StatusBadRequest)
		return true
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	c := a.state.Integration.Connection
	if c.Provider != "pages" || c.PublicURL != to || !a.state.Integration.MobileEnabled {
		http.Error(w, "휴대폰 관리자 접속 설정을 확인해 주세요.", http.StatusForbidden)
		return true
	}
	proofHash := hashToken(r.PostForm.Get("proof"))
	for key, s := range a.sessions {
		if s.NativeGrantID != "" || s.BrowserOrigin != from || s.BrowserReconnectHash == "" ||
			!equal(proofHash, s.BrowserReconnectHash) || !validAccountSession(&a.state, s) {
			continue
		}
		delete(a.sessions, key)
		value := token()
		s.CSRF = token()
		s.BrowserOrigin = to
		s.BrowserReconnectHash = ""
		s.restoredBrowserSession = true
		a.sessions[hashToken(value)] = s
		http.SetCookie(w, &http.Cookie{Name: a.sessionCookie(), Value: value, Path: "/", Secure: true,
			HttpOnly: true, SameSite: http.SameSiteLaxMode, Expires: s.Expires,
			MaxAge: max(1, int(time.Until(s.Expires).Seconds()))})
		http.Redirect(w, r, browserReconnectNext(r.PostForm.Get("next"), s, &a.state), http.StatusSeeOther)
		return true
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
	return true
}
