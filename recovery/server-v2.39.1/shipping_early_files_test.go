package main

import (
	"bytes"
	"context"
	"encoding/json"
	"filippo.io/age"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"testing"
)

func TestEarlyFilesBrowser271(t *testing.T) {
	if os.Getenv("EARLY_FILES_BROWSER") != "1" {
		t.Skip("optional browser")
	}
	a := fixture(t)
	a.state.OwnerName = "가상 관리자"
	cookie := adminCookie(a)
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
	cfg := map[string]any{"board": a.state.Board, "cookie": map[string]string{"name": cookie.Name, "value": cookie.Value}}
	cmd := exec.Command("node", "audit/browser-early-files-271.cjs", srv.URL, string(jsonRaw(cfg)))
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	if len(a.state.ShippingPhotoDrafts) != 0 || len(a.state.ShippingRecords) != 3 {
		t.Fatal("wrong record count")
	}
	for _, rec := range a.state.ShippingRecords {
		if len(rec.Attachments) != 2 || rec.ArchivedAt == nil || len(rec.Photos) != 1 {
			t.Fatal("incomplete archive")
		}
	}
}
func earlyFilePost(a *App, path string, data []byte, c *http.Cookie) *httptest.ResponseRecorder {
	r := httptest.NewRequest("POST", "http://127.0.0.1:18791"+path, bytes.NewReader(data))
	if c != nil {
		r.AddCookie(c)
		r.Header.Set("X-CSRF-Token", a.sessions[hashToken(c.Value)].CSRF)
	}
	w := httptest.NewRecorder()
	a.ServeHTTP(w, r)
	return w
}
func TestEarlyFilesLifecycle271(t *testing.T) {
	a := fixture(t)
	owner := adminCookie(a)
	teamManager(t, a, "blocked", &AdminMenus{Machining: true})
	denied := memberInspectorCookie(a, "blocked")
	teamManager(t, a, "allowed", &AdminMenus{Production: true})
	manager := memberInspectorCookie(a, "allowed")
	p := a.state.Projects[0]
	base := "/shipping-photo-admin/" + fmtID(p.ID) + "/attachment/draft/"
	content := bytes.Repeat([]byte("part"), (shippingAttachmentChunk/4)+6)
	meta := jsonRaw(map[string]any{"Name": "테스트.prm2", "Kind": "file", "Size": len(content), "Key": token()})
	for _, c := range []*http.Cookie{nil, denied} {
		if w := earlyFilePost(a, base+"start", meta, c); w.Code != 401 && w.Code != 403 {
			t.Fatal(w.Code)
		}
	}
	before := jsonRaw(a.state.Projects)
	w := earlyFilePost(a, base+"start", meta, manager)
	var upload struct{ ID string }
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &upload) != nil || upload.ID == "" {
		t.Fatal(w.Code, w.Body.String())
	}
	for n, body := range [][]byte{content[:shippingAttachmentChunk], content[shippingAttachmentChunk:]} {
		if w = earlyFilePost(a, base+"chunk?upload="+upload.ID+"&part="+fmtID(int64(n)), body, manager); w.Code != 200 {
			t.Fatal(w.Code, w.Body.String())
		}
	}
	for i := 0; i < 2; i++ {
		if w = earlyFilePost(a, base+"finish?upload="+upload.ID, nil, manager); w.Code != 200 {
			t.Fatal(w.Code, w.Body.String())
		}
	}
	if len(a.state.ShippingRecords) != 0 || len(a.state.ShippingPhotoDrafts) != 1 || len(a.state.ShippingPhotoDrafts[0].Attachments) != 1 || !bytes.Equal(before, jsonRaw(a.state.Projects)) {
		t.Fatal("draft changed business state")
	}
	if w = earlyFilePost(a, base+"delete", jsonRaw(upload), manager); w.Code != 403 {
		t.Fatal("owner only", w.Code)
	}
	if w = call(a, "GET", base+"file/"+upload.ID, nil, denied); w.Code != 403 {
		t.Fatal("read permission", w.Code)
	}
	check := func(app *App) {
		c := adminCookie(app)
		w := call(app, "GET", base+"file/"+upload.ID, nil, c)
		if w.Code != 200 || !bytes.Equal(w.Body.Bytes(), content) {
			t.Fatal("file changed", w.Code, w.Body.Len())
		}
	}
	fresh, err := newApp(a.dir)
	if err != nil {
		t.Fatal(err)
	}
	check(fresh)
	identity, _ := age.GenerateX25519Identity()
	key := RecoveryKey{1, repository, token(), identity.String()}
	a.state.Integration.Backup.Key = key
	data, err := a.portable(a.state)
	if err != nil {
		t.Fatal(err)
	}
	restored, err := newApp(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err = restored.restorePortable(key, data); err != nil {
		t.Fatal(err)
	}
	check(restored)
	ctx := context.Background()
	path, err := buildPortableFile(ctx, a.dir, t.TempDir(), a.state, nil)
	if err != nil {
		t.Fatal(err)
	}
	v, err := verifyPortableFile(ctx, path, t.TempDir(), key, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	streamed, err := newApp(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err = streamed.applyVerifiedPortable(v); err != nil {
		t.Fatal(err)
	}
	check(streamed)
	rec := approveShipment(t, a)
	if rec.ArchivedAt != nil || len(rec.Attachments) != 1 || len(a.state.ShippingPhotoDrafts) != 0 {
		t.Fatal("file did not follow approval")
	}
	if w = earlyFilePost(a, base+"start", meta, owner); w.Code != 404 {
		t.Fatal("stale page accepted", w.Code)
	}
	if w = call(a, "GET", "/shipping-records/"+a.state.Board+"/"+rec.ID+"/attachment/file/"+upload.ID, nil); !bytes.Equal(w.Body.Bytes(), content) {
		t.Fatal(w.Code)
	}
	if err = a.transaction(func(s *State) error { s.Projects[0].Shipping.Completed = nil; return nil }); err != nil {
		t.Fatal(err)
	}
	check(a)
	if w = earlyFilePost(a, base+"delete", jsonRaw(upload), owner); w.Code != 200 {
		t.Fatal("delete", w.Code, w.Body.String())
	}
	if w = call(a, "GET", base+"file/"+upload.ID, nil, owner); w.Code != 404 {
		t.Fatal(w.Code)
	}
}
