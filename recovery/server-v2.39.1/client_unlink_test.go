package main

import (
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"testing"
)

func TestClientUnlinkLiveAndArchive(t *testing.T) {
	a := fixture(t)
	cookie := adminCookie(a)
	company := notesTestPhoto(t, a, "공통.png", 24)
	own := notesTestPhoto(t, a, "현장.png", 196)
	c := ClientNote{ID: token(), Name: "예시업체", Text: "공통 지시", Revision: 1, Photos: []Photo{company}}
	a.state.ClientNotes = []ClientNote{c}
	p := &a.state.Projects[0]
	p.ClientID = c.ID
	p.SpecialInstructions = "이전 공통 지시"
	p.AdditionalInstructions = "수주 메모"
	p.Photos = []Photo{own}
	p.ClientPhotoIDs = []string{company.ID}
	p.ClientPhotosSelected = true
	r := approveShipment(t, a)
	live := Project{ID: a.state.next(), Revision: 1, InfoRevision: 1, Number: "T-002", Name: "진행 중", ClientID: c.ID,
		SpecialInstructions: c.Text, AdditionalInstructions: "현장 추가", Photos: []Photo{company, own}, ClientPhotoIDs: []string{company.ID}, ClientPhotosSelected: true}
	live.rotate()
	separate := Project{ID: a.state.next(), Revision: 1, InfoRevision: 1, Number: "T-003", Name: "개별 입력", SpecialInstructions: c.Text}
	separate.rotate()
	a.state.Projects = append(a.state.Projects, live, separate)
	savedEvents := string(jsonRaw(a.state.Events))
	request := url.Values{"csrf": {"admin-csrf"}, "action": {"delete"}, "id": {c.ID}, "revision": {"1"}}
	if w := call(a, "POST", "/client-notes", request, cookie); w.Code != 303 {
		t.Fatal(w.Code, w.Body.String())
	}
	check := func(app *App) {
		v := app.projectView(*app.state.project(live.ID))
		if v.ClientID != "" || v.SpecialInstructions != "" || v.ClientPhotosSelected || len(v.ClientPhotoIDs) != 0 || v.InfoRevision <= live.InfoRevision ||
			v.AdditionalInstructions != "현장 추가" || len(v.Photos) != 1 || v.Photos[0].ID != own.ID || !v.HasSpecialInstructions {
			t.Fatal("live note or own data", v)
		}
		if app.state.project(separate.ID).SpecialInstructions != c.Text {
			t.Fatal("manual note cleared")
		}
		archived := shippingCurrentNotes(&app.state, *shippingRecord(&app.state, r.ID))
		if archived.Project.SpecialInstructions != c.Text || archived.Project.AdditionalInstructions != "수주 메모" ||
			len(archived.Project.Photos) != 2 || archived.ClientSourceID != "" || savedEvents != string(jsonRaw(app.state.Events)) {
			t.Fatal("history changed")
		}
	}
	check(a)
	fresh, e := newApp(a.dir)
	if e != nil {
		t.Fatal(e)
	}
	check(fresh)
}

func TestClientUnlinkManualClear(t *testing.T) {
	a := fixture(t)
	c := adminCookie(a)
	own := notesTestPhoto(t, a, "직접 사진.png", 189)
	p := &a.state.Projects[0]
	p.SpecialInstructions = "남은 글"
	p.AdditionalInstructions = "추가 글"
	p.Photos = []Photo{own}
	path := "/projects/1/clear-instructions"
	v := url.Values{"csrf": {"admin-csrf"}, "revision": {fmtID(p.InfoRevision)}, "confirm": {"clear-text"}}
	if w := call(a, "POST", path, v); w.Code == 303 && w.Header().Get("Location") == "/projects/1/info" {
		t.Fatal("unauthenticated clear")
	}
	v.Set("csrf", "bad")
	if w := call(a, "POST", path, v, c); w.Code != 403 {
		t.Fatal("csrf", w.Code)
	}
	v.Set("csrf", "admin-csrf")
	for _, test := range []string{"stale", "linked", "completed", "no-confirm"} {
		p = &a.state.Projects[0]
		v.Set("revision", fmtID(p.InfoRevision))
		p.ClientID = ""
		p.LegacyCompleted = false
		switch test {
		case "stale":
			v.Set("revision", "0")
		case "linked":
			p.ClientID = "other"
		case "completed":
			p.LegacyCompleted = true
		case "no-confirm":
			v.Del("confirm")
		}
		if w := call(a, "POST", path, v, c); w.Code != 409 || a.state.Projects[0].SpecialInstructions != "남은 글" {
			t.Fatal(test, w.Code)
		}
	}
	v.Set("confirm", "clear-text")
	if w := call(a, "POST", path, v, c); w.Code != 303 || w.Header().Get("Location") != "/projects/1/info" {
		t.Fatal(w.Code, w.Body.String())
	}
	fresh, e := newApp(a.dir)
	if e != nil {
		t.Fatal(e)
	}
	got := fresh.state.Projects[0]
	if got.SpecialInstructions != "" || got.AdditionalInstructions != "추가 글" || len(got.Photos) != 1 || got.Photos[0].ID != own.ID {
		t.Fatal("cleanup wrote other fields")
	}
}

func TestClientUnlinkBrowser248(t *testing.T) {
	if os.Getenv("ALPHA248_BROWSER") != "1" {
		t.Skip("optional browser test")
	}
	a := fixture(t)
	cookie := adminCookie(a)
	a.state.ClientNotes = []ClientNote{{ID: "example", Name: "예시업체", Revision: 1, Text: "공통 포장 지시"}}
	p := &a.state.Projects[0]
	p.Number = "DEMO-001"
	p.Name = "예시 자동화 라인"
	p.ClientID = "example"
	p.AdditionalInstructions = "출고 전 라벨 확인"
	other := Project{ID: a.state.next(), Name: "예시 조립 라인", Number: "DEMO-002", SpecialInstructions: "이전에 복사된 포장 지시", Revision: 1, InfoRevision: 1, AdditionalInstructions: "출고 전 라벨 확인"}
	other.rotate()
	a.state.Projects = append(a.state.Projects, other)
	srv := httptest.NewServer(a)
	defer srv.Close()
	cmd := exec.Command("node", "audit/browser-client-notes-v1.4.248.cjs", srv.URL, cookie.Name, cookie.Value, a.state.Board, fmtID(other.ID))
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
}
