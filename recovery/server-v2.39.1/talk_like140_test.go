package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func jsonLike140(a *App, path string, form url.Values, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	r := httptest.NewRequest("POST", "http://127.0.0.1:18791"+path, strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r.Header.Set("Accept", "application/json")
	for _, cookie := range cookies {
		r.AddCookie(cookie)
	}
	w := httptest.NewRecorder()
	a.ServeHTTP(w, r)
	return w
}
func TestTalkLikeInlineAndFallback140(t *testing.T) {
	for _, role := range []string{"worker", "owner", "member"} {
		t.Run(role, func(t *testing.T) {
			a, admin, id := talkFixture139(t)
			viewer := communityOwner(t, a)
			base := "/community/" + a.state.Board
			csrf := a.state.Board
			cookies := []*http.Cookie{viewer}
			if role != "worker" {
				base = "/community-admin"
				csrf = "admin-csrf"
				if role == "member" {
					admin = talkMember139(a)
					csrf = "member-csrf"
				}
				cookies = append(cookies, admin)
			}
			original := *findCommunity(&a.state, id)
			projects, accounts := string(jsonRaw(a.state.Projects)), string(jsonRaw(a.state.AdminAccounts))
			values := url.Values{"csrf": {csrf}, "id": {id}, "return_category": {"work"}, "return_q": {"가상 안내"}, "return_page": {"2"}}
			for index, liked := range []bool{true, false} {
				w := jsonLike140(a, base+"/like", values, cookies...)
				var response struct {
					OK, Liked bool
					ID        string
					Likes     int
					Revision  int64
				}
				if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &response) != nil || !response.OK || response.ID != id || response.Liked != liked || response.Likes != len(original.Likes)+1-index || response.Revision != original.Revision+int64(index+1) {
					t.Fatal(w.Code, w.Body.String())
				}
				if w.Header().Get("Location") != "" {
					t.Fatal("JSON like redirected")
				}
			}
			current := findCommunity(&a.state, id)
			if current.Author != original.Author || current.Owner != original.Owner || !current.CreatedAt.Equal(original.CreatedAt) || string(jsonRaw(current.Photos)) != string(jsonRaw(original.Photos)) || string(jsonRaw(current.Comments)) != string(jsonRaw(original.Comments)) || string(jsonRaw(current.Likes)) != string(jsonRaw(original.Likes)) {
				t.Fatal("like changed unrelated post fields")
			}
			w := call(a, "POST", base+"/like", values, cookies...)
			location, e := url.Parse(w.Header().Get("Location"))
			if w.Code != 303 || e != nil || location.Path != base+"/"+id || location.Fragment != "talk-like" || location.Query().Get("q") != "가상 안내" || location.Query().Get("page") != "2" {
				t.Fatal("fallback returned to list or lost context", w.Code, w.Header())
			}
			if projects != string(jsonRaw(a.state.Projects)) || accounts != string(jsonRaw(a.state.AdminAccounts)) {
				t.Fatal("like changed orders/accounts")
			}
			before := string(jsonRaw(a.state))
			values.Set("csrf", "wrong")
			if w := jsonLike140(a, base+"/like", values, cookies...); w.Code != 403 {
				t.Fatal("csrf bypass", w.Code)
			}
			if before != string(jsonRaw(a.state)) {
				t.Fatal("failed csrf mutated state")
			}
		})
	}
}

func TestTalkReactionReturnAndAnonymousGuard140(t *testing.T) {
	for _, role := range []string{"worker", "owner", "member"} {
		t.Run(role, func(t *testing.T) {
			a, admin, id := talkFixture139(t)
			viewer := communityOwner(t, a)
			base := "/community/" + a.state.Board
			csrf := a.state.Board
			cookies := []*http.Cookie{viewer}
			if role != "worker" {
				base = "/community-admin"
				csrf = "admin-csrf"
				if role == "member" {
					admin = talkMember139(a)
					csrf = "member-csrf"
				}
				cookies = append(cookies, admin)
				if w := jsonLike140(a, base+"/like", url.Values{"csrf": {csrf}, "id": {id}}); w.Code != 401 {
					t.Fatal("anonymous admin like", w.Code)
				}
			}
			original := string(jsonRaw(findCommunity(&a.state, id).Comments))
			form := url.Values{"csrf": {csrf}, "id": {id}, "author": {"가상 댓글 작성자"}, "text": {"가상 새 댓글"}}
			w := call(a, "POST", base+"/comment", form, cookies...)
			if w.Code != 303 || w.Header().Get("Location") != base+"/"+id+"#comments" {
				t.Fatal("comment returned to list", w.Code, w.Header())
			}
			n := findCommunity(&a.state, id)
			form.Set("comment", n.Comments[len(n.Comments)-1].ID)
			w = call(a, "POST", base+"/delete-comment", form, cookies...)
			if w.Code != 303 || w.Header().Get("Location") != base+"/"+id+"#comments" {
				t.Fatal("comment delete returned to list", w.Code, w.Header())
			}
			if original != string(jsonRaw(findCommunity(&a.state, id).Comments)) {
				t.Fatal("unrelated comments changed")
			}
		})
	}
}
