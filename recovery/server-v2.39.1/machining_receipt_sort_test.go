package main

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"os/exec"
	"testing"
	"time"
)

func TestMachiningReceiptSortBrowser241(t *testing.T) {
	if os.Getenv("RECEIPT241_BROWSER") != "1" {
		t.Skip("optional Chromium synthetic receipts")
	}
	a := fixture(t)
	owner := adminCookie(a)
	worker, _ := machiningWorker(t, a, "receipt-sort-worker")
	start := time.Date(2026, 12, 9, 19, 0, 0, 0, kst)
	for n := 0; n < 24; n++ {
		j := MachiningJob{ID: fmt.Sprintf("job-%02d", n), Order: fmt.Sprintf("TEST-%02d", n), Part: fmt.Sprintf("TEST-S/P-0001-%dL-V3", 220+n*10),
			Project: "테스트", Purchase: fmt.Sprintf("PO-%02d", n), Required: 2, Workflow: 2, Revision: 1, Missing: n == 3}
		stamp := start.Add(time.Duration(n) * time.Minute)
		m := MachiningRun{ID: token(), Started: start, Completed: &start, Quantity: 2, ReceiptAt: &stamp}
		if n == 3 {
			// Most recent confirmation is the first run. It crosses midnight in Korea.
			newest := start.Add(5*time.Hour + 9*time.Second).UTC()
			first := m
			first.ID, first.Quantity, first.ReceiptAt = token(), 1, &newest
			m.Quantity = 1
			j.Milling = append(j.Milling, first)
		}
		if n == 4 {
			m.ReceiptAt = nil
		}
		j.Milling = append(j.Milling, m)
		a.state.MachiningJobs = append(a.state.MachiningJobs, j)
	}
	before, _ := json.Marshal(a.state)
	server := httptest.NewServer(a)
	defer server.Close()
	cfg := map[string]map[string]string{"admin": {"name": owner.Name, "value": owner.Value}, "worker": {"name": worker.Name, "value": worker.Value}}
	cmd := exec.Command("node", "audit/browser-receipt-sort-v1.4.241.cjs", server.URL, string(jsonRaw(cfg)))
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	after, _ := json.Marshal(a.state)
	if string(before) != string(after) {
		t.Fatal("sorting changed stored records")
	}
}
