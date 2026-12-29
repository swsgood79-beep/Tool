package main

import (
	"context"
	"errors"
	"io"
	"net"
	"strings"
	"testing"
)

func TestTunnelDNSFallback(t *testing.T) {
	const host = "alpha-test.trycloudflare.com"
	fired := 0
	failure := &net.DNSError{Name: host, IsNotFound: true}
	dial := func(ctx context.Context, n, a string) (net.Conn, error) {
		if a == "104.16.1.1:443" {
			x, y := net.Pipe()
			y.Close()
			return x, nil
		}
		if a == "proxy:443" {
			return nil, failure
		}
		if a == "other:443" {
			return nil, io.EOF
		}
		return nil, failure
	}
	call := withTunnelDNS(host, dial, func(ctx context.Context, h string) ([]string, error) {
		fired++
		if h != host {
			t.Fatal(h)
		}
		return publicTunnelIPs(strings.NewReader(`{"Status":0,"Answer":[{"Name":"alpha-test.trycloudflare.com.","Type":1,"Data":"127.0.0.1"},{"Name":"alpha-test.trycloudflare.com","Type":1,"Data":"10.1.0.1"},{"Name":"other","Type":1,"Data":"104.16.1.2"},{"Name":"alpha-test.trycloudflare.com","Type":1,"Data":"104.16.1.1"}]}`), host)
	})
	ctx, cancel := context.WithCancel(context.Background())
	c, e := call(ctx, "tcp", host+":443")
	if e != nil || c == nil || fired != 1 {
		t.Fatal(e, fired)
	}
	c.Close()
	for _, addr := range []string{"proxy:443", "other:443", host + ":80"} {
		if _, e = call(ctx, "tcp", addr); e == nil {
			t.Fatal(addr)
		}
	}
	cancel()
	call(ctx, "tcp", host+":443")
	if fired != 1 {
		t.Fatal(fired)
	}
	for _, b := range []string{`{"Status":3}`, `{"Status":0}`, `{}`, `{"Status":0,"Answer":[{"Name":"alpha-test.trycloudflare.com","Type":1,"Data":"127.0.0.1"}]}`} {
		_, e := publicTunnelIPs(strings.NewReader(b), host)
		var failure *tunnelDNSError
		if !errors.As(e, &failure) || !strings.Contains(networkReason(e), "DNS") {
			t.Fatal(e)
		}
	}
}
