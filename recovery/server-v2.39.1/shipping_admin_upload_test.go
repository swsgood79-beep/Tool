package main

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func adminShippingUpload216(t *testing.T, a *App, cookie *http.Cookie, id, csrf string) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	if err := form.WriteField("csrf", csrf); err != nil {
		t.Fatal(err)
	}
	file, err := form.CreateFormFile("photos", "시험 출하사진.png")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.Write(noticePNG(t)); err != nil {
		t.Fatal(err)
	}
	if err := form.Close(); err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest("POST", "http://127.0.0.1:18791/shipping-archive-admin/"+id+"/save", &body)
	r.Header.Set("Content-Type", form.FormDataContentType())
	r.AddCookie(cookie)
	w := httptest.NewRecorder()
	a.ServeHTTP(w, r)
	return w
}

func TestAdminShippingUpload216PermissionsAndSplit(t *testing.T) {
	a := splitFixture(t)
	splitSetting(t, a)
	first := finishSplitLot(t, a, 0)
	path := "/shipping-archive-admin/" + first.ID
	teamManager(t, a, "no-production216", &AdminMenus{Machining: true})
	denied := memberInspectorCookie(a, "no-production216")
	if w := adminShippingUpload216(t, a, denied, first.ID, a.sessions[hashToken(denied.Value)].CSRF); w.Code != 403 {
		t.Fatal("account without production access could save", w.Code)
	}
	teamManager(t, a, "production216", &AdminMenus{Production: true})
	manager := memberInspectorCookie(a, "production216")
	if w := call(a, "GET", path, nil, manager); w.Code != 200 || !strings.Contains(w.Body.String(), path+"/save") {
		t.Fatal("production administrator cannot open upload form", w.Code)
	}
	if w := adminShippingUpload216(t, a, manager, first.ID, "wrong"); w.Code != 403 {
		t.Fatal("invalid CSRF accepted", w.Code)
	}
	csrf := a.sessions[hashToken(manager.Value)].CSRF
	if w := adminShippingUpload216(t, a, manager, first.ID, csrf); w.Code != 303 {
		t.Fatal("administrator upload failed", w.Code, w.Body.String())
	}
	if w := adminShippingUpload216(t, a, manager, first.ID, csrf); w.Code != 303 {
		t.Fatal("repeat submit failed", w.Code)
	}
	saved := shippingRecord(&a.state, first.ID)
	if saved.ArchivedAt == nil || len(saved.Photos) != 1 || saved.Project.Shipping.EventID != first.Project.Shipping.EventID ||
		a.state.Projects[0].Shipping.Completed != nil || splitArchiveDone(&a.state, first.DeliveryGroup) {
		t.Fatal("upload changed the inspection or touched another lot")
	}
}

func TestAdminShippingUpload216Browser(t *testing.T) {
	if os.Getenv("SHIP216_BROWSER") != "1" {
		t.Skip("optional Chromium")
	}
	a := fixture(t)
	a.state.Projects[0].Name = "관리자 출하사진 시험"
	record := approveShipment(t, a)
	photo := notesTestPhoto(t, a, "보관된 시험 사진.png", 100)
	if err := a.transaction(func(s *State) error {
		shippingRecord(s, record.ID).Photos = []Photo{photo}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	before := a.state.Projects[0].Shipping
	cookie := adminCookie(a)
	server := httptest.NewServer(a)
	defer server.Close()
	cmd := exec.Command("node", "audit/browser-admin-shipping-v1.4.216.cjs", server.URL, record.ID, cookie.Name, cookie.Value)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	saved := shippingRecord(&a.state, record.ID)
	if saved.ArchivedAt == nil || saved.Memo != "시험 사진 등록" || len(saved.Photos) != 2 || saved.Photos[0].ID != photo.ID ||
		!bytes.Equal(jsonRaw(before), jsonRaw(a.state.Projects[0].Shipping)) {
		t.Fatal("admin save lost staged photos or changed inspection fields")
	}
}

func TestAdminShippingUpload217FromSplitOverviewBrowser(t *testing.T) {
	if os.Getenv("SHIP217_BROWSER") != "1" {
		t.Skip("optional Chromium")
	}
	a := splitFixture(t)
	a.state.Projects[0].Name = "분할 출하사진 시험"
	splitSetting(t, a)
	first, second := finishSplitLot(t, a, 0), finishSplitLot(t, a, 1)
	cookie := adminCookie(a)
	server := httptest.NewServer(a)
	defer server.Close()
	cmd := exec.Command("node", "audit/browser-admin-shipping-overview-v1.4.217.cjs",
		server.URL, first.ID, second.ID, cookie.Name, cookie.Value)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	firstSaved, secondSaved := shippingRecord(&a.state, first.ID), shippingRecord(&a.state, second.ID)
	if firstSaved.ArchivedAt != nil || len(firstSaved.Photos) != 0 || secondSaved.ArchivedAt == nil || len(secondSaved.Photos) != 1 {
		t.Fatal("upload modified the wrong shipment lot")
	}
}
