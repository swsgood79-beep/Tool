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
		project := fmt.Sprintf("시험 프로젝트 %d", i%3)
		if i == 10 {
			part = "TEST-BASE-465L-V3-LONG-PART-2026"
			project = "DNC(시험프로젝트) 90축, DNC-2000NJU-HANA-L16_L24 (가공)"
		}
		due := []string{"2026-12-15", "2026-12-09", "", "2026-12-12", "2026-12-10"}[i%5]
		rows = append(rows, []any{due, fmt.Sprintf("TEST-PO-%03d", i), "가공사업부", fmt.Sprintf("TEST-ORDER-%03d", i), project, "AR160-PL1-700-75N-N-V3", part, "BASE", 4, 0})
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

func TestMachiningMobileProjectBrowser213(t *testing.T) {
	if os.Getenv("LIST175_BROWSER") != "1" {
		t.Skip("optional Chromium synthetic list")
	}
	a := fixture(t)
	worker, _ := machiningWorker(t, a, "mobile-project-worker")
	projects := []string{
		"시험 프로젝트 1축",
		"이름이 아주 긴 모바일 표시 확인용 가공 프로젝트 123축 (추가 메모)",
		"축 수가 없는 테스트 프로젝트",
		"",
	}
	for i, project := range projects {
		part := fmt.Sprintf("TEST-S/P-0001-%dL-V3", 220+i*10)
		a.state.MachiningJobs = append(a.state.MachiningJobs, MachiningJob{
			ID: token(), Order: fmt.Sprintf("TEST-213-%d", i), Part: part, Project: project,
			Required: 5, Workflow: 2, Revision: 1,
			Sources: []MachiningSource{{Due: "2026-12-14", Part: part}},
		})
	}
	a.state.MachiningJobs[1].Sources = append(a.state.MachiningJobs[1].Sources,
		MachiningSource{Due: "2026-12-17", Part: a.state.MachiningJobs[1].Part})
	server := httptest.NewServer(a)
	defer server.Close()
	cmd := exec.Command("node", "audit/browser-machining-mobile-project-v1.4.213.cjs",
		server.URL, worker.Name, worker.Value, projects[1])
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
}

func TestMachiningBlackFinishBadgeBrowser(t *testing.T) {
	if os.Getenv("BLACK220_BROWSER") != "1" {
		t.Skip("optional Chromium synthetic list")
	}
	a := fixture(t)
	admin := adminCookie(a)
	worker, _ := machiningWorker(t, a, "black-finish-worker")
	now := time.Now()
	for i, suffix := range []string{"", "#B", "#BL", "#BT", "#N", "#b"} {
		part := fmt.Sprintf("TS060-S/P-0001-%dL-V3%s", 249+i*10, suffix)
		if suffix == "#BL" {
			part = "TS060-S/P-0001-269L-V3-LONG-2026#BL"
		}
		job := MachiningJob{
			ID: token(), Order: fmt.Sprintf("TEST-218-%d", i), Part: part, Project: "가상 가공 시험",
			Required: 2, Workflow: 2, Revision: 1,
			Sources: []MachiningSource{{Due: "2026-12-14", Part: part}},
		}
		switch suffix {
		case "#BL", "#N":
			job.Milling = []MachiningRun{{ID: token(), Quantity: 2, Started: now, Completed: &now}}
		case "#BT", "#b":
			job.MillingFirst = []MachiningRun{{ID: token(), Started: now}}
		case "":
			job.Project = "프로젝트 #B 대조"
			job.Sources[0].Robot = "TEST-ROBOT#B"
		}
		a.state.MachiningJobs = append(a.state.MachiningJobs, job)
	}
	server := httptest.NewServer(a)
	defer server.Close()
	cookies := map[string]map[string]string{
		"admin":  {"name": admin.Name, "value": admin.Value},
		"worker": {"name": worker.Name, "value": worker.Value},
	}
	cmd := exec.Command("node", "audit/browser-machining-black-finish-v1.4.218.cjs", server.URL, string(jsonRaw(cookies)))
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
}
