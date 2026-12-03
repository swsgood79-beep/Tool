package main

import (
	"fmt"
	"net/http/httptest"
	"os"
	"os/exec"
	"testing"
	"time"
)

func TestThemeAudit157Browser(t *testing.T) {
	if os.Getenv("THEME157_BROWSER") != "1" {
		t.Skip("optional broad theme audit")
	}
	a := exportFixture(t)
	cookie := adminCookie(a)
	now := time.Now()
	p := &a.state.Projects[0]
	p.Name = "가상 점검 수주"
	p.SpecialInstructions = "가상 특이사항"
	p.AdditionalInstructions = "추가 점검 안내"
	a.state.Events = append(a.state.Events, Event{ID: 9101, ProjectID: p.ID, Order: p.Number, Project: p.Name, Worker: "가상 작업자", Note: "센서 연결 상태를 확인해 주세요.", IsNote: true, Active: true, Completed: &now}, Event{ID: 9102, ProjectID: p.ID, Order: p.Number, Project: p.Name, Worker: "가상 작업자", Inspection: "setting", InspectionName: "세팅검사", Active: true, Completed: &now})
	a.state.ClientNotes = append(a.state.ClientNotes, ClientNote{ID: "theme-client", Name: "가상 업체", Text: "작업 전 점검 안내", Revision: 1})
	routes := []string{"/", "/projects/new", "/inspection-requests", "/designers", "/client-notes", "/client-notes/theme-client/edit", "/unread", "/records/9101/edit", "/records/9102/edit", "/settings", "/backup", "/phone", "/mobile-access", "/market-settings", "/schedule", "/report-settings", "/tts-settings", "/admin-accounts", "/inspection-inspectors", "/data-storage", "/announcements", "/nearby-food", "/ui-display-settings", "/purchasing-settings", "/machining-admin", "/machining?preview=1", "/machining-admin/import", "/machining-admin/certificates", "/shipping-archive-admin", "/shipping-archive-admin/" + a.state.ShippingRecords[0].ID, "/work/" + a.state.Board, "/community/" + a.state.Board, "/manuals/" + a.state.Board}
	for _, part := range []string{"edit", "info", "inspection", "delete"} {
		routes = append(routes, fmt.Sprintf("/projects/%d/%s", p.ID, part))
	}
	server := httptest.NewServer(a)
	defer server.Close()
	cmd := exec.Command("node", "audit/browser-theme-audit-v1.4.157.cjs", server.URL, string(jsonRaw(map[string]any{"cookie": map[string]string{"name": cookie.Name, "value": cookie.Value}, "routes": routes})))
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if e := cmd.Run(); e != nil {
		t.Fatal(e)
	}
}
