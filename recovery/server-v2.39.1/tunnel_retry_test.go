package main

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestTunnelLogDrain(t *testing.T) {
	urls := make(chan string, 1)
	done := make(chan struct{})
	go func() {
		scanTunnel(strings.NewReader("https://api.trycloudflare.com https://test-one.trycloudflare.com\n"+strings.Repeat("https://test-one.trycloudflare.com log line\n", 50000)), urls)
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("blocked")
	}
	if len(urls) != 1 || <-urls != "https://test-one.trycloudflare.com" {
		t.Fatal("endpoint")
	}
}
func TestTunnelRecovery(t *testing.T) {
	a := fixture(t)
	a.integration.TunnelSession = "valid"
	a.state.Integration.Connection.GitHubToken = "fake"
	endpoint := "https://test-only.trycloudflare.com"
	a.state.Integration.Connection.PublicURL = endpoint
	probes, puts := 0, 0
	a.client = &http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
		code, body := 200, "{}"
		if r.URL.Host == "api.github.com" {
			if probes != 3 {
				t.Fatal("unverified publication")
			}
			if r.Method == "PUT" {
				puts++
				if puts == 1 {
					code = 503
				}
			}
		} else {
			if r.URL.Host != "test-only.trycloudflare.com" {
				t.Fatal("unexpected host")
			}
			probes++
			switch probes {
			case 1:
				code = 502
			case 2:
				body = `{"application":"wanryotalk","session":"old"}`
			default:
				body = `{"application":"wanryotalk","session":"valid"}`
			}
		}
		return &http.Response{StatusCode: code, Body: io.NopCloser(strings.NewReader(body)), Header: http.Header{}}, nil
	})}
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	if err := a.connectExternal(ctx, endpoint, "pages"); err != nil || puts != 2 {
		t.Fatal(err, puts)
	}
	cancel()
	if err := a.connectExternal(ctx, endpoint, "pages"); err == nil || puts != 2 {
		t.Fatal("cancel")
	}
}
func TestTunnelHealthRecovery(t *testing.T) {
	a := fixture(t)
	a.integration.TunnelSession = "live"
	a.internetAuto = &internetAutoState{Attempt: time.Now().Add(-time.Hour)}
	probes := 0
	a.client = &http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
		probes++
		code, body := 502, ""
		if probes == 3 {
			code = 200
			body = `{"application":"wanryotalk","session":"live"}`
		}
		if probes == 4 && a.desktopSnapshot().Connection != "외부 접속 연결됨" {
			t.Error("not recovered")
		}
		return &http.Response{StatusCode: code, Body: io.NopCloser(strings.NewReader(body)), Header: http.Header{}}, nil
	})}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	msg := a.watchExternal(ctx, "https://test-only.trycloudflare.com", time.Millisecond, time.Millisecond)
	if !strings.Contains(msg, "502") || probes != 6 || time.Since(a.internetAuto.Attempt) > time.Minute {
		t.Fatal(msg, probes)
	}
	cancel()
	if a.watchExternal(ctx, "https://test-only.trycloudflare.com", time.Hour, time.Hour) != "" || probes != 6 {
		t.Fatal("manual stop ignored")
	}
}
