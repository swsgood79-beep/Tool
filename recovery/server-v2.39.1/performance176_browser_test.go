package main

import (
	"context"
	"net/http/httptest"
	"os"
	"os/exec"
	"testing"
)

func TestPerformance176Browser(t *testing.T) {
	if os.Getenv("PERF176_BROWSER") != "1" {
		t.Skip("optional Chromium")
	}
	a := fixture(t)
	worker, _ := machiningWorker(t, a, "perfworker")
	if err := a.importMachining(machiningDraft(t, machiningSampleRows()), MachiningActor{Name: "시험 관리자"}); err != nil {
		t.Fatal(err)
	}
	p := a.state.Projects[0]
	if err := a.requestInspection(p.ID, "setting", "가상 작업자", p.SettingForm, p.CombinedForm); err != nil {
		t.Fatal(err)
	}
	owner := adminCookie(a)
	ctx, cancel := context.WithCancel(context.Background())
	a.startDerivedReportWorker(ctx)
	defer func() { cancel(); <-a.reportAsyncDone }()
	srv := httptest.NewServer(a)
	defer srv.Close()
	cfg := map[string]any{"photo": reportPhoto176(t), "worker": map[string]string{"name": worker.Name, "value": worker.Value}, "admin": map[string]string{"name": owner.Name, "value": owner.Value}}
	cmd := exec.Command("node", "audit/browser-performance-v1.4.176.cjs", srv.URL, string(jsonRaw(cfg)))
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
}
