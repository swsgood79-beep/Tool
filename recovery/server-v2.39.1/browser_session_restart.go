package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const browserSessionFile = "browser-session-restart-v1.dat"
const browserSessionFileLimit = 1 << 20
const browserSessionRestartWindow = 10 * time.Minute

type browserSessionCheckpoint struct {
	BoardHash, OwnerCredentialHash string
	SavedAt                        time.Time
	Sessions                       map[string]Session
}

func browserSessionOrigin(r *http.Request) string {
	scheme := "http://"
	if secureRequest(r) {
		scheme = "https://"
	}
	return scheme + strings.ToLower(r.Host)
}

// Called after a successful HTTP shutdown, with a.mu held. Only token hashes
// are stored, and each session retains its original expiry and browser origin.
func (a *App) saveBrowserSessions() error {
	path := filepath.Join(a.dir, browserSessionFile)
	checkpoint := browserSessionCheckpoint{
		BoardHash: hashToken(a.state.Board), OwnerCredentialHash: hashToken(a.state.PasswordHash),
		SavedAt: time.Now(), Sessions: make(map[string]Session),
	}
	for key, session := range a.sessions {
		if session.BrowserOrigin != "" && session.NativeGrantID == "" && validAccountSession(&a.state, session) {
			checkpoint.Sessions[key] = session
		}
	}
	if len(checkpoint.Sessions) == 0 {
		return nil
	}
	data, err := protect(jsonRaw(checkpoint))
	if err != nil {
		return err
	}
	if len(data) > browserSessionFileLimit {
		return nil
	}
	return atomicFile(path, data)
}

// Consume once before accepting requests. Invalid or stale data falls back to
// regular login without affecting the availability of the business records.
func (a *App) restoreBrowserSessions() {
	path := filepath.Join(a.dir, browserSessionFile)
	file, err := os.Open(path)
	if err != nil {
		return
	}
	data, err := io.ReadAll(io.LimitReader(file, browserSessionFileLimit+1))
	_ = file.Close()
	if removeErr := os.Remove(path); removeErr != nil {
		log.Print("브라우저 로그인 이어가기 기록 정리 실패")
		return
	}
	if err != nil || len(data) > browserSessionFileLimit {
		return
	}
	data, err = unprotect(data)
	if err != nil {
		return
	}
	var checkpoint browserSessionCheckpoint
	if json.Unmarshal(data, &checkpoint) != nil || checkpoint.BoardHash != hashToken(a.state.Board) ||
		checkpoint.SavedAt.After(time.Now()) {
		return
	}
	withinRestartWindow := time.Since(checkpoint.SavedAt) <= browserSessionRestartWindow
	for key, session := range checkpoint.Sessions {
		if !withinRestartWindow && !(session.MachiningRemember && machiningSession(&a.state, session)) {
			continue
		}
		if session.BrowserOrigin == "" || session.NativeGrantID != "" || !validAccountSession(&a.state, session) {
			continue
		}
		if session.AccountID == "" && (a.state.PasswordHash == "" || checkpoint.OwnerCredentialHash != hashToken(a.state.PasswordHash)) {
			continue
		}
		session.restoredBrowserSession = true
		a.sessions[key] = session
	}
}
