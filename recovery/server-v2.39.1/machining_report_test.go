package main

import (
	"bytes"
	"github.com/xuri/excelize/v2"
	"image"
	"image/color"
	"image/jpeg"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func reportPhoto176(t *testing.T) []byte {
	t.Helper()
	im := image.NewRGBA(image.Rect(0, 0, 800, 400))
	for y := 0; y < 400; y++ {
		for x := 0; x < 800; x++ {
			im.Set(x, y, color.RGBA{40, 70, 90, 255})
		}
	}
	var b bytes.Buffer
	if err := jpeg.Encode(&b, im, nil); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}
func TestMachiningReport176(t *testing.T) {
	for part, want := range map[string]string{"TEST-220L-V3#B": "black", "TEST-220L-V3#BL": "plain", "TEST-220L-V3": "plain"} {
		if machiningReportKind(part) != want {
			t.Fatal(part)
		}
	}
	now := time.Date(2026, 12, 8, 1, 2, 3, 0, time.UTC)
	actor := MachiningActor{Name: "시험 작업자"}
	run := MachiningRun{ID: "test-run", Quantity: 2, Started: now.Add(-time.Hour), StartedBy: actor, Completed: &now, CompletedBy: &actor}
	j := MachiningJob{ID: "synthetic", Order: "TEST-ORDER", Project: "가상 프로젝트", Purchase: "TEST-PO", Part: "TEST-220L-V3#B", Required: 4, Cutting: []MachiningRun{run}, MillingFirst: []MachiningRun{run}, Milling: []MachiningRun{run}}
	before := string(jsonRaw(j))
	data, err := buildMachiningReport(j, reportPhoto176(t), now)
	if err != nil {
		t.Fatal(err)
	}
	if string(jsonRaw(j)) != before {
		t.Fatal("report mutated job")
	}
	f, err := excelize.OpenReader(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	sheet := "가공 완료 보고서"
	for cell, want := range map[string]string{"A3": "부분 완료", "B4": "TEST-ORDER", "B6": "TEST-PO", "B7": j.Part, "B8": "220 mm", "B11": "2개", "B12": "2개", "E13": machiningReferenceCaption, "A19": "절단", "A20": "가공 1차", "A21": "가공 2차"} {
		got, e := f.GetCellValue(sheet, cell)
		if e != nil || got != want {
			t.Fatalf("%s got %q want %q: %v", cell, got, want, e)
		}
	}
	pics, err := f.GetPictures(sheet, "E4")
	if err != nil || len(pics) != 1 || !bytes.Equal(pics[0].File, reportPhoto176(t)) {
		t.Fatal("embedded image", err)
	}
	if dest := os.Getenv("REPORT176_XLSX"); dest != "" {
		if err = os.WriteFile(dest, data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	j.Milling = nil
	if _, err = buildMachiningReport(j, reportPhoto176(t), now); err == nil {
		t.Fatal("unfinished report accepted")
	}
	a := fixture(t)
	p := Photo{ID: "synthetic-ref"}
	a.state.MachiningReportPhotos = map[string]Photo{"black": p}
	found := false
	for _, ref := range backupAssets(a.state) {
		if ref.ID == p.ID {
			found = true
		}
	}
	if !found {
		t.Fatal("photo missing in backup")
	}
	if err = a.commitAnnouncement(func(s *State) error { s.MachiningReportPhotos = a.state.MachiningReportPhotos; return nil }); err != nil {
		t.Fatal(err)
	}
	restored, err := newApp(a.dir)
	if err != nil || restored.state.MachiningReportPhotos["black"].ID != p.ID {
		t.Fatal("photo reference restart", err)
	}
}

func TestMachiningReportHTTP176(t *testing.T) {
	a := fixture(t)
	owner := adminCookie(a)
	worker, _ := machiningWorker(t, a, "reportworker")
	now := time.Now()
	a.state.MachiningJobs = []MachiningJob{{ID: "report-job", Part: "TEST-220L-V3#B", Required: 2, Workflow: 2, Milling: []MachiningRun{{ID: "r", Quantity: 2, Completed: &now}}}}
	if w := call(a, "GET", "/machining-admin/report.xlsx?id=report-job", nil, owner); w.Code != 409 {
		t.Fatal("missing reference", w.Code)
	}
	data := reportPhoto176(t)
	cipher, err := protect(data)
	if err != nil {
		t.Fatal(err)
	}
	id := token()
	if err = os.MkdirAll(filepath.Join(a.dir, "photos"), 0700); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(a.dir, "photos", id), cipher, 0600); err != nil {
		t.Fatal(err)
	}
	a.state.MachiningReportPhotos = map[string]Photo{"black": {ID: id}}
	w := call(a, "GET", "/machining-admin/report.xlsx?id=report-job", nil, owner)
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	if _, err = excelize.OpenReader(bytes.NewReader(w.Body.Bytes())); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/machining-admin/report.xlsx?id=report-job", "/machining-admin/report-photos", "/machining-admin/report-photo?kind=black"} {
		if w := call(a, "GET", path, nil, worker); w.Code == 200 {
			t.Fatal("worker accessed", path)
		}
	}
}
