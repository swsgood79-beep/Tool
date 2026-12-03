package main

import (
	"net/http/httptest"
	"os"
	"os/exec"
	"testing"
)

func TestShippingMaterials157Browser(t *testing.T) {
	if os.Getenv("SHIPPING_MATERIALS157_BROWSER") != "1" {
		t.Skip("optional shipment table contrast in actual Chromium")
	}
	a := exportFixture(t)
	cookie := adminCookie(a)
	if e := a.commitAnnouncement(func(s *State) error {
		r := &s.ShippingRecords[0]
		r.Project.Name = "가상 프로젝트 6축"
		r.Project.SuppliedMaterials = "사급품 수령"
		r.Receipts = []MaterialReceipt{{"모터", "가상 제조사", "TEST-MOTOR-01", "2"}, {"모터", "가상 제조사", "TEST-MOTOR-02", "2"}, {"드라이브", "가상 제조사", "TEST-DRIVE-01", "2"}}
		return nil
	}); e != nil {
		t.Fatal(e)
	}
	before := string(jsonRaw(a.state))
	server := httptest.NewServer(a)
	defer server.Close()
	cfg := map[string]any{"cookie": map[string]string{"name": cookie.Name, "value": cookie.Value}, "board": a.state.Board, "record": a.state.ShippingRecords[0].ID}
	cmd := exec.Command("node", "audit/browser-shipping-materials-v1.4.157.cjs", server.URL, string(jsonRaw(cfg)))
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if e := cmd.Run(); e != nil {
		t.Fatal(e)
	}
	if before != string(jsonRaw(a.state)) {
		t.Fatal("read-only theme checks changed stored data")
	}
}
