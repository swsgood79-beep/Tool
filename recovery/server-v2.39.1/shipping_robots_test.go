package main

import (
	"context"
	"github.com/xuri/excelize/v2"
	"io"
	"path/filepath"
	"strings"
	"testing"
)

func TestShippingRobotsArchive(t *testing.T) {
	a := exportFixture(t)
	record := &a.state.ShippingRecords[0]
	record.Project.Number = "A261201-006"
	num := record.Project.Number
	calls := 0
	a.erpDBProbe = func(ctx context.Context, _ string) ERPDBReport {
		calls++
		if !a.mu.TryLock() {
			t.Fatal("locked")
		}
		a.mu.Unlock()
		if ctx.Value(robotOrderKey{}) != num {
			t.Fatal("wrong order")
		}
		return ERPDBReport{Connected: true, Status: "robot_order", RobotLines: []robotLine{{num, "DNC-1", "2"}, {num, "AR-2", "3"}, {num, "DNC-1", "4"}}}
	}
	cookie := adminCookie(a)
	base := "/shipping-archive-admin"
	detail := base + "/" + record.ID
	if strings.Contains(call(a, "GET", base, nil, cookie).Body.String(), "data-robot-url") {
		t.Fatal("list changed")
	}
	page := call(a, "GET", detail, nil, cookie)
	if !strings.Contains(page.Body.String(), detail+"/robot-items") || calls != 0 {
		t.Fatal("detail", page.Code)
	}
	if call(a, "GET", "/shipping-records/bad/"+record.ID+"/robot-items", nil).Code == 200 || calls != 0 {
		t.Fatal("unauthorized")
	}
	w := call(a, "GET", detail+"/robot-items", nil, cookie)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"total":9`) {
		t.Fatal(w.Code)
	}
	a.mu.Lock()
	job, records, start, err := a.newShippingExportLocked("", token(), record.ID)
	a.mu.Unlock()
	if err != nil || !start {
		t.Fatal(err)
	}
	a.runShippingExport(job, records)
	if job.State != "ready" || calls != 1 {
		t.Fatal(job.State, calls)
	}
	f, err := excelize.OpenFile(filepath.Join(job.Dir, "export.xlsx"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	sheet := exportSheetName(1, records[0])
	for addr, expected := range map[string]string{"C12": "DNC-1", "K12": "6", "C13": "AR-2", "K14": "9", "A16": "검사 완료 기록"} {
		v, err := f.GetCellValue(sheet, addr)
		if err != nil || v != expected {
			t.Fatal(addr, v, err)
		}
	}
}
func TestShippingRobotsBatch(t *testing.T) {
	a := fixture(t)
	rs := []ShippingRecord{{}, {}, {}}
	rs[0].Project.Number = "A"
	rs[1].Project.Number = "B"
	rs[2].Project.Number = "A"
	a.erpDBProbe = func(ctx context.Context, _ string) ERPDBReport {
		if len(ctx.Value(robotBatchKey{}).([]string)) != 2 {
			t.Fatal("duplicate")
		}
		cmd := erpDBPowerShellCommand(ctx, "")
		in, _ := io.ReadAll(cmd.Stdin)
		if !strings.Contains(string(in), "$RobotBatch=@('A','B')") || !strings.Contains(string(in), "R.RCVORD_NO IN (") {
			t.Fatal("batch command")
		}
		return ERPDBReport{Connected: true, Status: "robot_order", RobotLines: []robotLine{{"A", "ITEM", "2"}}}
	}
	a.prepareShippingRobots(context.Background(), rs)
	if rs[0].robots.Total != 2 || rs[1].robots.Message != "조회 내역 없음" || rs[2].robots.Total != 2 {
		t.Fatal("batch")
	}
	a.erpDBProbe = func(context.Context, string) ERPDBReport { return ERPDBReport{} }
	a.prepareShippingRobots(context.Background(), rs[1:2])
	if rs[1].robots.Message != "ERP 조회 실패" {
		t.Fatal("failure hidden")
	}
}
