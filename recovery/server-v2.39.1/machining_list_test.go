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

func TestMachiningList175Browser(t *testing.T) {
	if os.Getenv("LIST175_BROWSER") != "1" {
		t.Skip("optional Chromium synthetic list")
	}
	a := fixture(t)
	worker, _ := machiningWorker(t, a, "list-worker")
	owner := adminCookie(a)
	rows := [][]any{}
	for i := 0; i < 45; i++ {
		part := fmt.Sprintf("AR160-S/P-0001-%dL-V3", 365+i*10)
		if i == 1 {
			part = "AR160-S/P-0001-1965L-V3"
		}
		if i == 2 {
			part = "AR160-S/P-0001-1965L-V3"
		}
		if i == 3 {
			part = "UNKNOWN-PART"
		}
		due := []string{"2026-12-15", "2026-12-09", "", "2026-12-12", "2026-12-10"}[i%5]
		rows = append(rows, []any{due, fmt.Sprintf("TEST-PO-%03d", i), "가공사업부", fmt.Sprintf("TEST-ORDER-%03d", i), fmt.Sprintf("시험 프로젝트 %d", i%3), "AR160-PL1-700-75N-N-V3", part, "BASE", 4, 0})
	}
	// The first purchase and order numbers sort in different directions.
	rows[0][1], rows[1][1] = rows[1][1], rows[0][1]
	// Multiple real source robots for one job must wrap, not widen the whole grid.
	for i := 0; i < 4; i++ {
		extra := append([]any(nil), rows[0]...)
		extra[0] = []string{"2026-12-20", "2026-12-08", "2026-12-15", "2026-12-20"}[i]
		extra[5] = fmt.Sprintf("AR160-S1-700(1100)-20B-N-EL-V3-LONG-%d", i)
		rows = append(rows, extra)
	}
	if e := a.importMachining(machiningDraft(t, rows), MachiningActor{}); e != nil {
		t.Fatal(e)
	}
	now := time.Date(2026, 12, 9, 10, 0, 0, 0, kst)
	for i := range a.state.MachiningJobs {
		j := &a.state.MachiningJobs[i]
		switch j.Order {
		case "TEST-ORDER-004", "TEST-ORDER-006", "TEST-ORDER-007", "TEST-ORDER-009":
			j.Missing = true
		}
		if j.Order == "TEST-ORDER-005" || j.Order == "TEST-ORDER-006" || j.Order == "TEST-ORDER-007" || j.Order == "TEST-ORDER-008" {
			j.Required = 5
		}
		cut := MachiningRun{ID: "list-cut", Quantity: j.Required, Started: now}
		switch j.Order {
		case "TEST-ORDER-004":
			j.Cutting = []MachiningRun{cut}
		case "TEST-ORDER-005", "TEST-ORDER-006", "TEST-ORDER-007", "TEST-ORDER-008":
			cut.Completed = &now
			j.Cutting = []MachiningRun{cut}
			j.MillingFirst = []MachiningRun{{ID: "list-first", Quantity: j.Required, Started: now, Completed: &now}}
			mill := MachiningRun{ID: "list-second", Quantity: j.Required, Started: now, Completed: &now}
			if j.Order == "TEST-ORDER-005" || j.Order == "TEST-ORDER-008" {
				mill.Quantity /= 2
			}
			if j.Order == "TEST-ORDER-007" || j.Order == "TEST-ORDER-008" {
				mill.ReceiptAt = &now
			}
			j.Milling = []MachiningRun{mill}
		}
	}
	before, _ := json.Marshal(a.state)
	srv := httptest.NewServer(a)
	defer srv.Close()
	cfg := map[string]any{"worker": map[string]string{"name": worker.Name, "value": worker.Value}, "admin": map[string]string{"name": owner.Name, "value": owner.Value}}
	cmd := exec.Command("node", "audit/browser-machining-list-v1.4.207.cjs", srv.URL, string(jsonRaw(cfg)))
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if e := cmd.Run(); e != nil {
		t.Fatal(e)
	}
	after, _ := json.Marshal(a.state)
	if string(before) != string(after) {
		t.Fatal("list navigation mutated state")
	}
}
