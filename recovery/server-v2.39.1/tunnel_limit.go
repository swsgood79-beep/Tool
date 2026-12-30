package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type tunnelLimit struct {
	Until time.Time
	Count int
}

func issuanceLimited(line string) bool {
	m := tunnelHTTPCode.FindStringSubmatch(line)
	return m != nil && m[1]+m[2] == "429" || strings.Contains(strings.ToLower(line), "too many requests")
}

// Caller holds App.mu. Only the deadline and escalation counter survive restart.
func (a *App) limitPath() string {
	if a.fixedLocked() {
		return filepath.Join(a.dir, "fixed-429.json")
	}
	return filepath.Join(a.dir, "tunnel-429.json")
}
func (a *App) limitLocked() *tunnelLimit {
	if a.internetAuto == nil {
		a.internetAuto = &internetAutoState{}
	}
	auto := a.internetAuto
	if !auto.loadedLimit {
		auto.loadedLimit = true
		if a.dir != "" && !a.testMode {
			var v tunnelLimit
			if data, err := os.ReadFile(a.limitPath()); err == nil && json.Unmarshal(data, &v) == nil && v.Count > 0 && v.Count <= 3 && v.Until.Before(time.Now().Add(61*time.Minute)) && v.Until.After(time.Now().Add(-time.Hour)) {
				auto.limit = v
			}
		}
	}
	return &auto.limit
}
func (a *App) throttleLocked(now time.Time) time.Time {
	l := a.limitLocked()
	if now.Before(l.Until) {
		return l.Until
	}
	if now.Sub(l.Until) > time.Hour {
		l.Count = 0
	}
	l.Count = min(l.Count+1, 3)
	l.Until = now.Add((15 * time.Minute) << (l.Count - 1))
	b, _ := json.Marshal(l)
	if a.dir != "" && !a.testMode && atomicFile(a.limitPath(), b) != nil {
		a.integration.trace.record("429 대기 시간 파일 저장 실패 · 실행 중에만 유지")
	}
	a.integration.trace.record("HTTP 429 · 다음 시도 " + l.Until.Format("15:04:05"))
	return l.Until
}
func (a *App) clearThrottleLocked() {
	l := a.limitLocked()
	if l.Count > 0 {
		*l = tunnelLimit{}
		if a.dir != "" && !a.testMode {
			_ = os.Remove(a.limitPath())
		}
	}
}
func (a *App) limitTextLocked(now time.Time) string {
	l := a.limitLocked()
	if !now.Before(l.Until) {
		return ""
	}
	seconds := int((l.Until.Sub(now) + time.Second - 1) / time.Second)
	action := "자동 재시도까지"
	if a.internetAuto.Paused {
		action = "자동 연결 끔 · 제한 종료까지"
	}
	return fmt.Sprintf("HTTP 429 · 요청 제한 · %s %02d:%02d", action, seconds/60, seconds%60)
}

// Keep an issued URL while the child is alive. Do not publish before validation.
func (a *App) waitLimitedProbe(ctx context.Context) bool {
	a.mu.Lock()
	until := a.throttleLocked(time.Now())
	a.internetAuto.Attempt = until
	a.mu.Unlock()
	select {
	case <-ctx.Done():
		return false
	case <-time.After(time.Until(until)):
		return true
	}
}
