package main

import (
	"context"
	"net/http/httptest"
	"os"
	"os/exec"
	"testing"
	"time"
)

func TestTalkCalendar139Browser(t *testing.T) {
	if os.Getenv("ALPHA139_BROWSER") != "1" {
		t.Skip("optional Chromium synthetic integration")
	}
	a, id, empty := cardOutstandingFixture(t)
	a.state.OwnerName = "가상 최종관리자"
	a.state.Projects[0].Name = "가상 출고 수주"
	a.state.Projects[0].ShippingDueDate = day(time.Now())
	a.state.Projects[0].ShippingDueManaged = true
	a.state.Projects[1].ShippingDueDate = day(time.Now())
	a.state.Projects[1].ShippingDueManaged = true
	owner := adminCookie(a)
	member := talkMember139(a)
	author := communityOwner(t, a)
	if w := communitySave(t, a, author, map[string]string{"csrf": a.state.Board, "author": "가상 작업자", "category": "work", "title": "가상 작업 안내", "text": "가상 현장 게시글입니다."}, true); w.Code != 303 {
		t.Fatal(w.Code)
	}
	post := &a.state.Community[0]
	post.Likes = []string{"synthetic-reader"}
	post.Comments = []CommunityComment{{ID: token(), Author: "가상 동료", Text: "보존할 기존 댓글", Owner: "synthetic-comment", CreatedAt: time.Now()}}
	postID := post.ID
	original := *post
	manual := ManualPost{ID: token(), Title: "가상 매뉴얼", Text: "원래 설명", Author: "가상 파일 작성자", Owner: "synthetic-owner", CreatedAt: time.Now(), Files: []ShippingAttachment{{ID: token(), Name: "synthetic.pdf", Size: 4}}, Revision: 1}
	a.state.Manuals = []ManualPost{manual}
	projects, accounts := string(jsonRaw(a.state.Projects)), string(jsonRaw(a.state.AdminAccounts))
	a.erpDBProbe = func(ctx context.Context, _ string) ERPDBReport {
		report := ERPDBReport{Status: "order_outstanding", Connected: true}
		orders, _ := ctx.Value(erpOrderOutstandingBatchKey{}).([]string)
		for _, order := range orders {
			if order == "TEST-001" {
				report.OutstandingRows = outstanding138Rows()
				report.OutstandingRows[0].Part = "TEST-PART-ENC"
			}
		}
		return report
	}
	server := httptest.NewServer(a)
	defer server.Close()
	options := map[string]any{"owner": map[string]string{"name": owner.Name, "value": owner.Value}, "member": map[string]string{"name": member.Name, "value": member.Value}, "board": a.state.Board, "id": id, "empty": empty, "post": postID, "manual": manual.ID, "date": a.state.Projects[0].ShippingDueDate}
	command := exec.Command("node", "audit/browser-talk-calendar-v1.4.139.cjs", server.URL, string(jsonRaw(options)))
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
	if err := command.Run(); err != nil {
		t.Fatal(err)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	actual := findCommunity(&a.state, postID)
	if actual == nil || actual.Author != original.Author || actual.Owner != original.Owner || !actual.CreatedAt.Equal(original.CreatedAt) || string(jsonRaw(actual.Photos)) != string(jsonRaw(original.Photos)) || string(jsonRaw(actual.Comments)) != string(jsonRaw(original.Comments)) || string(jsonRaw(actual.Likes)) != string(jsonRaw(original.Likes)) {
		t.Fatal("browser edits lost original post metadata")
	}
	if projects != string(jsonRaw(a.state.Projects)) || accounts != string(jsonRaw(a.state.AdminAccounts)) {
		t.Fatal("talk/calendar modified orders or accounts")
	}
	if len(a.state.Manuals) != 1 || string(jsonRaw(a.state.Manuals[0].Files)) != string(jsonRaw(manual.Files)) || a.state.Manuals[0].Author != manual.Author {
		t.Fatal("manual editing changed attachments/author")
	}
	if len(a.state.Community) != 1 {
		t.Fatal("synthetic create/delete changed unrelated posts")
	}
}
