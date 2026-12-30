package main

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestTunnel429(t *testing.T) {
	tr := &tunnelTrace{}
	for _, line := range []string{"ERR HTTP 429", "failed to request quick tunnel: status code: 429", "429 Too Many Requests"} {
		var limited bool
		if err := scanIssuance(strings.NewReader(line), make(chan string, 1), tr, &limited); err != nil || !limited {
			t.Fatal(line)
		}
	}
	var limited bool
	scanIssuance(strings.NewReader("https://an-actual-test.trycloudflare.com\nHTTP 429"), make(chan string, 1), tr, &limited)
	if limited || issuanceLimited("HTTP 502") || issuanceLimited("port 429") {
		t.Fatal("false rate limit")
	}
	a := fixture(t)
	now := time.Now()
	deadline := a.throttleLocked(now)
	if deadline.Sub(now) != 15*time.Minute {
		t.Fatal(deadline)
	}
	a.pauseInternetLocked()
	a.resumeInternetLocked()
	a.startTunnel()
	if a.integration.CancelTunnel != nil || !a.desktopSnapshot().ConnectionBlocked {
		t.Fatal("manual bypass")
	}
	b := fixture(t)
	b.dir = a.dir
	if !b.limitLocked().Until.Equal(deadline) {
		t.Fatal("restart bypass")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Millisecond)
	defer cancel()
	b.runInternetAuto(ctx, time.Millisecond, func() { t.Error("unexpected auto start") })
	if b.throttleLocked(deadline).Sub(deadline) != 30*time.Minute {
		t.Fatal("second interval")
	}
	deadline = b.limitLocked().Until
	if b.throttleLocked(deadline).Sub(deadline) != time.Hour {
		t.Fatal("third interval")
	}
	if b.limitTextLocked(b.limitLocked().Until) != "" {
		t.Fatal("expiry")
	}
	b.clearThrottleLocked()
	if b.desktopSnapshot().ConnectionBlocked {
		t.Fatal("success did not reset")
	}
}
