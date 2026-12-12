package main

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/xuri/excelize/v2"
)

func reportPhoto176(t *testing.T) []byte {
	t.Helper()
	return machiningTestPhoto(t, color.RGBA{40, 70, 90, 255})
}

func machiningTestPhoto(t *testing.T, fill color.RGBA) []byte {
	t.Helper()
	im := image.NewRGBA(image.Rect(0, 0, 800, 400))
	for y := 0; y < 400; y++ {
		for x := 0; x < 800; x++ {
			im.Set(x, y, fill)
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
	data, err := buildMachiningReport(j, reportPhoto176(t), nil)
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
	for cell, want := range map[string]string{"A3": "", "B4": "TEST-ORDER", "B6": "TEST-PO", "B8": j.Part, "B9": "220 mm", "B12": "2개", "A12": "남은 수량", "E13": machiningReferenceCaption, "A15": "공정별 대표사진", "A20": "공정별 작업 기록", "A22": "절단", "A23": "가공 1차", "A24": "가공 2차"} {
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
	if err != nil || cfg.Width != 994 || cfg.Height < 650 {
		t.Fatalf("unexpected embedded cover size: %v, %v", cfg, err)
	}
	j.Milling = nil
	if _, err = buildMachiningReport(j, reportPhoto176(t), nil); err == nil {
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
	a.state.MachiningJobs = []MachiningJob{{ID: "report-job", Part: "AR050-S/P-0001-220L-V3#B", Required: 2, Workflow: 2, Milling: []MachiningRun{{ID: "r", Quantity: 2, Completed: &now}}}}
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
	disposition, params, err := mime.ParseMediaType(w.Header().Get("Content-Disposition"))
	if err != nil || disposition != "attachment" || params["filename"] != "AR050-S_P-0001-220L-V3#B.xlsx" {
		t.Fatal("full part number missing from the report filename", params, err)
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

func TestMachiningReportFilename(t *testing.T) {
	for part, want := range map[string]string{
		"AR050-S/P-0001-220L-V3": "AR050-S_P-0001-220L-V3.xlsx",
		" 한글 #BL ":               "한글 #BL.xlsx",
		"A\r\n:B*?.":             "A___B__.xlsx",
		"NUL.base":               "_NUL.base.xlsx",
		"...":                    "machining-completion.xlsx",
	} {
		if got := machiningReportFilename(part); got != want {
			t.Errorf("machiningReportFilename(%q) = %q, want %q", part, got, want)
		}
	}
	if got := machiningReportFilename(strings.Repeat("가", 120)); !utf8.ValidString(got) || !strings.HasSuffix(got, ".xlsx") || len(got) > 255 {
		t.Fatal("long part number did not produce a safe UTF-8 filename", len(got))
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
	data, err := buildMachiningReport(job, photo, nil)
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
		"A8": "베이스 품번", "B10": "5개", "B11": "전량 완료", "B12": "0개", "E13": machiningReferenceCaption, "A24": "가공 2차", "A25": "가공 2차", "C24": "2", "C25": "3",
		"F24": "2026.12.08\n14:10:00", "F25": "2026.12.09\n11:30:00",
		"A27": "공정 누적 · 절단 5개 / 가공 1차 5개 / 가공 2차 5개",
	} {
		if got, err := book.GetCellValue(sheet, pos); err != nil || got != want {
			t.Fatalf("%s: got %q, want %q, err=%v", pos, got, want, err)
		}
	}
	for _, column := range "ABCDEFGH" {
		position := string(column) + "21"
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

func TestMachiningReportProcessPhotosAndReceiptRows(t *testing.T) {
	a := fixture(t)
	owner := adminCookie(a)
	worker, workerSession := machiningWorker(t, a, "stage-a")
	_, secondSession := machiningWorker(t, a, "stage-b")
	firstActor := machiningActor(&a.state, workerSession)
	secondActor := machiningActor(&a.state, secondSession)
	firstActor.Name = "완료 당시 작업자 A"

	const settings = "/machining-admin/report-photos"
	upload := func(account *http.Cookie, key string, fill color.RGBA) int {
		t.Helper()
		var body bytes.Buffer
		form := multipart.NewWriter(&body)
		csrf := a.sessions[hashToken(account.Value)].CSRF
		if err := form.WriteField("csrf", csrf); err != nil {
			t.Fatal(err)
		}
		if err := form.WriteField("kind", key); err != nil {
			t.Fatal(err)
		}
		file, err := form.CreateFormFile("photos", "sample.jpg")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := file.Write(machiningTestPhoto(t, fill)); err != nil {
			t.Fatal(err)
		}
		if err := form.Close(); err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest("POST", "http://127.0.0.1"+settings, &body)
		req.Header.Set("Content-Type", form.FormDataContentType())
		req.AddCookie(account)
		response := httptest.NewRecorder()
		a.ServeHTTP(response, req)
		return response.Code
	}
	if w := call(a, "GET", settings, nil, owner); w.Code != 200 || !strings.Contains(w.Body.String(), `value="milling1"`) || !strings.Contains(w.Body.String(), `value="milling2"`) || strings.Contains(w.Body.String(), "milling1:stage-a") {
		t.Fatal("shared photo upload slots unavailable", w.Code, w.Body.String())
	}
	red, green, blue := color.RGBA{220, 20, 20, 255}, color.RGBA{20, 220, 20, 255}, color.RGBA{20, 20, 220, 255}
	if got := upload(worker, "cutting", red); got != 403 {
		t.Fatal("worker could upload common photo", got)
	}
	if got := upload(owner, "milling2:stage-b", red); got != 400 {
		t.Fatal("accepted a worker-specific photo upload", got)
	}
	for _, key := range []string{"cutting", "milling1", "milling2"} {
		w := call(a, "GET", "/machining-admin/report-photo?kind="+url.QueryEscape(key), nil, owner)
		if _, _, err := image.DecodeConfig(bytes.NewReader(w.Body.Bytes())); w.Code != 200 || err != nil {
			t.Fatal("missing built-in process photo", key, w.Code, err)
		}
	}
	for key, fill := range map[string]color.RGBA{"plain": red, "cutting": red, "milling1": green, "milling2": blue} {
		if got := upload(owner, key, fill); got != 303 {
			t.Fatal("failed to register", key, got)
		}
	}
	if w := call(a, "GET", "/machining-admin/report-photo?kind="+url.QueryEscape("milling2"), nil, owner); w.Code != 200 {
		t.Fatal("could not preview registered photo", w.Code)
	}
	// A photo previously assigned to an individual is preserved, but shared reports use the stage photo.
	if err := a.commitAnnouncement(func(s *State) error {
		s.MachiningReportPhotos["milling2:stage-b"] = s.MachiningReportPhotos["plain"]
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	at := time.Date(2026, 12, 10, 10, 41, 10, 0, kst)
	confirmation := MachiningActor{Name: "시험 입고 확인자"}
	first := MachiningRun{Quantity: 1, Started: at.Add(-time.Minute), Completed: &at, StartedBy: secondActor, CompletedBy: &firstActor}
	second := MachiningRun{Quantity: 1, Started: at.Add(-time.Minute), Completed: &at, StartedBy: firstActor, CompletedBy: &secondActor, ReceiptAt: &at, ReceiptBy: &confirmation}
	firstBatch := first
	firstBatch.Quantity = 2
	a.state.MachiningJobs = []MachiningJob{{
		ID: "photos-test", Part: "TEST-220L-V3", Workflow: 2, Required: 4,
		Cutting: []MachiningRun{first}, MillingFirst: []MachiningRun{first},
		Milling: []MachiningRun{second, firstBatch, second},
	}}
	registered := a.state.MachiningReportPhotos["milling2"]
	delete(a.state.MachiningReportPhotos, "milling2")
	defaultResponse := call(a, "GET", "/machining-admin/report.xlsx?id=photos-test", nil, owner)
	a.state.MachiningReportPhotos["milling2"] = registered
	if defaultResponse.Code != 200 {
		t.Fatal("report with default photo", defaultResponse.Code)
	}
	defaultBook, err := excelize.OpenReader(bytes.NewReader(defaultResponse.Body.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	defer defaultBook.Close()
	if got, _ := defaultBook.GetCellValue("가공 완료 보고서", "F16"); got != "가공 2차" {
		t.Fatal("unexpected process label for the default photo", got)
	}
	if pictures, err := defaultBook.GetPictures("가공 완료 보고서", "F17"); err != nil || len(pictures) != 1 {
		t.Fatal("default photo missing from report", err)
	}

	response := call(a, "GET", "/machining-admin/report.xlsx?id=photos-test", nil, owner)
	if response.Code != 200 {
		t.Fatal(response.Code, response.Body.String())
	}
	book, err := excelize.OpenReader(bytes.NewReader(response.Body.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	defer book.Close()
	sheet := "가공 완료 보고서"
	page, err := book.GetPageLayout(sheet)
	if err != nil || page.Size == nil || *page.Size != 9 || page.Orientation == nil || *page.Orientation != "portrait" ||
		page.FitToWidth == nil || *page.FitToWidth != 1 || page.FitToHeight == nil || *page.FitToHeight != 1 {
		t.Fatalf("report must fit one portrait A4 page: %+v, %v", page, err)
	}
	for cell, want := range map[string]string{
		"A20": "공정별 작업 기록", "D21": "작업자·확인자", "G21": "비고",
		"A27": "ERP 입고 완료", "C27": "1", "D27": confirmation.Name, "E27": "—", "F27": "2026.12.10\n10:41:10",
		"A28": "ERP 입고 완료", "A15": "공정별 대표사진", "A16": "절단", "D16": "가공 1차", "F16": "가공 2차",
		"A18": "공정 이해를 위한 참고사진입니다. 작업자와 설비에 따라 달라질 수 있습니다.", "A30": "공정 누적 · 절단 1개 / 가공 1차 1개 / 가공 2차 4개",
	} {
		if got, err := book.GetCellValue(sheet, cell); err != nil || got != want {
			t.Fatalf("%s: got %q, want %q, err=%v", cell, got, want, err)
		}
	}
	printNames := map[string]string{}
	for _, defined := range book.GetDefinedName() {
		printNames[defined.Name] = defined.RefersTo
	}
	if !strings.HasSuffix(printNames["_xlnm.Print_Area"], "!$A$1:$H$30") || !strings.HasSuffix(printNames["_xlnm.Print_Titles"], "!$20:$21") {
		t.Fatal("print settings must cover the reordered workbook through its summary", printNames)
	}
	for cell, channel := range map[string]int{"A17": 0, "D17": 1, "F17": 2} {
		pictures, err := book.GetPictures(sheet, cell)
		if err != nil || len(pictures) != 1 {
			t.Fatalf("%s: expected a single photo, got %d: %v", cell, len(pictures), err)
		}
		im, _, err := image.Decode(bytes.NewReader(pictures[0].File))
		if err != nil {
			t.Fatal(err)
		}
		r, g, b, _ := im.At(im.Bounds().Dx()/2, im.Bounds().Dy()/2).RGBA()
		if channels := []uint32{r, g, b}; channels[channel] < 50000 {
			t.Fatalf("%s: wrong shared stage photo: %v", cell, channels)
		}
	}
	if saved, err := newApp(a.dir); err != nil || len(saved.state.MachiningReportPhotos) != 5 {
		t.Fatal("registered stage photos did not survive restart", err)
	}
	if dest := os.Getenv("REPORT229_XLSX"); dest != "" {
		if err := os.WriteFile(dest, response.Body.Bytes(), 0600); err != nil {
			t.Fatal(err)
		}
	}
}
