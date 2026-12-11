package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"sync/atomic"
	"testing"
)

func TestBackupSetsBrowser(t *testing.T) {
	if os.Getenv("BACKUP_BROWSER") != "1" {
		t.Skip("optional real browser backup screen")
	}
	a, remote := setupSegmentedBackup(t)
	var holdVerify atomic.Bool
	continueVerify := make(chan struct{}, 1)
	a.client.Transport = transportFunc(func(r *http.Request) (*http.Response, error) {
		if r.Method == "GET" && strings.Contains(r.URL.Path, "/releases/assets/") && r.Header.Get("Accept") == "application/octet-stream" && holdVerify.Swap(false) {
			select {
			case <-continueVerify:
			case <-r.Context().Done():
				return nil, r.Context().Err()
			}
		}
		return remote.roundTrip(r)
	})
	owner := adminCookie(a)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/audit/hold-backup-verify" {
			if r.URL.Query().Get("enable") == "1" {
				holdVerify.Store(true)
			} else {
				continueVerify <- struct{}{}
			}
			w.WriteHeader(204)
			return
		}
		if r.URL.Path == "/audit/backup-failure" {
			remote.mu.Lock()
			remote.failPatch = r.URL.Query().Get("enable") == "1"
			remote.mu.Unlock()
			w.WriteHeader(204)
			return
		}
		a.ServeHTTP(w, r)
	}))
	defer srv.Close()
	cfg, _ := json.Marshal(map[string]any{"cookie": map[string]string{"name": owner.Name, "value": owner.Value}})
	cmd := exec.Command("node", "audit/browser-backup-sets-v1.4.88.cjs", srv.URL, string(cfg))
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if e := cmd.Run(); e != nil {
		select {
		case continueVerify <- struct{}{}:
		default:
		}
		t.Fatal(e)
	}
}
