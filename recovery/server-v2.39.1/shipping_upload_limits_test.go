package main

import (
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"net/http/httptest"
	"testing"
)

func TestShippingUpload164LimitsScoped(t *testing.T) {
	for _, path := range []string{"/shipping-photo-admin/1/save", "/shipping-archive-admin/record/add-photos", "/shipping-records/board/record/save"} {
		if shippingPhotoRequestLimit(path) != int64(shippingPhotoLimit*8+4)<<20 {
			t.Fatal(path)
		}
	}
	for _, path := range []string{"/", "/shipping-photo-admin/1/delete", "/shipping-photo-admin/not-id/save", "/shipping-records/board/status", "/community-admin/save"} {
		if shippingPhotoRequestLimit(path) != 48<<20 {
			t.Fatal(path)
		}
	}
}
func TestShippingUpload164EarlyFifteenOriginalsOver48MB(t *testing.T) {
	a := fixture(t)
	owner := adminCookie(a)
	p := a.state.Projects[0]
	before := string(jsonRaw([]any{a.state.Projects, a.state.Events, a.state.AdminAccounts}))
	var body bytes.Buffer
	m := multipart.NewWriter(&body)
	for k, v := range map[string]string{"csrf": "admin-csrf", "photo_revision": earlyShippingRevision(&a.state, p), "upload_key": token()} {
		if err := m.WriteField(k, v); err != nil {
			t.Fatal(err)
		}
	}
	png := noticePNG(t)
	padding := make([]byte, (4<<20)-len(png))
	for i := 0; i < 15; i++ {
		f, err := m.CreateFormFile("photos", fmt.Sprintf("가상사진%d.png", i))
		if err != nil {
			t.Fatal(err)
		}
		if _, err = f.Write(png); err != nil {
			t.Fatal(err)
		}
		if _, err = f.Write(padding); err != nil {
			t.Fatal(err)
		}
	}
	m.Close()
	if body.Len() <= 48<<20 {
		t.Fatal("fixture too small")
	}
	req := httptest.NewRequest("POST", fmt.Sprintf("http://127.0.0.1/shipping-photo-admin/%d/save", p.ID), &body)
	req.Header.Set("Content-Type", m.FormDataContentType())
	req.AddCookie(owner)
	w := httptest.NewRecorder()
	a.ServeHTTP(w, req)
	if w.Code != 303 {
		b, _ := io.ReadAll(w.Result().Body)
		t.Fatal(w.Code, string(b))
	}
	if len(a.state.ShippingPhotoDrafts) != 1 || len(a.state.ShippingPhotoDrafts[0].Photos) != 15 {
		t.Fatal("missing photos")
	}
	if before != string(jsonRaw([]any{a.state.Projects, a.state.Events, a.state.AdminAccounts})) {
		t.Fatal("photo save changed inspection data")
	}
	for _, ph := range a.state.ShippingPhotoDrafts[0].Photos {
		if ph.Size >= 4<<20 {
			t.Fatal("server did not reduce photos")
		}
	}
}
