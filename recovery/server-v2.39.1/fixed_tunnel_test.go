package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFixedTunnelSessionAndHost(t *testing.T) {
	a := fixture(t)
	a.testMode = false
	a.state.Integration.Connection.PublicURL = fixedOrigin
	a.integration.TunnelSession = "mine"
	a.client = &http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.String() != fixedOrigin+"/ready-fixed" {
			t.Fatal("unexpected probe")
		}
		w := httptest.NewRecorder()
		a.ServeHTTP(w, r)
		return w.Result(), nil
	})}
	if why := a.probeAddress(context.Background(), fixedOrigin, "private", "mine"); why != "" {
		t.Fatal(why)
	}
	if a.probeAddress(context.Background(), fixedOrigin, "private", "other") == "" {
		t.Fatal("foreign session")
	}
	for _, u := range []string{"http://" + fixedHost, fixedOrigin + ".invalid", fixedOrigin + ":8080", "https://other.alphaworkapp.com"} {
		if validBrowserReconnectOrigin(u) {
			t.Fatal(u)
		}
	}
	if !validBrowserReconnectOrigin(fixedOrigin) {
		t.Fatal("reconnect")
	}
	a.state.Integration.Connection.PublicURL = ""
	if a.probeAddress(context.Background(), fixedOrigin, "private", "mine") == "" {
		t.Fatal("disconnected")
	}
}
