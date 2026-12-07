package main

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"github.com/xuri/excelize/v2"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func unifiedFixture167(t *testing.T) *App {
	a := completedSplitOverviewFixture(t)
	for i := range a.state.ShippingRecords {
		r := &a.state.ShippingRecords[i]
		r.Project.SpecialInstructions = "공통 주의사항\n공통 두번째 메모"
		r.Project.AdditionalInstructions = "공통 주의사항\n추가 주의사항"
		r.Memo = fmt.Sprintf("%d차 고유 메모", i+1)
		r.Project.Photos = []Photo{a.state.ShippingRecords[0].Photos[i]}
	}
	return a
}
func TestUnified167ProjectionNoWritesAndNoDuplicateNotesPhotos(t *testing.T) {
	a := unifiedFixture167(t)
	before := jsonRaw(a.state)
	u := unifiedShipment(a.state.ShippingRecords, func(p Photo) ([]byte, error) { return shippingExportPhoto(a.dir, p) })
	if len(u.Inspections) != 3 || len(u.Record.Photos) != 5 || len(u.SpecialPhotos) != 1 || len(u.Record.Project.Photos) != 1 || u.Record.DeliveryNumber != 0 {
		t.Fatal("wrong unified counts", len(u.Inspections), len(u.SpecialPhotos))
	}
	if len(u.Notes) != 5 || strings.Count(strings.Join(u.Notes, "\n"), "공통 주의사항") != 1 {
		t.Fatal(u.Notes)
	}
	if !bytes.Equal(before, jsonRaw(a.state)) {
		t.Fatal("projection mutated snapshots")
	}
	w := call(a, "GET", "/shipping-archive-admin/"+a.state.ShippingRecords[0].ID, nil, adminCookie(a))
	body := w.Body.String()
	if w.Code != 200 || strings.Count(body, "공통 주의사항") != 1 || strings.Count(body, `alt="특이사항 사진"`) != 1 || strings.Count(body, "data-unified-inspection") != 3 || strings.Contains(body, "data-split-lot=") {
		t.Fatal("not a single unified body", w.Code)
	}
	if !bytes.Equal(before, jsonRaw(a.state)) {
		t.Fatal("GET changed records")
	}
}
func TestUnified167SingleAndBulkWorkbook(t *testing.T) {
	a := unifiedFixture167(t)
	before := jsonRaw(a.state)
	read := func(p Photo) ([]byte, error) { return shippingExportPhoto(a.dir, p) }
	out := t.TempDir()
	_, books, warnings, e := buildShippingExport(context.Background(), out, a.state.ShippingRecords, time.Now(), read, nil, shippingExportLimits{Single: true, Records: 40, PhotoBytes: 24 << 20})
	if e != nil || books != 1 || warnings != 0 {
		t.Fatal(e, books, warnings)
	}
	f, e := excelize.OpenFile(filepath.Join(out, "export.xlsx"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	if len(f.GetSheetList()) != 1 {
		t.Fatal("separate lot sheets", f.GetSheetList())
	}
	sheet := f.GetSheetList()[0]
	rows, _ := f.GetRows(sheet)
	text := fmt.Sprint(rows)
	for _, s := range []string{"1차 출고", "2차 출고", "1차 가상 검사자", "2차 가상 검사자", "2026.11.30", "2026.12.02", "1차 고유 메모", "2차 고유 메모"} {
		if !strings.Contains(text, s) {
			t.Fatal("missing evidence", s)
		}
	}
	if strings.Count(text, "공통 주의사항") != 1 {
		t.Fatal("repeated note")
	}
	cells, _ := f.GetPictureCells(sheet)
	if len(cells) != 6 {
		t.Fatal("missing or duplicated embedded pictures", len(cells))
	}
	// Full archive export also has just one detail sheet for this split order.
	bulk := t.TempDir()
	if _, _, _, e = buildShippingExport(context.Background(), bulk, a.state.ShippingRecords, time.Now(), read, nil, shippingExportLimits{Records: 40, PhotoBytes: 24 << 20}); e != nil {
		t.Fatal(e)
	}
	z, e := zip.OpenReader(filepath.Join(bulk, "export.zip"))
	if e != nil {
		t.Fatal(e)
	}
	defer z.Close()
	found := false
	for _, entry := range z.File {
		if strings.HasSuffix(entry.Name, ".xlsx") && strings.Contains(entry.Name, "출하상세") {
			r, _ := entry.Open()
			b, _ := io.ReadAll(r)
			r.Close()
			book, err := excelize.OpenReader(bytes.NewReader(b))
			if err != nil {
				t.Fatal(err)
			}
			if len(book.GetSheetList()) != 2 {
				t.Fatal("bulk split sheets not combined", book.GetSheetList())
			}
			book.Close()
			found = true
		}
	}
	if !found {
		t.Fatal("monthly workbook missing")
	}
	if !bytes.Equal(before, jsonRaw(a.state)) {
		t.Fatal("export mutated source")
	}
}

func TestUnified167ActualExportJobUsesOneSheet(t *testing.T) {
	a := unifiedFixture167(t)
	j, records, start, e := a.newShippingExportLocked("", token(), a.state.ShippingRecords[0].ID)
	if e != nil || !start || j.Total != 1 {
		t.Fatal(e, start)
	}
	defer os.RemoveAll(j.Dir)
	a.runShippingExport(j, records)
	if j.State != "ready" || !strings.HasSuffix(j.FileName, ".xlsx") {
		t.Fatal(j.State, j.Message)
	}
	book, e := excelize.OpenFile(filepath.Join(j.Dir, "export.xlsx"))
	if e != nil {
		t.Fatal(e)
	}
	defer book.Close()
	if len(book.GetSheetList()) != 1 {
		t.Fatal("job still exports per-lot sheets", book.GetSheetList())
	}
}
func TestUnified167DifferentCyclesAndOrdersNotMixed(t *testing.T) {
	a := unifiedFixture167(t)
	r := a.state.ShippingRecords[0]
	other := r
	other.Project.Number = r.Project.Number
	other.Project.ID += 100
	other.ID = token()
	records := []ShippingRecord{r, other}
	if len(unifiedExportGroups(records, nil)) != 2 {
		t.Fatal("different order IDs mixed")
	}
	other = r
	other.DeliveryGroup = token()
	if len(unifiedExportGroups([]ShippingRecord{r, other}, nil)) != 2 {
		t.Fatal("different inspection cycles mixed")
	}
}
