package main

import (
	"bytes"
	"errors"
	"image"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func earlyPhotoUpload(t *testing.T, a *App, project int64, revision, key, csrf string, count int, cookies ...*http.Cookie) *httptest.ResponseRecorder {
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
	r := httptest.NewRequest("POST", "http://127.0.0.1/shipping-photo-admin/"+fmtID(project)+"/save", &b)
	r.Header.Set("Content-Type", m.FormDataContentType())
	for _, c := range cookies {
		r.AddCookie(c)
	}
	w := httptest.NewRecorder()
	a.ServeHTTP(w, r)
	return w
}
func TestEarlyPhotosPersistMergeAndKeepInspectionState(t *testing.T) {
	a := fixture(t)
	owner := adminCookie(a)
	p := a.state.Projects[0]
	before := string(jsonRaw([]any{a.state.Projects, a.state.Events, a.state.AdminAccounts}))
	revision := earlyShippingRevision(&a.state, p)
	key := token()
	if w := earlyPhotoUpload(t, a, p.ID, revision, key, "admin-csrf", 2, owner); w.Code != 303 {
		t.Fatal(w.Code, w.Body.String())
	}
	if before != string(jsonRaw([]any{a.state.Projects, a.state.Events, a.state.AdminAccounts})) || len(a.state.ShippingRecords) != 0 {
		t.Fatal("photo upload changed inspection/business state")
	}
	if w := earlyPhotoUpload(t, a, p.ID, revision, key, "admin-csrf", 2, owner); w.Code != 303 || len(a.state.ShippingPhotoDrafts[0].Photos) != 2 {
		t.Fatal("duplicate upload changed count")
	}
	if w := earlyPhotoUpload(t, a, p.ID, revision, token(), "admin-csrf", 1, owner); w.Code != 400 {
		t.Fatal("stale page accepted")
	}
	saved := append([]Photo(nil), a.state.ShippingPhotoDrafts[0].Photos...)
	a.pruneCommunityPhotos(saved)
	for _, ph := range saved {
		b, e := os.ReadFile(filepath.Join(a.dir, "photos", ph.ID))
		if e != nil || bytes.HasPrefix(b, []byte("\x89PNG")) {
			t.Fatal("photos not encrypted or pruned")
		}
	}
	fresh, e := newApp(a.dir)
	if e != nil || len(fresh.state.ShippingPhotoDrafts) != 1 || len(fresh.state.ShippingPhotoDrafts[0].Photos) != 2 {
		t.Fatal("restart lost early photos", e)
	}
	record := approveShipment(t, a)
	if len(a.state.ShippingPhotoDrafts) != 0 || len(record.Photos) != 2 || record.ArchivedAt == nil || !record.ArchivedAt.Equal(record.InspectedAt) {
		t.Fatal("approval did not transfer early photos once")
	}
	if w := archivePhotoUpload(t, a, record.ID, token(), shippingPhotoRevision(&record), 3); w.Code != 303 {
		t.Fatal(w.Code, w.Body.String())
	}
	final := a.state.ShippingRecords[0]
	if len(a.state.ShippingRecords) != 1 || len(final.Photos) != 5 || final.ArchivedAt == nil || final.Photos[0].ID != saved[0].ID {
		t.Fatal("worker upload overwrote early photos")
	}
	at := *final.ArchivedAt
	p = a.state.Projects[0]
	if w := earlyPhotoUpload(t, a, p.ID, earlyShippingRevision(&a.state, p), token(), "admin-csrf", 1, owner); w.Code != 303 {
		t.Fatal(w.Code, w.Body.String())
	}
	if len(a.state.ShippingRecords[0].Photos) != 6 || !a.state.ShippingRecords[0].ArchivedAt.Equal(at) {
		t.Fatal("later admin addition changed archive date")
	}
	reload, e := newApp(a.dir)
	if e != nil || len(reload.state.ShippingRecords[0].Photos) != 6 {
		t.Fatal("final archive not durable", e)
	}
	if raw := string(jsonRaw(a.state.ShippingPhotoDrafts)); strings.Contains(raw, "Actor") || strings.Contains(raw, "Uploader") {
		t.Fatal("uploader tracking added")
	}
}
func TestEarlyPhotosPermissionsCountAndPhotoOnlyArchive(t *testing.T) {
	a := fixture(t)
	owner := adminCookie(a)
	p := a.state.Projects[0]
	rev := earlyShippingRevision(&a.state, p)
	if w := earlyPhotoUpload(t, a, p.ID, rev, token(), "admin-csrf", 1); w.Code != 401 {
		t.Fatal(w.Code)
	}
	if w := earlyPhotoUpload(t, a, p.ID, rev, token(), "bad", 1, owner); w.Code != 403 {
		t.Fatal(w.Code)
	}
	if w := earlyPhotoUpload(t, a, p.ID, rev, token(), "admin-csrf", shippingPhotoLimit+1, owner); w.Code != 400 || len(a.state.ShippingPhotoDrafts) != 0 {
		t.Fatal("photo limit violated", w.Code)
	}
	if w := earlyPhotoUpload(t, a, p.ID, rev, token(), "admin-csrf", shippingPhotoLimit, owner); w.Code != 303 {
		t.Fatal(w.Code, w.Body.String())
	}
	rec := approveShipment(t, a)
	if w := archivePhotoUpload(t, a, rec.ID, token(), shippingPhotoRevision(&rec), 1); w.Code != 400 {
		t.Fatal("combined total exceeded configured limit", w.Code)
	}
	if rec.ArchivedAt == nil || a.state.ShippingRecords[0].ArchivedAt == nil || len(a.state.ShippingRecords[0].Photos) != shippingPhotoLimit {
		t.Fatal("the full photo set should archive on approval")
	}
}
func TestCancelledApprovalReturnsEarlyPhotosToOrder(t *testing.T) {
	a := fixture(t)
	owner := adminCookie(a)
	p := a.state.Projects[0]
	earlyPhotoUpload(t, a, p.ID, earlyShippingRevision(&a.state, p), token(), "admin-csrf", 2, owner)
	rec := approveShipment(t, a)
	p = a.state.Projects[0]
	var revision int64
	for _, e := range a.state.Events {
		if e.ID == p.Shipping.EventID {
			revision = e.Revision
		}
	}
	r := httptest.NewRequest("POST", "http://127.0.0.1/records/"+fmtID(p.Shipping.EventID), strings.NewReader(url.Values{"action": {"cancel"}, "confirm": {"1"}, "revision": {fmtID(revision)}}.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if e := a.editRecord(r, p.Shipping.EventID); e != nil {
		t.Fatal(e)
	}
	if len(a.state.ShippingRecords) != 0 || len(a.state.ShippingPhotoDrafts) != 1 || len(a.state.ShippingPhotoDrafts[0].Photos) != 2 {
		t.Fatal("cancel lost saved photos")
	}
	for _, ph := range rec.Photos {
		if _, e := os.Stat(filepath.Join(a.dir, "photos", ph.ID)); e != nil {
			t.Fatal(e)
		}
	}
}

func TestEarlyPhotosStorageFailureAndProductionPermission(t *testing.T) {
	a := fixture(t)
	owner := adminCookie(a)
	p := a.state.Projects[0]
	teamManager(t, a, "no-production", &AdminMenus{Machining: true})
	denied := memberInspectorCookie(a, "no-production")
	if w := earlyPhotoUpload(t, a, p.ID, earlyShippingRevision(&a.state, p), token(), "member-inspector-csrf", 1, denied); w.Code != 403 {
		t.Fatal("missing production permission accepted", w.Code)
	}
	if w := earlyPhotoUpload(t, a, p.ID, earlyShippingRevision(&a.state, p), token(), "admin-csrf", 2, owner); w.Code != 303 {
		t.Fatal(w.Code, w.Body.String())
	}
	before := string(jsonRaw(a.state.ShippingPhotoDrafts))
	a.directHook = func(phase, name string) error {
		if phase == "written" {
			return errors.New("synthetic storage failure")
		}
		return nil
	}
	if w := earlyPhotoUpload(t, a, p.ID, earlyShippingRevision(&a.state, p), token(), "admin-csrf", 1, owner); w.Code != 400 {
		t.Fatal("storage failure not returned", w.Code)
	}
	if before != string(jsonRaw(a.state.ShippingPhotoDrafts)) {
		t.Fatal("failed commit changed saved photos")
	}
	files, _ := os.ReadDir(filepath.Join(a.dir, "photos"))
	if len(files) != 2 {
		t.Fatal("rollback lost old photos or leaked new files", len(files))
	}
	a.directHook = nil
}
