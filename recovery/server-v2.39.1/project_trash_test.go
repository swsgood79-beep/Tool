package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"testing"
	"time"
)

func projectTrashFixture(t *testing.T) (*App, Photo) {
	t.Helper()
	a := fixture(t)
	photo := duplicateTestPhoto(t, a, 210, true)
	now := time.Now()
	if err := a.transaction(func(s *State) error {
		p := &s.Projects[0]
		p.Name = "가상 수주 복원 시험"
		p.SpecialInstructions = "보관할 작업 지시"
		p.Photos = []Photo{photo}
		p.Setting = Stage{EventID: s.next(), Pending: true, Requested: &now, Worker: "시험 작업자"}
		s.Events = append(s.Events, Event{
			ID: p.Setting.EventID, ProjectID: p.ID, Revision: 1, Order: p.Number,
			Pending: true, Unread: true, RequestedAt: &now, Inspection: "setting",
		})
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	return a, photo
}

func TestProjectTrashRestoresPhotosAndPendingRequest(t *testing.T) {
	a, photo := projectTrashFixture(t)
	before := a.state.Projects[0]
	cookie := adminCookie(a)
	csrf := a.sessions[hashToken(cookie.Value)].CSRF
	result := call(a, "POST", "/projects/1/delete", url.Values{"csrf": {csrf}, "confirm": {"1"}}, cookie)
	if result.Code != 303 || len(a.state.Projects) != 0 || len(a.state.Events) != 0 || len(a.state.DeletedProjects) != 1 {
		t.Fatal("project or pending event was not moved to the trash", result.Code)
	}
	if backupEmpty(a.state) || len(backupAssets(a.state)) != 1 {
		t.Fatal("trash was omitted from the backup")
	}
	a.pruneCommunityPhotos([]Photo{photo})
	original, err := shippingExportPhoto(a.dir, photo)
	if err != nil {
		t.Fatal(err)
	}
	if r := call(a, "GET", "/projects/1/photos/"+photo.ID, nil, cookie); r.Code != 404 {
		t.Fatal("deleted photo still visible at live endpoint", r.Code)
	}

	fresh, err := newApp(a.dir)
	if err != nil {
		t.Fatal(err)
	}
	cookie = adminCookie(fresh)
	form := url.Values{"csrf": {fresh.sessions[hashToken(cookie.Value)].CSRF}, "id": {"1"}, "revision": {fmtID(before.Revision)}}
	teamManager(t, fresh, "trash-inspector", &AdminMenus{Production: true})
	member := memberInspectorCookie(fresh, "trash-inspector")
	if r := call(fresh, "GET", "/projects/trash", nil, member); r.Code != 403 {
		t.Fatal("non-owner could view trash", r.Code)
	}
	if r := call(fresh, "POST", "/projects/trash", url.Values{"id": {"1"}}, cookie); r.Code != 403 {
		t.Fatal("restore accepted without CSRF", r.Code)
	}
	if err := fresh.transaction(func(s *State) error {
		other := Project{ID: s.next(), Number: before.Number, Name: "별도 수주", Revision: 1, InfoRevision: 1}
		other.rotate()
		s.Projects = append(s.Projects, other)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if r := call(fresh, "POST", "/projects/trash", form, cookie); r.Code != 409 || len(fresh.state.DeletedProjects) != 1 {
		t.Fatal("conflicting order was overwritten", r.Code)
	}
	if err := fresh.transaction(func(s *State) error {
		s.Projects[0].Number = "다른-시험-수주"
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	if r := call(fresh, "POST", "/projects/trash", form, cookie); r.Code != 303 || len(fresh.state.DeletedProjects) != 0 {
		t.Fatal("restore failed", r.Code)
	}
	p := fresh.state.project(1)
	if p == nil || p.SpecialInstructions != before.SpecialInstructions || p.Setting.EventID != before.Setting.EventID ||
		p.SettingForm == before.SettingForm || len(fresh.state.Events) != 1 || !fresh.state.Events[0].Pending || len(fresh.state.Projects) != 2 {
		t.Fatal("restored project, event, or unrelated order was not preserved")
	}
	if response := call(fresh, "GET", "/projects/1/photos/"+photo.ID, nil, cookie); response.Code != 200 || !bytes.Equal(response.Body.Bytes(), original) {
		t.Fatal("restored photo differs", response.Code)
	}
}

func TestProjectTrashSurvivesPortableBackup(t *testing.T) {
	a, photo := projectTrashFixture(t)
	cookie := adminCookie(a)
	native := call(a, "POST", "/projects/1/delete", url.Values{"csrf": {a.sessions[hashToken(cookie.Value)].CSRF}, "confirm": {"1"}}, cookie)
	if native.Code != 303 {
		t.Fatal("delete failed", native.Code)
	}
	keyResponse := call(a, "POST", "/backup/key", url.Values{"csrf": {a.sessions[hashToken(cookie.Value)].CSRF}}, cookie)
	if keyResponse.Code >= 400 || a.state.Integration.Backup.Key.Identity == "" {
		t.Fatal("backup key fixture unavailable", keyResponse.Code)
	}
	dir := t.TempDir()
	ctx := context.Background()
	path, err := buildPortableFile(ctx, a.dir, dir, a.state, nil)
	if err != nil {
		t.Fatal(err)
	}
	v, err := verifyPortableFile(ctx, path, dir, a.state.Integration.Backup.Key, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	fresh, err := newApp(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := fresh.applyVerifiedPortable(v); err != nil {
		t.Fatal(err)
	}
	if backupEmpty(fresh.state) || len(fresh.state.DeletedProjects) != 1 {
		t.Fatal("backup restored without its trash")
	}
	if err := fresh.restoreDeletedProject(1, fresh.state.DeletedProjects[0].Project.Revision); err != nil {
		t.Fatal(err)
	}
	original, err := shippingExportPhoto(a.dir, photo)
	if err != nil {
		t.Fatal(err)
	}
	recovered, err := shippingExportPhoto(fresh.dir, fresh.state.Projects[0].Photos[0])
	if err != nil || !bytes.Equal(original, recovered) {
		t.Fatal("backup lost the photo", err)
	}
}

func TestProjectTrashBrowser215(t *testing.T) {
	if os.Getenv("TRASH215_BROWSER") != "1" {
		t.Skip("optional Chromium")
	}
	a, _ := projectTrashFixture(t)
	owner := adminCookie(a)
	server := httptest.NewServer(a)
	defer server.Close()
	cmd := exec.Command("node", "audit/browser-project-trash-v1.4.215.cjs", server.URL, owner.Name, owner.Value)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	if len(a.state.Projects) != 1 || len(a.state.DeletedProjects) != 0 {
		t.Fatal("browser did not restore the order")
	}
}

func TestProjectTrashPreservesLegacyCompletion(t *testing.T) {
	a := fixture(t)
	completed := time.Now().Add(-time.Hour)
	if err := a.transaction(func(s *State) error {
		s.Projects[0].Shipping.Completed = &completed
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := a.transaction(func(s *State) error {
		s.Projects[0].LegacyCompleted = true
		s.Projects[0].Shipping.Completed = nil
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	cookie := adminCookie(a)
	csrf := a.sessions[hashToken(cookie.Value)].CSRF
	if r := call(a, "POST", "/projects/1/delete", url.Values{"csrf": {csrf}, "confirm": {"1"}}, cookie); r.Code != 303 {
		t.Fatal("delete failed", r.Code)
	}
	if err := a.restoreDeletedProject(1, a.state.DeletedProjects[0].Project.Revision); err != nil {
		t.Fatal(err)
	}
	host, err := objectFor(a.state, "projects-v2.dat")
	if err != nil {
		t.Fatal(err)
	}
	var saved string
	row := objectsByID(host["Projects"], "ID")["1"]
	if err := json.Unmarshal(row["Completed"], &saved); err != nil || saved != timeString(&completed) {
		t.Fatal("legacy completion timestamp changed", saved, err)
	}
}
