package main

import (
	"fmt"
	"net/http/httptest"
	"os"
	"os/exec"
	"testing"
)

func TestMachiningUrgentMarkerBrowser242(t *testing.T) {
	if os.Getenv("MACHINING242_BROWSER") != "1" {
		t.Skip("optional Chromium synthetic job list")
	}
	a := fixture(t)
	manager := adminCookie(a)
	worker, _ := machiningWorker(t, a, "urgent-worker")
	a.state.AdminAccounts[len(a.state.AdminAccounts)-1].Name = "가공 담당자 A"
	other, _ := machiningWorker(t, a, "urgent-other")
	a.state.AdminAccounts[len(a.state.AdminAccounts)-1].Name = "가공 담당자 B"
	rows := machiningSampleRows()
	for i := 0; i < 3; i++ {
		rows[i][6] = "AR060-S-0001-360L-V3"
		rows[i][3] = "261204-005"
		rows[i][4] = "조립 1라인"
		rows[i][1] = "2612-00068"
	}
	rows[2][1] = "2612-00069"
	for i := 1; i <= 20; i++ {
		rows = append(rows, []any{"2026-12-18", fmt.Sprintf("2612-%05d", 69+i), "가공사업부", "261205-004", "조립 2라인", "ROBOT-C", fmt.Sprintf("AR090-S-0001-%dL-V3", 360+10*i), "BASE", 4, 0})
	}
	if err := a.importMachining(machiningDraft(t, rows), MachiningActor{}); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(a)
	defer srv.Close()
	cmd := exec.Command("node", "audit/browser-urgent-marker-v1.4.242.cjs", srv.URL, string(jsonRaw(map[string]string{"manager": manager.Value, "worker": worker.Value, "other": other.Value})))
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	} else {
		t.Log(string(out))
	}
}
