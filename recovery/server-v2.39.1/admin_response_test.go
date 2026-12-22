package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"sync/atomic"
	"testing"
)

func TestAdminResponseBrowser265(t *testing.T) {
	if os.Getenv("ALPHA265_BROWSER") != "1" {
		t.Skip()
	}
	a := fixture(t)
	for i := 0; i < 199; i++ {
		p := Project{ID: a.state.next(), Number: fmt.Sprintf("T-%04d", 1000+i), Name: "시험 수주"}
		p.rotate()
		a.state.Projects = append(a.state.Projects, p)
	}
	c := adminCookie(a)
	var assets, panels atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, ".js") || strings.HasSuffix(r.URL.Path, ".css") {
			assets.Add(1)
		}
		if r.URL.Path == "/orders/panel" {
			panels.Add(1)
		}
		a.ServeHTTP(w, r)
	}))
	defer srv.Close()
	cmd := exec.Command("node", "audit/browser-admin-response-265.cjs", srv.URL, c.Name, c.Value, fmtID(a.state.Projects[0].ID))
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if e := cmd.Run(); e != nil {
		t.Fatal(e)
	}
	t.Log("asset requests", assets.Load(), "orders checks", panels.Load())
}

func TestAdminResponseValidation265(t *testing.T) {
	a := fixture(t)
	c := adminCookie(a)
	fetch := func(cookie *http.Cookie, path, tag string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", "http://127.0.0.1:18791"+path, nil)
		r.Header.Set("User-Agent", "Android WebView AlphaAdminAndroid/1.0.11")
		if cookie != nil {
			r.AddCookie(cookie)
		}
		if tag != "" {
			r.Header.Set("X-Alpha-Panel", tag)
		}
		w := httptest.NewRecorder()
		a.ServeHTTP(w, r)
		return w
	}
	for _, path := range []string{"/mobile-admin", "/projects/" + fmtID(a.state.Projects[0].ID) + "/inspection"} {
		page := fetch(c, path+"?alphaPC="+releaseVersion, "")
		if page.Code != 200 || page.Header().Get("Cache-Control") != "no-store" || !strings.Contains(page.Body.String(), "alphaPC="+releaseVersion) {
			t.Fatal("unexpected page cache", path)
		}
	}
	for _, suffix := range []string{"", "?alphaPC=wrong", "?alphaPC=" + releaseVersion} {
		w := fetch(nil, "/admin-v1.4.105.js"+suffix, "")
		if w.Code != 200 || strings.Contains(w.Header().Get("Cache-Control"), "immutable") != (suffix == "?alphaPC="+releaseVersion) {
			t.Fatal("asset validation", suffix)
		}
	}
	path := "/orders/panel"
	first := fetch(c, path, "")
	tag := first.Header().Get("X-Alpha-Panel")
	if first.Code != 200 || tag == "" || first.Body.Len() == 0 {
		t.Fatal("missing first panel")
	}
	unchanged := fetch(c, path, tag)
	if unchanged.Code != 204 || unchanged.Body.Len() != 0 || unchanged.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("unchanged panel", unchanged.Code)
	}
	denied := fetch(nil, path, tag)
	if denied.Code == 200 || denied.Code == 204 || denied.Header().Get("X-Alpha-Panel") != "" {
		t.Fatal("validation bypassed auth")
	}
	a.state.Projects[0].Name = "변경된 수주"
	changed := fetch(c, path, tag)
	if changed.Code != 200 || changed.Header().Get("X-Alpha-Panel") == tag || !strings.Contains(changed.Body.String(), "변경된 수주") {
		t.Fatal("stale panel")
	}
}
