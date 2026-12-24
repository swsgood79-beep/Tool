package main

import (
	"context"
	"crypto/rand"
	"embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/dop251/goja"
)

//go:embed duel/*
var duelAssets embed.FS

func duelSource(name string) string {
	b, err := duelAssets.ReadFile("duel/" + name)
	if err != nil {
		panic(err)
	}
	return string(b)
}

var duelPage = sync.OnceValue(func() string {
	encoded := func(file string) string { return base64.StdEncoding.EncodeToString([]byte(duelSource(file))) }
	script := duelSource("client.js") + "\n" + duelSource("ammo.js") + "\n" + duelSource("sound.js")
	script = strings.NewReplacer("FX_BASE64", encoded("effects.mp3"), "BGM_BASE64", encoded("music.mp3")).Replace(script)
	return strings.NewReplacer("/*ENGINE*/", duelSource("engine.js"), "/*CONSOLE*/", duelSource("console.css"), "/*CLIENT*/", script, "SPRITES_BASE64", encoded("robots.webp")).Replace(duelSource("game.html"))
})

// The arena never holds the project lock while resolving trajectories or writing scores.
type duelStore struct {
	mu       sync.Mutex
	wake     map[string]*duelSignal
	board    string
	dispatch func(string, string, int64, string) (string, error)
}

func (d *duelStore) init(board, dir string) error {
	vm := goja.New()
	path := filepath.Join(dir, "duel-scores-"+hashToken(board)[:16]+".json")
	saved, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		saved = []byte("[]")
	} else if err != nil {
		return err
	}
	if !json.Valid(saved) {
		return errors.New("invalid score data")
	}
	if err = vm.Set("savedScores", string(saved)); err != nil {
		return err
	}
	if err = vm.Set("saveScores", func(raw string) bool { return atomicFile(path, []byte(raw)) == nil }); err != nil {
		return err
	}
	_, err = vm.RunString(duelSource("engine.js") + "\n" + duelSource("room.js") + "\nscores=JSON.parse(savedScores); assert(Array.isArray(scores))")
	if err != nil {
		return err
	}
	if err = vm.ExportTo(vm.Get("dispatch"), &d.dispatch); err != nil {
		return err
	}
	d.board = board
	return nil
}
func (d *duelStore) call(dir, board, owner, raw string) (string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.dispatch == nil || d.board != board {
		if err := d.init(board, dir); err != nil {
			return "", err
		}
	}
	code := make([]byte, 6)
	if _, err := rand.Read(code); err != nil {
		return "", err
	}
	for i, b := range code {
		code[i] = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"[b%32]
	}
	return d.dispatch(raw, hashToken("duel:"+board+":"+owner), time.Now().UnixMilli(), string(code))
}

type duelSignal struct {
	ready chan struct{}
	refs  int
}

// Subscribe before checking the revision so that a simultaneous shot cannot
// slip between the check and the wait. Never hold the JS or ERP lock waiting.
func (d *duelStore) exchange(ctx context.Context, dir, board, owner, raw string) (string, error) {
	var q struct {
		Action, Code string
		Wait         bool
		Rev          int
	}
	if json.Unmarshal([]byte(raw), &q) != nil || len(q.Code) != 6 {
		return d.call(dir, board, owner, raw)
	}
	if q.Action != "read" || !q.Wait || q.Rev <= 0 {
		result, err := d.call(dir, board, owner, raw)
		if q.Action != "read" && q.Action != "watch" && q.Action != "rank" && err == nil && !strings.HasPrefix(result, `{"error":`) {
			d.mu.Lock()
			if ch := d.wake[q.Code]; ch != nil {
				close(ch.ready)
				delete(d.wake, q.Code)
			}
			d.mu.Unlock()
		}
		return result, err
	}
	d.mu.Lock()
	if d.wake == nil {
		d.wake = make(map[string]*duelSignal)
	}
	if d.wake[q.Code] == nil {
		d.wake[q.Code] = &duelSignal{ready: make(chan struct{})}
	}
	ch := d.wake[q.Code]
	ch.refs++
	d.mu.Unlock()
	defer func() {
		d.mu.Lock()
		ch.refs--
		if ch.refs == 0 && d.wake[q.Code] == ch {
			delete(d.wake, q.Code)
		}
		d.mu.Unlock()
	}()
	result, err := d.call(dir, board, owner, raw)
	var ack struct {
		Rev  int
		Next int64
	}
	if err != nil || len(result) > 256 || json.Unmarshal([]byte(result), &ack) != nil || ack.Rev != q.Rev {
		return result, err
	}
	delay := 1800 * time.Millisecond
	if ack.Next > 0 {
		delay = min(delay, time.Until(time.UnixMilli(ack.Next)))
	}
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case <-ch.ready:
	case <-timer.C:
	}
	return d.call(dir, board, owner, raw)
}

func (a *App) duelHTTP(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	if a.machiningGate(w, r) || a.purchasingGate(w, r) {
		a.mu.Unlock()
		return
	}
	board := a.state.Board
	a.mu.Unlock()
	page := r.Method == "GET" && equal(r.URL.Path, "/work/"+board+"/duel")
	api := r.Method == "POST" && r.URL.Path == "/worker-duel" && equal(r.Header.Get("X-Alpha-Board"), board) && strings.Split(r.Header.Get("Content-Type"), ";")[0] == "application/json"
	if board == "" || (!page && !api) {
		http.Error(w, "작업자 화면에서 접속하세요.", 403)
		return
	}
	owner := communityIdentity(w, r, page)
	if owner == "" {
		http.Error(w, "쿠키를 허용하고 다시 접속하세요.", 403)
		return
	}
	if page {
		nonce := token()
		policy := strings.Replace(w.Header().Get("Content-Security-Policy"), "script-src 'self'", "script-src 'nonce-"+nonce+"'", 1)
		w.Header().Set("Content-Security-Policy", strings.Replace(policy, "frame-ancestors 'none'", "frame-ancestors "+workerAppOrigin, 1))
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Referrer-Policy", "no-referrer")
		_, _ = strings.NewReplacer("DUEL_NONCE", nonce, "WORK_HOME", "/work/"+board+"?entry=skip").WriteString(w, duelPage())
		return
	}
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1100))
	if err != nil || !json.Valid(data) {
		http.Error(w, "올바르지 않은 요청입니다.", 400)
		return
	}
	started := time.Now()
	result, err := a.duel.exchange(r.Context(), a.dir, board, owner, string(data))
	w.Header().Set("X-Duel-Elapsed", strconv.FormatInt(time.Since(started).Milliseconds(), 10))
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if err != nil {
		w.WriteHeader(500)
		io.WriteString(w, `{"error":"대전 서버를 확인해 주세요."}`)
		return
	}
	io.WriteString(w, result)
}
