package main

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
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

func TestMachiningERPRange194(t *testing.T) {
	a := fixture(t)
	owner := adminCookie(a)
	worker, _ := machiningWorker(t, a, "erp194-worker")
	const settingsLink = "/machining-admin/erp-settings#erp-db-sync-form"
	for _, tt := range []struct {
		path    string
		isOwner bool
	}{
		{"/machining", false},
		{"/machining-admin", true},
	} {
		cookie := worker
		if tt.isOwner {
			cookie = owner
		}
		w := call(a, "GET", tt.path, nil, cookie)
		if w.Code != 200 || !strings.Contains(w.Body.String(), "machining-erp-period") ||
			strings.Contains(w.Body.String(), settingsLink) != tt.isOwner {
			t.Fatalf("wrong range controls for %s: HTTP %d", tt.path, w.Code)
		}
	}
	cfg := ERPDBSyncConfig{Enabled: true, Folder: `C:\ERP-TEST-FOLDER`, From: "2026-11-01", To: "2026-12-31"}
	if err := atomicFile(filepath.Join(a.dir, "erp-db-sync.json"), jsonRaw(cfg)); err != nil {
		t.Fatal(err)
	}
	w := call(a, "GET", "/machining/status", nil, worker)
	var status struct {
		Query map[string]any `json:"erp_query"`
	}
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &status) != nil ||
		len(status.Query) != 3 || status.Query["from"] != cfg.From ||
		status.Query["to"] != cfg.To || status.Query["enabled"] != true ||
		strings.Contains(w.Body.String(), "ERP-TEST-FOLDER") {
		t.Fatalf("wrong public query scope: HTTP %d", w.Code)
	}
	if os.Getenv("ERP194_BROWSER") != "1" {
		return
	}
	a.erpDBProbe = func(context.Context, string) ERPDBReport { return dbSyncSample() }
	a.syncERPDB(context.Background())
	srv := httptest.NewServer(a)
	defer srv.Close()
	cookies := map[string]map[string]string{
		"worker": {"name": worker.Name, "value": worker.Value},
		"admin":  {"name": owner.Name, "value": owner.Value},
	}
	cmd := exec.Command("node", "audit/browser-erp-period-v1.4.194.cjs", srv.URL, string(jsonRaw(cookies)))
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
}
