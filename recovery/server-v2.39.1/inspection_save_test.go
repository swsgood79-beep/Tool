package main

import (
	"bytes"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"testing"
)

// A locked/unavailable unrelated reference photo must not slow or prevent a
// decision. The order's own selected photos still have to reach its archive.
func TestInspectionDecisionUsesCommittedPhotoReferences(t *testing.T) {
	a := clientPhotoFixture(t)
	p := a.state.Projects[0]
	if err := a.requestInspection(p.ID, "combined", "가상 작업자", p.SettingForm, p.CombinedForm); err != nil {
		t.Fatal(err)
	}
	p = a.state.Projects[0]
	cookie := adminCookie(a)
	form := url.Values{"csrf": {"admin-csrf"}}
	readPath := "/records/" + fmtID(p.Setting.EventID) + "/read"
	photos := a.state.ClientNotes[0].Photos
	path := func(i int) string { return filepath.Join(a.dir, "project-photos", photos[i].ID+".dat") }
	rename := func(from, to string) {
		t.Helper()
		if err := os.Rename(from, to); err != nil {
			t.Fatal(err)
		}
	}
	rename(path(4), path(4)+".held")
	if r := call(a, "POST", readPath, form, cookie); r.Code != 200 {
		t.Fatal(r.Code, r.Body.String())
	}
	a.directHook = func(stage, name string) error { return errors.New("duplicate read unexpectedly wrote journal") }
	if r := call(a, "POST", readPath, form, cookie); r.Code != 200 {
		t.Fatal(r.Code, r.Body.String())
	}
	a.directHook = nil
	approve := func() int {
		return call(a, "POST", "/projects/"+fmtID(p.ID)+"/inspection", url.Values{"csrf": {"admin-csrf"}, "request": {fmtID(p.Setting.EventID)}, "inspection": {"combined"}}, cookie).Code
	}
	rename(path(0), path(0)+".held")
	if code := approve(); code != 409 || a.state.Projects[0].Setting.Completed != nil || len(a.state.ShippingRecords) != 0 {
		t.Fatalf("missing selected archive photo: %d", code)
	}
	rename(path(0)+".held", path(0))
	if code := approve(); code != 303 {
		t.Fatalf("completion returned %d", code)
	}
	rename(path(4)+".held", path(4))
	restored, err := newApp(a.dir)
	if err != nil {
		t.Fatal(err)
	}
	r := restored.state.Projects[0]
	if r.Setting.Completed == nil || r.Shipping.Completed == nil || r.Setting.Inspector == nil || len(restored.state.ShippingRecords) != 1 || len(restored.state.ShippingRecords[0].Project.Photos) != 3 {
		t.Fatal("lost inspection or selected archive photos after restart")
	}
	for i, archived := range restored.state.ShippingRecords[0].Project.Photos {
		src, e := restored.legacyPhoto(photos[i])
		if e != nil {
			t.Fatal(e)
		}
		raw, e := os.ReadFile(filepath.Join(restored.dir, "photos", archived.ID))
		if e != nil {
			t.Fatal(e)
		}
		data, e := unprotect(raw)
		if e != nil || !bytes.Equal(data, src) {
			t.Fatal("archive copy differs", i)
		}
	}
}
