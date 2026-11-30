package main

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

func talkMember139(a *App) *http.Cookie {
	id, value := token(), token()
	a.state.AdminAccounts = append(a.state.AdminAccounts, AdminAccount{ID: id, Username: "testmember", Name: "가상 관리자", Role: "admin", Enabled: true, Revision: 1})
	a.sessions[hashToken(value)] = Session{AccountID: id, AccountRevision: 1, CSRF: "member-csrf", Expires: time.Now().Add(time.Hour)}
	return &http.Cookie{Name: a.sessionCookie(), Value: value}
}
func talkFixture139(t *testing.T) (*App, *http.Cookie, string) {
	t.Helper()
	a := fixture(t)
	author := communityOwner(t, a)
	if w := communitySave(t, a, author, map[string]string{"csrf": a.state.Board, "author": "가상 작성자", "category": "work", "title": "가상 작업 안내", "text": "기존 본문"}, true); w.Code != 303 {
		t.Fatal(w.Code, w.Body.String())
	}
	post := &a.state.Community[0]
	post.Likes = []string{"synthetic-reader"}
	post.Comments = []CommunityComment{{ID: token(), Author: "가상 댓글", Text: "기존 댓글", Owner: "synthetic-comment", CreatedAt: time.Now()}}
	return a, adminCookie(a), post.ID
}
func TestTalkAdminOwnerEditPreservesMetadata139(t *testing.T) {
	a, owner, id := talkFixture139(t)
	member := talkMember139(a)
	before := *findCommunity(&a.state, id)
	accounts := string(jsonRaw(a.state.AdminAccounts))
	projects := string(jsonRaw(a.state.Projects))
	path := "/community-admin/" + id + "/edit"
	if w := call(a, "GET", path, nil, owner); w.Code != 200 || (!strings.Contains(w.Body.String(), "수정 저장") || !strings.Contains(w.Body.String(), "readonly")) {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := call(a, "GET", path, nil, member); w.Code != 403 {
		t.Fatal("other admin gained moderation", w.Code)
	}
	form := url.Values{"csrf": {"admin-csrf"}, "id": {id}, "revision": {fmtID(before.Revision)}, "author": {"작성자 위조"}, "category": {"suggestion"}, "title": {"최종관리자 수정"}, "text": {"수정 본문"}}
	if w := call(a, "POST", "/community-admin/save", form); w.Code != 401 {
		t.Fatal(w.Code)
	}
	form.Set("csrf", "wrong")
	if w := call(a, "POST", "/community-admin/save", form, owner); w.Code != 403 {
		t.Fatal("csrf", w.Code)
	}
	form.Set("csrf", "member-csrf")
	if w := call(a, "POST", "/community-admin/save", form, member); w.Code != 403 {
		t.Fatal("member", w.Code)
	}
	if string(jsonRaw(before)) != string(jsonRaw(*findCommunity(&a.state, id))) {
		t.Fatal("rejected requests changed post")
	}
	form.Set("csrf", "admin-csrf")
	if w := call(a, "POST", "/community-admin/save", form, owner); w.Code != 303 {
		t.Fatal(w.Code, w.Body.String())
	}
	after := findCommunity(&a.state, id)
	if after.Title != "최종관리자 수정" || after.Author != before.Author || after.Owner != before.Owner || !after.CreatedAt.Equal(before.CreatedAt) || string(jsonRaw(after.Photos)) != string(jsonRaw(before.Photos)) || string(jsonRaw(after.Comments)) != string(jsonRaw(before.Comments)) || string(jsonRaw(after.Likes)) != string(jsonRaw(before.Likes)) {
		t.Fatal("moderation lost original metadata")
	}
	if w := call(a, "POST", "/community-admin/save", form, owner); w.Code != 400 {
		t.Fatal("stale revision accepted", w.Code)
	}
	if w := call(a, "POST", "/community-admin/delete", url.Values{"csrf": {"admin-csrf"}, "id": {id}, "revision": {fmtID(before.Revision)}}, owner); w.Code != 400 {
		t.Fatal("stale delete accepted", w.Code)
	}
	if accounts != string(jsonRaw(a.state.AdminAccounts)) || projects != string(jsonRaw(a.state.Projects)) {
		t.Fatal("talk modified accounts or orders")
	}
	list := call(a, "GET", "/community-admin", nil, owner).Body.String()
	if !strings.Contains(list, "talk-admin-actions") || !strings.Contains(list, id+"/edit") {
		t.Fatal("missing direct controls")
	}
	if list := call(a, "GET", "/community-admin", nil, member).Body.String(); strings.Contains(list, "talk-admin-actions") {
		t.Fatal("owner quick controls leaked to member")
	}
}
func TestOutstandingCalendarCompletedReadOnly139(t *testing.T) {
	a, id, _ := cardOutstandingFixture(t)
	now := time.Now()
	a.state.Projects[0].Shipping.Completed = &now
	before := string(jsonRaw(a.state))
	path := "/order-outstanding/" + a.state.Board + "?projects=" + id
	if w := call(a, "GET", path, nil); w.Code != 404 {
		t.Fatal("normal active-only contract changed")
	}
	if w := call(a, "GET", path+"&calendar=1", nil); w.Code != 200 {
		t.Fatal("calendar completed order cannot be read", w.Code)
	}
	if before != string(jsonRaw(a.state)) {
		t.Fatal("calendar lookup changed saved data")
	}
	a.mu.Lock()
	a.state.Projects[0].Hidden = true
	a.mu.Unlock()
	if w := call(a, "GET", path+"&calendar=1", nil); w.Code != 404 {
		t.Fatal("calendar exposed hidden project", w.Code)
	}
}

func TestTalkManualOwnerEditKeepsFiles139(t *testing.T) {
	a, owner, _ := talkFixture139(t)
	member := talkMember139(a)
	post := ManualPost{ID: token(), Title: "가상 매뉴얼", Text: "원래 설명", Author: "가상 파일 작성자", Owner: "synthetic-owner", CreatedAt: time.Now(), Files: []ShippingAttachment{{ID: token(), Name: "synthetic.txt", Size: 4}}, Revision: 3}
	a.state.Manuals = []ManualPost{post}
	path := "/manuals-admin/" + post.ID + "/edit"
	if w := call(a, "GET", path, nil, member); w.Code != 403 {
		t.Fatal(w.Code)
	}
	if w := call(a, "GET", path, nil, owner); w.Code != 200 || !strings.Contains(w.Body.String(), "synthetic.txt") {
		t.Fatal(w.Code, w.Body.String())
	}
	v := url.Values{"csrf": {"wrong"}, "id": {post.ID}, "revision": {"3"}, "title": {"수정 매뉴얼"}, "text": {"수정 설명"}}
	if w := call(a, "POST", "/manuals-admin/update", v, owner); w.Code != 403 {
		t.Fatal(w.Code)
	}
	v.Set("csrf", "member-csrf")
	if w := call(a, "POST", "/manuals-admin/update", v, member); w.Code != 403 {
		t.Fatal(w.Code)
	}
	v.Set("csrf", "admin-csrf")
	if w := call(a, "POST", "/manuals-admin/update", v, owner); w.Code != 303 {
		t.Fatal(w.Code, w.Body.String())
	}
	actual := a.state.Manuals[0]
	if actual.Title != "수정 매뉴얼" || actual.Author != post.Author || actual.Owner != post.Owner || !actual.CreatedAt.Equal(post.CreatedAt) || string(jsonRaw(actual.Files)) != string(jsonRaw(post.Files)) {
		t.Fatal("manual edit lost original metadata/attachments")
	}
	if w := call(a, "POST", "/manuals-admin/update", v, owner); w.Code != 409 {
		t.Fatal("stale manual update accepted", w.Code)
	}
}
