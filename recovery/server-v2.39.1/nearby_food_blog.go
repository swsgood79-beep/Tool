package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

func foodBlogHasKey(cfg FoodSettings) bool { _, e := foodBlogKey(cfg); return e == nil }
func foodBlogKey(cfg FoodSettings) (string, error) {
	if len(cfg.KeyCipher) > 0 {
		b, e := unprotect(cfg.KeyCipher)
		if e != nil || len(b) == 0 {
			return "", errors.New("저장된 Gemini 키를 읽지 못했습니다")
		}
		return string(b), nil
	}
	key := strings.TrimSpace(os.Getenv("GEMINI_API_KEY"))
	if key == "" {
		return "", errors.New("Gemini API 키를 설정에 저장해 주세요")
	}
	return key, nil
}
func foodBlogDraft(s *State, id string) *FoodBlogDraft {
	for i := range s.FoodBlogDrafts {
		if s.FoodBlogDrafts[i].ID == id {
			return &s.FoodBlogDrafts[i]
		}
	}
	return nil
}
func foodBlogView(d FoodBlogDraft) map[string]any {
	images := []string{}
	if d.Content.Version == 2 {
		for i, m := range d.Content.Media {
			raw := ""
			if m.Photo != nil {
				raw = fmt.Sprintf("/nearby-food/blog/image/%s/%d/%s", d.ID, i, m.Photo.ID)
			}
			images = append(images, raw)
		}
	} else {
		for i, section := range d.Content.Sections {
			raw := ""
			if section.Photo != nil {
				raw = fmt.Sprintf("/nearby-food/blog/image/%s/%d/%s", d.ID, i, section.Photo.ID)
			}
			images = append(images, raw)
		}
	}
	menuURLs := []string{}
	for i, m := range d.Content.MenuPhotos {
		raw := ""
		if m.Photo != nil {
			raw = fmt.Sprintf("/nearby-food/blog/image/%s/%d/%s", d.ID, 5+i, m.Photo.ID)
		}
		menuURLs = append(menuURLs, raw)
	}
	return map[string]any{"menu_photo_urls": menuURLs, "id": d.ID, "revision": d.Revision, "topic": d.Topic, "created": d.CreatedAt.In(kst).Format("2006.01.02 15:04"), "content": d.Content, "image_urls": images, "post_id": d.PostID, "usage": d.Usage}
}
func foodBlogAllPhotos(content FoodBlogContent) []Photo {
	var photos []Photo
	if content.Version == 2 {
		for _, m := range append(append([]FoodBlogMedia{}, content.Media...), content.MenuPhotos...) {
			if m.Photo != nil {
				photos = append(photos, *m.Photo)
			}
		}
		return photos
	}
	for _, section := range content.Sections {
		if section.Photo != nil {
			photos = append(photos, *section.Photo)
		}
	}
	return photos
}

// Caller holds a.mu and has already checked the representative administrator.
func (a *App) foodBlogHTTP(w http.ResponseWriter, r *http.Request, session Session, cfg FoodSettings) bool {
	fail := func(message string, status int) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(status)
		current := foodSettings(&a.state)
		used := current.Analyses
		if current.Month != time.Now().In(kst).Format("2006-01") {
			used = 0
		}
		jsonReply(w, map[string]any{"ok": false, "error": message, "used": used})
	}
	if r.URL.Path == "/nearby-food/blog/progress" && r.Method == "GET" {
		p := a.foodBlogProgress
		if !equal(p.Run, r.URL.Query().Get("run")) || !equal(p.Session, hashToken(session.CSRF)) || time.Since(p.At) > 10*time.Minute {
			http.NotFound(w, r)
			return true
		}
		jsonReply(w, map[string]any{"stage": p.Stage, "done": !a.foodBusy})
		return true
	}
	if strings.HasPrefix(r.URL.Path, "/nearby-food/blog/image/") && r.Method == "GET" {
		fields := strings.Split(strings.TrimPrefix(r.URL.Path, "/nearby-food/blog/image/"), "/")
		if len(fields) != 3 {
			http.NotFound(w, r)
			return true
		}
		d := foodBlogDraft(&a.state, fields[0])
		index, e := strconv.Atoi(fields[1])
		var photo *Photo
		if d != nil && e == nil && index >= 0 {
			if d.Content.Version == 2 {
				if index < len(d.Content.Media) {
					photo = d.Content.Media[index].Photo
				} else if index >= 5 && index-5 < len(d.Content.MenuPhotos) {
					photo = d.Content.MenuPhotos[index-5].Photo
				}
			} else if index < len(d.Content.Sections) {
				photo = d.Content.Sections[index].Photo
			}
		}
		if photo == nil || photo.ID != fields[2] {
			http.NotFound(w, r)
			return true
		}
		a.photo(w, r, []Photo{*photo}, fields[2])
		return true
	}
	if r.Method != "POST" {
		http.Error(w, "POST 요청이 필요합니다", 405)
		return true
	}
	if number(r.FormValue("revision")) != cfg.Revision {
		fail("다른 화면에서 설정이 바뀌었습니다. 새로고침 후 확인해 주세요", 409)
		return true
	}
	switch r.URL.Path {
	case "/nearby-food/blog/generate":
		if a.foodBusy {
			fail("다른 분석이 진행 중입니다", 409)
			return true
		}
		topic, notes := strings.TrimSpace(r.FormValue("topic")), strings.TrimSpace(strings.ReplaceAll(r.FormValue("notes"), "\r\n", "\n"))
		originalNotes := notes
		if topic == "" || !foodPlain(topic, 300) || !foodPlain(notes, 12000) {
			fail("주제300자·확인 자료1만2천자 이내로 입력해 주세요", 400)
			return true
		}
		if len(a.state.FoodBlogDrafts) >= 1000 {
			fail("저장된 블로그 초안을 정리한 후 이용해 주세요", 409)
			return true
		}
		if id := r.FormValue("food_draft"); id != "" {
			d := foodDraft(&a.state, id)
			index, e := strconv.Atoi(r.FormValue("selected"))
			if d == nil || e != nil || index < 0 || index >= len(d.Venues) {
				fail("선택한 식당 초안을 확인해 주세요", 400)
				return true
			}
			original := d.Venues[index]
			venue := original
			if raw := r.FormValue("venue"); raw != "" {
				if len(raw) > 24000 || json.Unmarshal([]byte(raw), &venue) != nil || validateFoodVenue(venue, len(d.Sources)) != nil || venue.Name != original.Name || venue.Address != original.Address {
					fail("선택한 식당의 이름·주소·메뉴를 확인해 주세요", 400)
					return true
				}
			}
			facts := map[string]any{"name": original.Name, "address": original.Address, "summary": venue.Summary, "hours": venue.Hours, "menus": venue.Menus}
			notes += "\n선택한 식당 확인 자료:\n" + string(jsonRaw(facts))
		}
		key, e := foodBlogKey(cfg)
		if e != nil {
			fail(e.Error(), 400)
			return true
		}
		if a.foodBlogGenerate == nil {
			if _, _, _, e := foodBlogNaverKeys(cfg); e != nil {
				fail(e.Error(), 400)
				return true
			}
		}
		run := r.FormValue("run")
		if run == "" {
			run = token()
		}
		if !validPhotoID.MatchString(run) {
			fail("요청 정보를 다시 확인해 주세요", 400)
			return true
		}
		month := time.Now().In(kst).Format("2006-01")
		if cfg.Month != month {
			cfg.Month, cfg.Analyses = month, 0
		}
		if cfg.Analyses >= cfg.MonthlyLimit {
			fail("설정한 이달 분석 횟수 한도에 도달했습니다", 429)
			return true
		}
		cfg.Analyses++
		if e = a.commitAnnouncement(func(s *State) error { s.Food = &cfg; return nil }); e != nil {
			fail("분석 횟수를 저장하지 못해 외부 요청하지 않았습니다", 500)
			return true
		}
		a.foodBusy = true
		a.foodBlogProgress = FoodBlogProgress{Run: run, Session: hashToken(session.CSRF), Stage: 1, At: time.Now()}
		a.mu.Unlock()
		ctx, cancel := context.WithTimeout(r.Context(), 230*time.Second)
		var content FoodBlogContent
		var usage FoodUsage
		var generateErr error
		var research *FoodRestaurantEvidence
		var newPhotos []Photo
		if a.foodBlogGenerate != nil {
			content, usage, generateErr = a.foodBlogGenerate(ctx, key, topic, notes)
			if generateErr == nil {
				if e := validateFoodBlog(content); e != nil {
					generateErr = e
				} else {
					content, newPhotos = a.populateFoodBlogImages(ctx, cfg, content)
				}
			}
		} else {
			progress := func(stage int) {
				a.mu.Lock()
				if a.foodBlogProgress.Run == run {
					a.foodBlogProgress.Stage = stage
					a.foodBlogProgress.At = time.Now()
				}
				a.mu.Unlock()
			}
			content, usage, research, newPhotos, generateErr = a.runRestaurantBlog(ctx, cfg, key, topic, notes, progress)
			if generateErr == nil {
				generateErr = validateFoodBlog(content)
			}
		}
		cancel()
		a.mu.Lock()
		a.foodBusy = false
		current, valid := a.session(r)
		if !valid || current.AccountID != "" || !equal(current.CSRF, session.CSRF) {
			a.pruneCommunityPhotos(newPhotos)
			fail("로그인 상태가 바뀌어 결과를 저장하지 않았습니다", 403)
			return true
		}
		if foodSettings(&a.state).Revision != cfg.Revision {
			a.pruneCommunityPhotos(newPhotos)
			fail("생성 중 설정이 바뀌어 결과를 저장하지 않았습니다", 409)
			return true
		}
		if generateErr != nil {
			a.pruneCommunityPhotos(newPhotos)
			fail(strings.ReplaceAll(generateErr.Error(), key, "[키 숨김]"), 502)
			return true
		}
		draft := FoodBlogDraft{Research: research, ID: token(), Revision: 1, Topic: topic, Notes: originalNotes, CreatedAt: time.Now(), Content: content, Usage: usage}
		if e = a.commitAnnouncement(func(s *State) error { s.FoodBlogDrafts = append(s.FoodBlogDrafts, draft); return nil }); e != nil {
			a.pruneCommunityPhotos(newPhotos)
			fail("블로그 초안을 저장하지 못했습니다", 500)
			return true
		}
		jsonReply(w, map[string]any{"ok": true, "draft": foodBlogView(draft), "used": foodSettings(&a.state).Analyses})
		return true
	case "/nearby-food/blog/images":
		if a.foodBusy {
			fail("다른 분석이 진행 중입니다", 409)
			return true
		}
		draft := foodBlogDraft(&a.state, r.FormValue("draft"))
		if draft == nil {
			fail("블로그 초안을 선택해 주세요", 404)
			return true
		}
		if number(r.FormValue("draft_revision")) != draft.Revision {
			fail("다른 화면에서 초안이 바뀌었습니다", 409)
			return true
		}
		id, rev := draft.ID, draft.Revision
		var content FoodBlogContent
		_ = json.Unmarshal(jsonRaw(draft.Content), &content)
		oldPhotos := foodBlogAllPhotos(content)
		a.foodBusy = true
		a.mu.Unlock()
		ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
		var newPhotos []Photo
		var refreshErr error
		if content.Version == 2 {
			search := a.foodRestaurantImages
			if search == nil {
				search = restaurantImages
			}
			var candidates []FoodRestaurantImage
			candidates, refreshErr = search(ctx, cfg, draft.Topic)
			if refreshErr == nil || !a.testMode || a.foodPlacePhotoCollect != nil {
				refreshErr = nil
				research := FoodRestaurantEvidence{Query: draft.Topic, Images: candidates}
				if draft.Research != nil {
					research = *draft.Research
					research.Images = candidates
				}
				content.Media, newPhotos = a.restaurantPreferredPhotos(ctx, cfg, research, content.Media)
			}
		} else {
			content, newPhotos = a.populateFoodBlogImages(ctx, cfg, content)
		}
		cancel()
		a.mu.Lock()
		a.foodBusy = false
		current, valid := a.session(r)
		latest := foodBlogDraft(&a.state, id)
		if !valid || current.AccountID != "" || !equal(current.CSRF, session.CSRF) {
			a.pruneCommunityPhotos(newPhotos)
			fail("로그인 상태가 바뀌었습니다", 403)
			return true
		}
		if latest == nil || latest.Revision != rev || foodSettings(&a.state).Revision != cfg.Revision {
			a.pruneCommunityPhotos(newPhotos)
			fail("설정이나 초안이 바뀌어 새 사진을 반영하지 않았습니다", 409)
			return true
		}
		if refreshErr != nil {
			a.pruneCommunityPhotos(newPhotos)
			fail(refreshErr.Error(), 502)
			return true
		}
		if e := a.commitAnnouncement(func(s *State) error { d := foodBlogDraft(s, id); d.Content = content; d.Revision++; return nil }); e != nil {
			a.pruneCommunityPhotos(newPhotos)
			fail("사진 교체를 저장하지 못했습니다. 기존 사진을 유지합니다", 500)
			return true
		}
		a.pruneCommunityPhotos(oldPhotos)
		jsonReply(w, map[string]any{"ok": true, "draft": foodBlogView(*foodBlogDraft(&a.state, id)), "used": foodSettings(&a.state).Analyses})
		return true
	case "/nearby-food/blog/publish":
		draft := foodBlogDraft(&a.state, r.FormValue("draft"))
		if draft == nil {
			fail("블로그 초안을 선택해 주세요", 404)
			return true
		}
		if number(r.FormValue("draft_revision")) != draft.Revision {
			fail("다른 화면에서 초안이 바뀌었습니다", 409)
			return true
		}
		if r.FormValue("confirm") != "1" {
			fail("본문과 사진이 맞는지 확인한 뒤 등록해 주세요", 400)
			return true
		}
		if e := validateFoodBlog(draft.Content); e != nil {
			fail(e.Error(), 400)
			return true
		}
		now := time.Now()
		post := CommunityPost{ID: token(), Author: nativeAccountLabel(&a.state, session.AccountID), Category: "daily", Owner: communityIdentity(w, r, true), CreatedAt: now}
		var oldPhotos []Photo
		if draft.PostID != "" {
			old := findCommunity(&a.state, draft.PostID)
			if old == nil || !equal(draft.PostFingerprint, foodFingerprint(*old)) {
				fail("게시글이 다른 화면에서 수정됐습니다. 기존 글을 확인해 주세요", 409)
				return true
			}
			post = *old
			oldPhotos = post.Photos
		}
		content := draft.Content
		post.Title = content.Title
		post.Text = ""
		post.UpdatedAt = now
		post.Photos = foodBlogAllPhotos(content)
		post.Food = &FoodArticle{Blog: &content, BlogDraftID: draft.ID, CheckedAt: now, ResearchedAt: draft.CreatedAt}
		post.Revision++
		id := draft.ID
		if e := a.commitAnnouncement(func(s *State) error {
			d := foodBlogDraft(s, id)
			if d.PostID == "" {
				s.Community = append(s.Community, post)
			} else {
				*findCommunity(s, post.ID) = post
			}
			d.PostID = post.ID
			d.PostFingerprint = foodFingerprint(post)
			d.Revision++
			return nil
		}); e != nil {
			fail("게시글 저장에 실패했습니다. 기존 글을 유지합니다", 500)
			return true
		}
		a.pruneCommunityPhotos(oldPhotos)
		jsonReply(w, map[string]any{"ok": true, "draft": foodBlogView(*foodBlogDraft(&a.state, id)), "next": "/community-admin/" + post.ID})
		return true
	}
	http.NotFound(w, r)
	return true
}
