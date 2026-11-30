package main

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestPCUpdateCheckFeedbackAndDeadline135(t *testing.T) {
	u := newPCUpdater()
	ctx, cancel := context.WithCancel(context.Background())
	entered := make(chan struct{})
	u.client.Transport = pcTestTransport(func(r *http.Request) (*http.Response, error) {
		deadline, ok := r.Context().Deadline()
		if !ok || time.Until(deadline) > pcUpdateCheckTimeout {
			t.Error("manifest request has no bounded deadline")
		}
		if r.URL.Query().Get("t") == "" || r.Header.Get("Cache-Control") != "no-cache" {
			t.Error("fresh manifest request required")
		}
		close(entered)
		<-r.Context().Done()
		return nil, r.Context().Err()
	})
	done := make(chan struct{})
	go func() { u.check(ctx); close(done) }()
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("check did not start")
	}
	v := u.snapshot()
	if !v.Busy || !v.Checking || v.buttonLabel() != "새 버전 확인 중…" {
		t.Fatal(v)
	}
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("cancelled check stayed busy")
	}
	if v = u.snapshot(); v.Busy || v.Checking {
		t.Fatal(v)
	}
	if (pcUpdateView{Busy: true, Percent: 42}).buttonLabel() != "다운로드·설치 준비 42%" {
		t.Fatal("download mislabeled")
	}
	if (pcUpdateView{Available: true, Version: "1.4.999"}).buttonLabel() != "v1.4.999 업데이트" {
		t.Fatal("available mislabeled")
	}
}

func TestPCUpdateImmediateRetryRecoveryAndStop135(t *testing.T) {
	u := pcTestUpdater(t, pcTestZIP(t, []string{"AlphaWorkComplete-Recovered.exe"}, pcTestPE()), pcTestPE())
	success := u.client.Transport
	var calls atomic.Int32
	checked := make(chan struct{}, 8)
	u.client.Transport = pcTestTransport(func(r *http.Request) (*http.Response, error) {
		n := calls.Add(1)
		checked <- struct{}{}
		if n == 1 {
			return nil, errors.New("synthetic offline")
		}
		return success.RoundTrip(r)
	})
	// A failed initial network request must not leave a five-minute retry gap.
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { u.runChecks(ctx, 20*time.Millisecond); close(done) }()
	for i := 0; i < 2; i++ {
		select {
		case <-checked:
		case <-time.After(time.Second):
			cancel()
			t.Fatal("immediate/retry check missing")
		}
	}
	deadline := time.Now().Add(time.Second)
	for !u.snapshot().Available || u.snapshot().Busy {
		if time.Now().After(deadline) {
			cancel()
			t.Fatal(u.snapshot())
		}
		time.Sleep(time.Millisecond)
	}
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("poller did not stop")
	}
	if pcUpdateCheckInterval > 30*time.Second || pcUpdateCheckTimeout > 8*time.Second {
		t.Fatal("slow production check settings")
	}
}

func TestPCUpdatePollingNeverOverlapsDownload135(t *testing.T) {
	u := newPCUpdater()
	if !u.begin("synthetic download", false) {
		t.Fatal("cannot begin")
	}
	u.client.Transport = pcTestTransport(func(*http.Request) (*http.Response, error) {
		t.Error("check overlapped download")
		return &http.Response{StatusCode: 500, Body: io.NopCloser(strings.NewReader(""))}, nil
	})
	u.check(context.Background())
	if v := u.snapshot(); !v.Busy || v.Checking || v.Message != "synthetic download" {
		t.Fatal(v)
	}
}

func TestPCUpdateManualJoinsInFlight135(t *testing.T) {
	u := newPCUpdater()
	entered := make(chan struct{})
	release := make(chan struct{})
	var calls atomic.Int32
	u.client.Transport = pcTestTransport(func(r *http.Request) (*http.Response, error) {
		calls.Add(1)
		close(entered)
		<-release
		return &http.Response{StatusCode: 503, Body: io.NopCloser(strings.NewReader("synthetic unavailable"))}, nil
	})
	automatic := make(chan struct{})
	go func() { u.check(context.Background()); close(automatic) }()
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("not entered")
	}
	manual := make(chan struct{})
	go func() { u.checkInteractive(context.Background()); close(manual) }()
	select {
	case <-manual:
		t.Fatal("manual check silently returned before automatic result")
	case <-time.After(40 * time.Millisecond):
	}
	close(release)
	select {
	case <-manual:
	case <-time.After(time.Second):
		t.Fatal("manual result missing")
	}
	<-automatic
	if calls.Load() != 1 || u.snapshot().Busy || !strings.Contains(u.snapshot().Message, "503") {
		t.Fatal(calls.Load(), u.snapshot())
	}
}
