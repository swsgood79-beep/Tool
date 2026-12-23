package main

import (
	"bytes"
	"compress/gzip"
	"io"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWorkerFast273(t *testing.T) {
	a := fixture(t)
	w := call(a, "GET", "/work/"+a.state.Board+"/shipping-early/1", nil)
	body := w.Body.String()
	if w.Code != 200 || !strings.Contains(w.Header().Get("Cache-Control"), "no-store") || !strings.Contains(body, photoSkin) || !strings.Contains(body, photoCode) || strings.Count(body, "<script ") != 1 || strings.Count(body, "<link rel=\"stylesheet\"") != 1 || strings.Index(body, "shipment-photo-form") > strings.Index(body, "data-shipment-photo-group") {
		t.Fatal("form or assets")
	}
	for path, b := range photoResources {
		req := httptest.NewRequest("GET", "http://127.0.0.1:18791"+path, nil)
		req.Header.Set("Accept-Encoding", "gzip, deflate")
		got := httptest.NewRecorder()
		a.ServeHTTP(got, req)
		if got.Code != 200 || !strings.Contains(got.Header().Get("Cache-Control"), "immutable") {
			t.Fatal("cache", path)
		}
		z, e := gzip.NewReader(got.Body)
		if e != nil {
			t.Fatal(e)
		}
		data, e := io.ReadAll(z)
		if e != nil || !bytes.Equal(data, b.raw) || bytes.Contains(data, []byte(a.state.Board)) {
			t.Fatal("unsafe resource")
		}
		t.Log(path, "bytes", len(data), "gzip", len(b.compressed))
	}
	if strings.Contains(call(a, "GET", "/shipping-photo-admin/1", nil, adminCookie(a)).Body.String(), photoCode) {
		t.Fatal("admin changed")
	}
}
