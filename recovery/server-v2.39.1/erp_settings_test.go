package main

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestERPSettings168(t *testing.T) {
	a := fixture(t)
	owner := adminCookie(a)
	before, _ := json.Marshal(a.state)
	w := call(a, "GET", "/machining-admin", nil, owner)
	if w.Code != 200 {
		t.Fatal(w.Code)
	}
	for _, s := range []string{"ERP DB 자동 연결", "ERP 엑셀 가져오기", "erp-db-check-v1.4.133.js", "ERP 검사성적서 엑셀"} {
		if strings.Contains(w.Body.String(), s) {
			t.Fatal("settings remain in machining", s)
		}
	}
	for _, s := range []string{"machining-orders", "작업 기록 엑셀용 CSV", "machining-worker-preview"} {
		if !strings.Contains(w.Body.String(), s) {
			t.Fatal("work missing", s)
		}
	}
	w = call(a, "GET", "/machining-admin/erp-settings", nil, owner)
	for _, s := range []string{"ERP DB 자동 연결", "ERP 엑셀 가져오기", "erp-db-check-v1.4.133.js", "erp-db-sync-form", "DB 진단 · 발주 미리보기"} {
		if w.Code != 200 || !strings.Contains(w.Body.String(), s) {
			t.Fatal("missing setting", w.Code, s)
		}
	}
	if strings.Contains(w.Body.String(), "machining-v1.4.119.js") {
		t.Fatal("work script loaded on settings page")
	}
	w = call(a, "GET", "/", nil, owner)
	if !strings.Contains(w.Body.String(), "/machining-admin/erp-settings") {
		t.Fatal("missing owner entry")
	}
	after, _ := json.Marshal(a.state)
	if string(before) != string(after) {
		t.Fatal("GET changed state")
	}
	worker, _ := machiningWorker(t, a, "erp168-worker")
	if w = call(a, "GET", "/machining-admin/erp-settings", nil, worker); w.Code != 403 {
		t.Fatal("worker allowed", w.Code)
	}
	if os.Getenv("ERP168_BROWSER") != "1" {
		return
	}
	srv := httptest.NewServer(a)
	defer srv.Close()
	cfg := map[string]any{"admin": map[string]string{"name": owner.Name, "value": owner.Value}}
	cmd := exec.Command("node", "audit/browser-erp-settings-v1.4.168.cjs", srv.URL, string(jsonRaw(cfg)))
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
}
