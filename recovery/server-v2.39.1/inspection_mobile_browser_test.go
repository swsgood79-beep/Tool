package main

import (
	"context"
	"net/http/httptest"
	"os"
	"os/exec"
	"testing"
)

func TestMobileInspectionApprovalBrowser(t *testing.T) {
	if os.Getenv("INSPECTION_BROWSER") != "1" {
		t.Skip("optional Chromium")
	}
	a := fixture(t)
	p := a.state.Projects[0]
	cookie := adminCookie(a)
	ctx, cancel := context.WithCancel(context.Background())
	a.startDerivedReportWorker(ctx)
	defer func() { cancel(); <-a.reportAsyncDone }()
	srv := httptest.NewServer(a)
	defer srv.Close()
	cfg := map[string]string{"board": a.state.Board, "project": fmtID(p.ID), "submission": p.SettingForm, "cookie": cookie.Name, "value": cookie.Value}
	cmd := exec.Command("node", "audit/browser-inspection-v1.4.183.cjs", srv.URL, string(jsonRaw(cfg)))
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
}
