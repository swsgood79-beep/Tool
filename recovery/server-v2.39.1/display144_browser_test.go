package main

import (
	"context"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestDisplay144Browser(t *testing.T) {
	if os.Getenv("ALPHA144_BROWSER") != "1" {
		t.Skip("optional Chromium synthetic integration")
	}
	a, id, _ := cardOutstandingFixture(t)
	a.state.OwnerName = "가상 최종관리자"
	a.state.Projects[0].Name = "가상 출고 수주"
	a.state.Projects[0].ShippingDueDate = day(time.Now())
	a.state.Projects[0].ShippingDueManaged = true
	owner := adminCookie(a)
	member := talkMember139(a)
	author := communityOwner(t, a)
	if w := communitySave(t, a, author, map[string]string{"csrf": a.state.Board, "author": "가상 작성자", "category": "work", "title": "좋아요 동작 검증용 가상 글", "text": strings.Repeat("가상 안내 문장입니다. 읽던 위치를 유지합니다.\n", 25)}, true); w.Code != 303 {
		t.Fatal(w.Code, w.Body.String())
	}
	post := &a.state.Community[0]
	post.Likes = []string{"synthetic-reader"}
	post.Comments = []CommunityComment{{ID: token(), Author: "가상 동료", Text: "보존할 기존 댓글", Owner: "synthetic-comment", CreatedAt: time.Now()}}
	original := *post
	// Independent synthetic completed order for the read-only time evidence UI.
	timeProject := a.state.Projects[1]
	if err := a.requestInspection(timeProject.ID, "combined", "가상 시간 작업자", timeProject.SettingForm, timeProject.CombinedForm); err != nil {
		t.Fatal(err)
	}
	timeRequested := time.Now().Add(-2 * time.Hour).Truncate(time.Second)
	if err := a.commitAnnouncement(func(s *State) error {
		p := s.project(timeProject.ID)
		p.Setting.Requested = &timeRequested
		p.Shipping.Requested = &timeRequested
		for i := range s.Events {
			if s.Events[i].ProjectID == p.ID {
				s.Events[i].RequestedAt = &timeRequested
				s.Events[i].Completed = &timeRequested
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	actor, _ := inspectionActor(&a.state, a.sessions[hashToken(owner.Value)])
	if err := a.approve(timeProject.ID, "combined", a.state.project(timeProject.ID).Setting.EventID, actor); err != nil {
		t.Fatal(err)
	}
	timeRecord := a.state.ShippingRecords[0]
	if w := shippingUpload(t, a, timeRecord.ID, 1, false); w.Code != 303 {
		t.Fatal(w.Code)
	}
	projects, accounts := string(jsonRaw(a.state.Projects)), string(jsonRaw(a.state.AdminAccounts))
	a.erpDBProbe = func(ctx context.Context, _ string) ERPDBReport {
		report := ERPDBReport{Status: "order_outstanding", Connected: true}
		orders, _ := ctx.Value(erpOrderOutstandingBatchKey{}).([]string)
		for _, order := range orders {
			if order == "TEST-001" {
				report.OutstandingRows = outstanding138Rows()
				report.OutstandingRows[0].Part = "TEST-S/P-0002-359L-V3"
				report.OutstandingRows[0].Due = "20261124"
				report.OutstandingRows[1].Due = "2026-11-24"
				report.OutstandingRows[2].Due = "20261231"
				report.OutstandingRows[3].Due = "20270108"
				report.OutstandingRows[4].Due = ""
				report.OutstandingRows[5].Due = "미정"
				for i := 0; i < 4; i++ {
					report.OutstandingRows[i].Robot = "TEST-ROBOT-01-750-L-V3"
				}
				report.OutstandingRows[5].Part = "TEST-PART-ENCODER-12345678901234567890123456789012345678901234567890"
			}
		}
		return report
	}
	server := httptest.NewServer(a)
	defer server.Close()
	options := map[string]any{"owner": map[string]string{"name": owner.Name, "value": owner.Value}, "member": map[string]string{"name": member.Name, "value": member.Value}, "board": a.state.Board, "id": id, "post": post.ID, "date": a.state.Projects[0].ShippingDueDate, "time_record": timeRecord.ID, "time_requested": inspectionStamp(&timeRequested), "time_completed": inspectionStamp(timeRecord.Project.Shipping.Completed)}
	cmd := exec.Command("node", "audit/browser-talk-mobile-v1.4.144.cjs", server.URL, string(jsonRaw(options)))
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if os.Getenv("ALPHA144_EDITOR_ONLY") != "1" {
		if err := cmd.Run(); err != nil {
			t.Fatal(err)
		}
	}
	cmd = exec.Command("node", "audit/browser-display-v1.4.144.cjs", server.URL, string(jsonRaw(options)))
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	actual := findCommunity(&a.state, original.ID)
	if actual == nil || actual.Author != original.Author || actual.Owner != original.Owner || !actual.CreatedAt.Equal(original.CreatedAt) || actual.Title != original.Title || actual.Text != original.Text || string(jsonRaw(actual.Photos)) != string(jsonRaw(original.Photos)) || string(jsonRaw(actual.Comments)) != string(jsonRaw(original.Comments)) || string(jsonRaw(actual.Likes)) != string(jsonRaw(original.Likes)) {
		t.Fatal("likes changed unrelated data or failed to toggle back")
	}
	if projects != string(jsonRaw(a.state.Projects)) || accounts != string(jsonRaw(a.state.AdminAccounts)) {
		t.Fatal("mobile display/back modified operating orders/accounts")
	}
}
