package main

import (
	"net/http"
	"time"
)

const machiningLoginLifetime = 365 * 24 * time.Hour

// Bound to this browser origin. A top-level GET from the company shortcut
// can carry the cookie. Mutations still require the server-issued CSRF value.
func (a *App) rememberMachiningBrowser(w http.ResponseWriter, r *http.Request, value string, session Session) {
	session.MachiningRemember = true
	session.Expires = time.Now().Add(machiningLoginLifetime)
	a.sessions[hashToken(value)] = session
	http.SetCookie(w, &http.Cookie{Name: a.sessionCookie(), Value: value, Path: "/", HttpOnly: true,
		Secure: secureRequest(r), SameSite: http.SameSiteLaxMode, MaxAge: int(machiningLoginLifetime.Seconds()), Expires: session.Expires})
}

// Renew a still-valid browser login on a return visit, at most once a month.
// Native app cookies are issued and restored by the separate device grant.
func (a *App) renewMachiningBrowser(w http.ResponseWriter, r *http.Request, session Session) {
	if !session.MachiningRemember || session.NativeGrantID != "" || session.BrowserOrigin != browserSessionOrigin(r) ||
		time.Until(session.Expires) > machiningLoginLifetime-30*24*time.Hour {
		return
	}
	if c, err := r.Cookie(a.sessionCookie()); err == nil {
		a.rememberMachiningBrowser(w, r, c.Value, session)
	}
}
