package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestEarlyShipment158Browser(t *testing.T) {
	if os.Getenv("EARLY158_BROWSER") != "1" {
		t.Skip("optional real browser staged shipment photos")
	}
	a := fixture(t)
	a.state.OwnerName = "가상 관리자"
	cookie := adminCookie(a)
	a.state.Projects = nil
	ids := []int64{}
	for i := 0; i < 4; i++ {
		p := Project{ID: int64(9100 + i), Number: "TEST-" + fmtID(int64(i+1)), Name: "가상 사진 수주", Revision: 1, InfoRevision: 1, ShippingDueDate: "2026-12-05"}
		p.rotate()
		a.state.Projects = append(a.state.Projects, p)
		ids = append(ids, p.ID)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/__approve/") && r.Method == "POST" {
			a.mu.Lock()
			defer a.mu.Unlock()
			id := number(strings.TrimPrefix(r.URL.Path, "/__approve/"))
			p := a.state.project(id)
			if e := a.requestInspection(p.ID, "combined", "가상 작업자", p.SettingForm, p.CombinedForm); e != nil {
				t.Error(e)
				w.WriteHeader(500)
				return
			}
			p = a.state.project(id)
			if e := a.approve(p.ID, "combined", p.Setting.EventID); e != nil {
				t.Error(e)
				w.WriteHeader(500)
				return
			}
			jsonReply(w, map[string]any{"id": a.state.ShippingRecords[len(a.state.ShippingRecords)-1].ID})
			return
		}
		a.ServeHTTP(w, r)
	}))
	defer server.Close()
	cfg := map[string]any{"ids": ids, "board": a.state.Board, "cookie": map[string]string{"name": cookie.Name, "value": cookie.Value}}
	cmd := exec.Command("node", "audit/browser-early-shipping-v1.4.158.cjs", server.URL, string(jsonRaw(cfg)))
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if e := cmd.Run(); e != nil {
		t.Fatal(e)
	}
	if len(a.state.ShippingPhotoDrafts) != 0 || len(a.state.ShippingRecords) != 4 {
		t.Fatal("wrong snapshots")
	}
	for i, r := range a.state.ShippingRecords {
		count := 5
		if i == 3 {
			count = 2
		}
		if len(r.Photos) != count || r.ArchivedAt == nil {
			t.Fatal("merge/archive failed", i, len(r.Photos))
		}
	}
}
