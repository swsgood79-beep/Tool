package main

import (
	"net/http/httptest"
	"os"
	"os/exec"
	"testing"
)

func TestShippingPreview266(t *testing.T) {
	if os.Getenv("PHOTO266_BROWSER") != "1" {
		t.Skip("mobile Chromium")
	}
	a := fixture(t)
	rec := approveShipment(t, a)
	srv := httptest.NewServer(a)
	defer srv.Close()
	cmd := exec.Command("node", "audit/browser-shipping-preview-266.cjs", srv.URL+"/shipping-records/"+a.state.Board+"/"+rec.ID)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	if n := len(a.state.ShippingRecords[0].Photos); n != 4 {
		t.Fatalf("saved %d photos", n)
	}
}
