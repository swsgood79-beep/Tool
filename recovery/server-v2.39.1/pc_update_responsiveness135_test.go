package main

import (
	"bytes"
	"context"
	"encoding/json"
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
		if calls.Add(1) == 1 {
			close(entered)
			<-release
		}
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
	if calls.Load() != 3 || u.snapshot().Busy || !strings.Contains(u.snapshot().Message, "503") {
		t.Fatal(calls.Load(), u.snapshot())
	}
}

func TestPCUpdateManualBypassesStaleBranch135(t *testing.T) {
	u := pcTestUpdater(t, pcTestZIP(t, []string{"AlphaWorkComplete-Recovered.exe"}, pcTestPE()), pcTestPE())
	next := u.manifest
	stale := next
	stale.Version = releaseVersion
	stale.URL = pcUpdateBase + "AlphaWorkComplete-Recovered-Windows-x64-v" + releaseVersion + ".zip"
	commit := strings.Repeat("a", 40)
	var branch, head, pinned int
	u.view.Available = false
	u.client.Transport = pcTestTransport(func(r *http.Request) (*http.Response, error) {
		var value any
		switch {
		case r.URL.Host == "api.github.com":
			head++
			value = map[string]any{"ref": "refs/heads/recovery-v2.39.1", "object": map[string]string{"sha": commit, "type": "commit"}}
		case strings.Contains(r.URL.Path, "/"+commit+"/"):
			pinned++
			value = next
		default:
			branch++
			value = stale
		}
		data, _ := json.Marshal(value)
		return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(data))}, nil
	})
	u.check(context.Background())
	if u.snapshot().Available {
		t.Fatal("stale fixture did not reproduce delayed update")
	}
	u.checkInteractive(context.Background())
	if v := u.snapshot(); !v.Available || v.Version != next.Version || v.Busy {
		t.Fatal(v)
	}
	if branch != 1 || head != 1 || pinned != 1 {
		t.Fatal(branch, head, pinned)
	}
}

func TestPCUpdateManualHeadFailureFallback135(t *testing.T) {
	for _, sha := range []string{"", "../bad", strings.Repeat("A", 40), strings.Repeat("a", 39)} {
		u := newPCUpdater()
		u.client.Transport = pcTestTransport(func(r *http.Request) (*http.Response, error) {
			data, _ := json.Marshal(map[string]any{"ref": "refs/heads/recovery-v2.39.1", "object": map[string]string{"type": "commit", "sha": sha}})
			return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(data))}, nil
		})
		if _, e := u.latestManifestURL(context.Background()); e == nil {
			t.Fatal("untrusted revision", sha)
		}
	}
	u := pcTestUpdater(t, pcTestZIP(t, []string{"AlphaWorkComplete-Recovered.exe"}, pcTestPE()), pcTestPE())
	existing := u.client.Transport
	u.client.Transport = pcTestTransport(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host == "api.github.com" {
			return &http.Response{StatusCode: 403, Body: io.NopCloser(strings.NewReader("synthetic rate limit"))}, nil
		}
		return existing.RoundTrip(r)
	})
	u.checkInteractive(context.Background())
	if v := u.snapshot(); !v.Available || v.Busy {
		t.Fatal("API failure blocked existing valid update", v)
	}
}

func TestPCUpdateUnavailableHeadDoesNotClaimLatest135(t *testing.T) {
	u := pcTestUpdater(t, pcTestZIP(t, []string{"AlphaWorkComplete-Recovered.exe"}, pcTestPE()), pcTestPE())
	u.manifest.Version = releaseVersion
	u.manifest.URL = pcUpdateBase + "AlphaWorkComplete-Recovered-Windows-x64-v" + releaseVersion + ".zip"
	u.view.Available = false
	existing := u.client.Transport
	u.client.Transport = pcTestTransport(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host == "api.github.com" {
			return nil, errors.New("synthetic blocked API")
		}
		return existing.RoundTrip(r)
	})
	u.checkInteractive(context.Background())
	if v := u.snapshot(); v.Busy || v.Available || !strings.Contains(v.Message, "지연") || strings.HasPrefix(v.Message, "최신 PC 버전") {
		t.Fatal(v)
	}
}
