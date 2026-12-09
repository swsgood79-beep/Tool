package main

import (
	"bytes"
	"github.com/xuri/excelize/v2"
	"image"
	"image/color"
	"image/jpeg"
	"os"
	"path/filepath"
	"strings"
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
	data, err := buildMachiningReport(j, reportPhoto176(t))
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
	for cell, want := range map[string]string{"A3": "", "B4": "TEST-ORDER", "B6": "TEST-PO", "B8": j.Part, "B9": "220 mm", "B12": "2개", "A12": "남은 수량", "E13": machiningReferenceCaption, "A17": "절단", "A18": "가공 1차", "A19": "가공 2차"} {
		got, e := f.GetCellValue(sheet, cell)
		if e != nil || got != want {
			t.Fatalf("%s got %q want %q: %v", cell, got, want, e)
		}
	}
	pics, err := f.GetPictures(sheet, "E4")
	if err != nil || len(pics) != 1 {
		t.Fatal("embedded image", err)
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(pics[0].File))
	if err != nil || cfg.Width != 1216 || cfg.Height != 468 {
		t.Fatalf("unexpected embedded cover size: %v, %v", cfg, err)
	}
	j.Milling = nil
	if _, err = buildMachiningReport(j, reportPhoto176(t)); err == nil {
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

func TestMachiningReportPrintSplitBatches(t *testing.T) {
	first := time.Date(2026, 12, 8, 14, 10, 0, 0, kst)
	second := time.Date(2026, 12, 9, 11, 30, 0, 0, kst)
	actor := MachiningActor{Name: "작업자 A"}
	makeRun := func(id string, qty int, when time.Time) MachiningRun {
		return MachiningRun{ID: id, Quantity: qty, Started: when.Add(-time.Hour), Completed: &when, StartedBy: actor}
	}
	job := MachiningJob{
		Order: "TEST-001", Project: "베이스 가공", Purchase: "PO-001", Part: "AR050-S/P-0001-220L-V3",
		Required: 5, Workflow: 2, Sources: []MachiningSource{{Robot: "AR050-PRN1-100-10N-N-V3"}, {Robot: "AR050-PRN1-100-10N-N-V3"}, {Robot: "AR050-PLN1-125-10B-L-EL-V3"}},
		Cutting:      []MachiningRun{makeRun("cut", 5, first.Add(-5*time.Hour))},
		MillingFirst: []MachiningRun{makeRun("first", 5, first.Add(-3*time.Hour))},
		Milling:      []MachiningRun{makeRun("second-a", 2, first), makeRun("second-b", 3, second)},
		Corrections:  []MachiningCorrection{{Reason: "TEST-CORRECTION-MUST-STAY-PRIVATE"}},
	}
	photo := reportPhoto176(t)
	if input := os.Getenv("REPORT187_PHOTO"); input != "" {
		var err error
		photo, err = os.ReadFile(input)
		if err != nil {
			t.Fatal(err)
		}
	}
	data, err := buildMachiningReport(job, photo)
	if err != nil {
		t.Fatal(err)
	}
	book, err := excelize.OpenReader(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	defer book.Close()
	sheet := "가공 완료 보고서"
	for pos, want := range map[string]string{
		"A3": "", "A7": "로봇 품번", "B7": "AR050-PRN1-100-10N-N-V3\nAR050-PLN1-125-10B-L-EL-V3",
		"A8": "베이스 품번", "B10": "5개", "B11": "전량 완료", "B12": "0개", "E13": machiningReferenceCaption, "A19": "가공 2차", "A20": "가공 2차", "C19": "2", "C20": "3",
		"F19": "2026.12.08\n14:10:00", "F20": "2026.12.09\n11:30:00",
		"A22": "공정 누적 · 절단 5개 / 가공 1차 5개 / 가공 2차 5개",
	} {
		if got, err := book.GetCellValue(sheet, pos); err != nil || got != want {
			t.Fatalf("%s: got %q, want %q, err=%v", pos, got, want, err)
		}
	}
	for _, column := range "ABCDEFGH" {
		position := string(column) + "16"
		styleID, err := book.GetCellStyle(sheet, position)
		if err != nil {
			t.Fatal(err)
		}
		style, err := book.GetStyle(styleID)
		if err != nil || style.Alignment == nil || style.Alignment.Horizontal != "center" {
			t.Fatalf("header %s must be centered: %v", position, err)
		}
	}
	rows, err := book.GetRows(sheet)
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range rows {
		text := strings.Join(row, " ")
		for _, removed := range []string{"2차 누적 완료", "관리자 정정·취소 이력", "TEST-CORRECTION-MUST-STAY-PRIVATE", "문서 생성", "담당 확인", "관리 확인"} {
			if strings.Contains(text, removed) {
				t.Fatal("hidden report field was printed", removed)
			}
		}
	}
	if dest := os.Getenv("REPORT187_XLSX"); dest != "" {
		if err = os.WriteFile(dest, data, 0600); err != nil {
			t.Fatal(err)
		}
	}
}
