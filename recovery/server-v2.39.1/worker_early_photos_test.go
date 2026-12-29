package main

import (
	"bytes"
	"image"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestWorkerEarlyBrowser272(t *testing.T) {
	if os.Getenv("WORKER_PHOTO_BROWSER") != "1" {
		t.Skip("optional browser")
	}
	a := fixture(t)
	a.state.OwnerName = "가상 관리자"

	a.state.Projects = nil
	for id := int64(9101); id <= 9103; id++ {
		p := Project{ID: id, Number: "TEST-" + fmtID(id), Name: "테스트 프로젝트", Revision: 1, InfoRevision: 1}
		p.rotate()
		a.state.Projects = append(a.state.Projects, p)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/__approve" && r.Method == "POST" {
			a.mu.Lock()
			defer a.mu.Unlock()
			id := number(r.URL.Query().Get("id"))
			p := a.state.project(id)
			if err := a.requestInspection(id, "combined", "테스트 작업자", p.SettingForm, p.CombinedForm); err != nil {
				t.Error(err)
				w.WriteHeader(500)
				return
			}
			if err := a.approve(id, "combined", a.state.project(id).Setting.EventID); err != nil {
				t.Error(err)
				w.WriteHeader(500)
				return
			}
			jsonReply(w, map[string]any{"id": a.state.ShippingRecords[len(a.state.ShippingRecords)-1].ID})
			return
		}
		a.ServeHTTP(w, r)
	}))
	defer srv.Close()
	cfg := map[string]any{"board": a.state.Board}
	cmd := exec.Command("node", "audit/browser-worker-photos-272.cjs", srv.URL, string(jsonRaw(cfg)))
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	if len(a.state.ShippingPhotoDrafts) != 0 || len(a.state.ShippingRecords) != 3 {
		t.Fatal("wrong record count")
	}
	for _, rec := range a.state.ShippingRecords {
		if len(rec.Attachments) != 0 || rec.ArchivedAt == nil || len(rec.Photos) != 1 {
			t.Fatal("incomplete archive")
		}
	}
}
func workerPhotoUpload(t *testing.T, a *App, path string, revision, key, csrf string, count int) *httptest.ResponseRecorder {
	t.Helper()
	var b, img bytes.Buffer
	png.Encode(&img, image.NewRGBA(image.Rect(0, 0, 40, 30)))
	m := multipart.NewWriter(&b)
	for k, v := range map[string]string{"csrf": csrf, "photo_revision": revision, "upload_key": key} {
		m.WriteField(k, v)
	}
	for i := 0; i < count; i++ {
		f, _ := m.CreateFormFile("photos", "가상사진.png")
		f.Write(img.Bytes())
	}
	m.Close()
	r := httptest.NewRequest("POST", "http://127.0.0.1"+path+"/save", &b)
	r.Header.Set("Content-Type", m.FormDataContentType())

	w := httptest.NewRecorder()
	a.ServeHTTP(w, r)
	return w
}
func TestWorkerEarlyTransfer272(t *testing.T) {
	a := fixture(t)
	p := a.state.Projects[0]
	board := a.state.Board
	base := "/work/" + board + "/shipping-early/" + fmtID(p.ID)
	before := string(jsonRaw([]any{a.state.Projects, a.state.Events}))
	rev := uploadPhotoRevision(&a.state, p, true)
	key := token()
	if w := call(a, "GET", base, nil); w.Code != 200 || !strings.Contains(w.Body.String(), "출하사진 미리 등록") || strings.Contains(w.Body.String(), "shipment-attachment-form") {
		t.Fatal("worker page", w.Code)
	}
	if shippingPhotoRequestLimit(base+"/save") != shippingPhotoRequestLimit("/shipping-photo-admin/1/save") {
		t.Fatal("wrong photo limit")
	}
	for _, path := range []string{strings.Replace(base, board, "wrong", 1), base + "99", base + "/attachment/draft/start", base + "/delete"} {
		if w := call(a, "GET", path, nil); w.Code == 200 {
			t.Fatal("unauthorized route")
		}
	}
	if workerPhotoUpload(t, a, base, rev, key, "bad", 1).Code != 403 || workerPhotoUpload(t, a, strings.Replace(base, board, "wrong", 1), rev, key, board, 1).Code != 404 {
		t.Fatal("bad board or csrf accepted")
	}
	for i := 0; i < 2; i++ {
		if w := workerPhotoUpload(t, a, base, rev, key, board, 2); w.Code != 303 {
			t.Fatal(w.Code, w.Body.String())
		}
	}
	if len(a.state.ShippingRecords) != 0 || before != string(jsonRaw([]any{a.state.Projects, a.state.Events})) || len(earlyShippingDraft(&a.state, p.ID).Photos) != 2 {
		t.Fatal("state changed or duplicate upload")
	}
	if workerPhotoUpload(t, a, base, rev, token(), board, 1).Code != 400 {
		t.Fatal("stale accepted")
	}
	if w := earlyPhotoUpload(t, a, p.ID, earlyShippingRevision(&a.state, p), token(), "admin-csrf", 1, adminCookie(a)); w.Code != 303 {
		t.Fatal("admin merge", w.Code)
	}
	rev = uploadPhotoRevision(&a.state, p, true)
	if workerPhotoUpload(t, a, base, rev, token(), board, 48).Code != 400 {
		t.Fatal("limit bypass")
	}
	ph := earlyShippingDraft(&a.state, p.ID).Photos[0]
	if w := call(a, "GET", base+"/photo/"+ph.ID, nil); w.Code != 200 {
		t.Fatal("no preview")
	}
	saved := approveShipment(t, a)
	if len(saved.Photos) != 3 || saved.Photos[0].ID != ph.ID || saved.ArchivedAt == nil || len(a.state.ShippingPhotoDrafts) != 0 {
		t.Fatal("transfer failed")
	}
	if workerPhotoUpload(t, a, base, rev, token(), board, 1).Code != 400 {
		t.Fatal("approved draft changed")
	}
	if !strings.Contains(call(a, "GET", "/shipping-records/"+board+"/"+saved.ID, nil).Body.String(), ph.ID) {
		t.Fatal("not visible in worker archive")
	}
}
func TestWorkerEarlySplit272(t *testing.T) {
	a := splitFixture(t)
	splitSetting(t, a)
	board := a.state.Board
	first := finishSplitLot(t, a, 0)
	p := a.state.Projects[0]
	base := "/work/" + board + "/shipping-early/" + fmtID(p.ID)
	if w := workerPhotoUpload(t, a, base, uploadPhotoRevision(&a.state, p, true), token(), board, 1); w.Code != 303 {
		t.Fatal(w.Code, w.Body.String())
	}
	next := finishSplitLot(t, a, 1)
	if next.ArchivedAt == nil || shippingRecord(&a.state, first.ID).ArchivedAt != nil || a.state.Projects[0].Shipping.Completed != nil || len(next.Photos) != 1 || len(shippingRecord(&a.state, first.ID).Photos) != 0 || a.state.Projects[0].CanStageShippingPhotos() {
		t.Fatal("wrong lot")
	}
}

func TestWorkerEarlyPending272(t *testing.T) {
	a := fixture(t)
	p := a.state.Projects[0]
	board := a.state.Board
	base := "/work/" + board + "/shipping-early/" + fmtID(p.ID)
	if err := a.requestInspection(p.ID, "combined", "테스트", p.SettingForm, p.CombinedForm); err != nil {
		t.Fatal(err)
	}
	p = a.state.Projects[0]
	if w := workerPhotoUpload(t, a, base, uploadPhotoRevision(&a.state, p, true), token(), board, 1); w.Code != 303 {
		t.Fatal(w.Code)
	}
	if !a.state.Projects[0].CombinedPending || len(a.state.ShippingRecords) != 0 {
		t.Fatal("premature approval")
	}
	if err := a.approve(p.ID, "combined", p.Setting.EventID); err != nil {
		t.Fatal(err)
	}
	if len(a.state.ShippingRecords) != 1 || a.state.ShippingRecords[0].ArchivedAt == nil || len(a.state.ShippingRecords[0].Photos) != 1 {
		t.Fatal("missing photo")
	}
	if w := call(a, "GET", base, nil); w.Code != 303 {
		t.Fatal("stale form shown")
	}
}
