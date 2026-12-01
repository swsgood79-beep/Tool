package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

type FoodSettings struct {
	Address                  string
	RadiusKM                 float64
	Candidates, MonthlyLimit int
	KeyCipher                []byte `json:",omitempty"`
	PlaceKeyCipher           []byte `json:",omitempty"`
	Revision                 int64
	Month                    string
	Analyses                 int
}
type FoodSource struct {
	Title string `json:"title"`
	URL   string `json:"url"`
}
type FoodMenu struct {
	Name  string `json:"name"`
	Price string `json:"price"`
}
type FoodVenue struct {
	Place         *FoodPlace `json:"place,omitempty"`
	Name          string     `json:"name"`
	Address       string     `json:"address"`
	Summary       string     `json:"summary"`
	Hours         string     `json:"hours"`
	Distance      string     `json:"distance"`
	Menus         []FoodMenu `json:"menus"`
	PhotoURL      string     `json:"photo_url"`
	SourceIndices []int      `json:"source_indices"`
}
type FoodUsage struct{ Input, Output, Thoughts, SearchQueries int }
type FoodResearch struct {
	DataNote, Model string
	SearchEntry     string
	Venues          []FoodVenue
	Sources         []FoodSource
	Usage           FoodUsage
}
type FoodDraft struct {
	DataNote, Model         string
	Title, Intro            string
	Selected                int
	SearchEntry             string
	Address                 string
	RadiusKM                float64
	ID                      string
	Revision                int64
	CreatedAt               time.Time
	Venues                  []FoodVenue
	Sources                 []FoodSource
	Usage                   FoodUsage
	PostID, PostFingerprint string
}
type FoodArticle struct {
	PhotoSources []string
	SearchEntry  string
	DraftID      string
	ResearchedAt time.Time
	Venue        FoodVenue
	Sources      []FoodSource
	CheckedAt    time.Time
}
type FoodDraftView struct {
	DataNote, Model string
	Title, Intro    string
	Selected        int
	SearchEntry     string
	Address         string
	RadiusKM        float64
	ID              string
	Revision        int64
	Created         string
	Venues          []FoodVenue
	Sources         []FoodSource
	Usage           FoodUsage
	PostID          string
}

func foodSettings(s *State) FoodSettings {
	if s.Food != nil {
		return *s.Food
	}
	return FoodSettings{RadiusKM: 1, Candidates: 5, MonthlyLimit: 30}
}
func foodDraft(s *State, id string) *FoodDraft {
	for i := range s.FoodDrafts {
		if s.FoodDrafts[i].ID == id {
			return &s.FoodDrafts[i]
		}
	}
	return nil
}
func foodPlain(s string, max int) bool {
	return utf8.ValidString(s) && utf8.RuneCountInString(s) <= max && strings.IndexFunc(s, func(c rune) bool { return unicode.IsControl(c) && c != '\n' && c != '\t' }) < 0
}

// Source links are displayed, never fetched by the photo importer. Google may
// return long redirect URLs or an original public HTTP source.
func foodSourceURL(raw string) bool {
	if len(raw) > 16384 {
		return false
	}
	u, e := url.Parse(raw)
	if e != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return false
	}
	u.Scheme = "https"
	// Reuse host/credentials/port restrictions without the photo URL length cap.
	u.RawQuery = ""
	u.Fragment = ""
	u.Path = "/"
	u.RawPath = ""
	return foodPublicURL(u.String())
}
func foodPublicURL(raw string) bool {
	u, e := url.Parse(raw)
	if e != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.Port() != "" || len(raw) > 2048 {
		return false
	}
	host := strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
	if ip, err := netip.ParseAddr(host); err == nil && !foodPublicIP(ip) {
		return false
	}
	return !strings.ContainsAny(host, " :\\") && !strings.HasSuffix(host, ".local") && !strings.HasSuffix(host, ".localhost") && host != "localhost" && strings.Contains(host, ".")
}
func validateFoodVenue(v FoodVenue, sources int) error {
	if strings.TrimSpace(v.Name) == "" || !foodPlain(v.Name, 120) || !foodPlain(v.Address, 250) || !foodPlain(v.Summary, 1600) || !foodPlain(v.Hours, 300) || !foodPlain(v.Distance, 100) || len(v.Menus) > 20 {
		return errors.New("식당 이름·주소·소개·메뉴 길이를 확인해 주세요")
	}
	if len(v.SourceIndices) == 0 || len(v.SourceIndices) > 20 {
		return errors.New("식당별 참고 출처가 필요합니다")
	}
	for _, n := range v.SourceIndices {
		if n < 0 || n >= sources {
			return errors.New("식당 참고 출처를 확인해 주세요")
		}
	}
	for _, m := range v.Menus {
		if strings.TrimSpace(m.Name) == "" || !foodPlain(m.Name, 100) || !foodPlain(m.Price, 100) {
			return errors.New("메뉴·가격을 확인해 주세요")
		}
	}
	if v.Place != nil && !foodPlaceValid(v.Place) {
		return errors.New("장소 API의 좌표·식별자를 확인하지 못했습니다")
	}
	if v.PhotoURL != "" && !foodPublicURL(v.PhotoURL) {
		return errors.New("사진은 공개 HTTPS 주소를 사용해 주세요")
	}
	return nil
}
func foodFingerprint(p CommunityPost) string {
	return digest(jsonRaw([]any{p.Author, p.Title, p.Text, p.Food, p.Photos}))
}
func foodView(d FoodDraft) FoodDraftView {
	return FoodDraftView{DataNote: d.DataNote, Model: d.Model, Title: d.Title, Intro: d.Intro, Selected: d.Selected, SearchEntry: d.SearchEntry, Address: d.Address, RadiusKM: d.RadiusKM, ID: d.ID, Revision: d.Revision, Created: d.CreatedAt.In(kst).Format("2006.01.02 15:04"), Venues: d.Venues, Sources: d.Sources, Usage: d.Usage, PostID: d.PostID}
}

func foodSources(d FoodDraft, v FoodVenue) []FoodSource {
	out := []FoodSource{}
	for _, n := range v.SourceIndices {
		if n >= 0 && n < len(d.Sources) {
			out = append(out, d.Sources[n])
		}
	}
	return out
}
func foodMapURL(v FoodVenue) string {
	if foodPlaceValid(v.Place) {
		return "https://maps.google.com/maps?" + url.Values{"q": {fmt.Sprintf("%.7f,%.7f", v.Place.Lat, v.Place.Lng)}, "output": {"embed"}, "hl": {"ko"}, "z": {"16"}}.Encode()
	}
	return "https://maps.google.com/maps?" + url.Values{"q": {v.Name + " " + v.Address}, "output": {"embed"}, "hl": {"ko"}, "z": {"16"}}.Encode()
}
func foodMapLink(v FoodVenue) string {
	if foodPlaceValid(v.Place) {
		return v.Place.URL
	}
	return "https://www.google.com/maps/search/?" + url.Values{"api": {"1"}, "query": {v.Name + " " + v.Address}}.Encode()
}

// Caller holds a.mu. External lookups temporarily release it, then revalidate
// both the owner session and settings revision before saving any generated data.
func (a *App) foodHTTP(w http.ResponseWriter, r *http.Request) bool {
	if r.URL.Path != "/nearby-food" && !strings.HasPrefix(r.URL.Path, "/nearby-food/") {
		return false
	}
	session, ok := a.admin(w, r)
	if !ok {
		return true
	}
	if session.AccountID != "" {
		http.Error(w, "대표관리자만 이용할 수 있습니다", 403)
		return true
	}
	w.Header().Set("Cache-Control", "no-store")
	fail := func(msg string, status int) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(status)
		current := foodSettings(&a.state)
		used := current.Analyses
		if current.Month != time.Now().In(kst).Format("2006-01") {
			used = 0
		}
		jsonReply(w, map[string]any{"ok": false, "error": msg, "used": used})
	}
	cfg := foodSettings(&a.state)
	if r.URL.Path == "/nearby-food" && r.Method == "GET" {
		count := cfg.Analyses
		if cfg.Month != time.Now().In(kst).Format("2006-01") {
			count = 0
		}
		drafts := []FoodDraftView{}
		for i := len(a.state.FoodDrafts) - 1; i >= 0; i-- {
			drafts = append(drafts, foodView(a.state.FoodDrafts[i]))
		}
		w.Header().Set("Content-Security-Policy", strings.Replace(w.Header().Get("Content-Security-Policy"), "img-src 'self' data:", "img-src 'self' data: blob:", 1)+"; frame-src 'self' https://maps.google.com https://www.google.com")
		a.render(w, "nearby-food.html", map[string]any{"CSRF": session.CSRF, "WorkerURL": "/work/" + a.state.Board, "Settings": cfg, "HasKey": len(cfg.KeyCipher) > 0, "HasPlaceKey": len(cfg.PlaceKeyCipher) > 0, "Used": count, "DraftsJSON": string(jsonRaw(drafts))})
		return true
	}
	if r.Method != "POST" {
		http.Error(w, "POST 요청이 필요합니다", 405)
		return true
	}
	switch r.URL.Path {
	case "/nearby-food/settings":
		revision, e := strconv.ParseInt(r.FormValue("revision"), 10, 64)
		if e != nil || revision != cfg.Revision {
			fail("다른 화면에서 설정이 바뀌었습니다. 새로고침 후 확인해 주세요", 409)
			return true
		}
		radius, e := strconv.ParseFloat(r.FormValue("radius"), 64)
		limit := number(r.FormValue("monthly_limit"))
		count := number(r.FormValue("candidates"))
		address := strings.TrimSpace(r.FormValue("address"))
		if e != nil || radius < 0.5 || radius > 20 || radius*2 != float64(int(radius*2)) || limit < 1 || limit > 500 || count < 1 || count > 10 || address == "" || !foodPlain(address, 250) {
			fail("주소·반경(0.5~20km)·후보 수(1~10)·월 분석 한도(1~500)를 확인해 주세요", 400)
			return true
		}
		key := strings.TrimSpace(r.FormValue("api_key"))
		if key != "" {
			if len(key) < 16 || len(key) > 256 || strings.ContainsAny(key, "\r\n\t ") {
				fail("API 키 형식을 확인해 주세요", 400)
				return true
			}
			encrypted, err := protect([]byte(key))
			if err != nil {
				fail("API 키를 보호해 저장하지 못했습니다", 500)
				return true
			}
			cfg.KeyCipher = encrypted
		}
		if r.FormValue("remove_key") == "1" {
			cfg.KeyCipher = nil
		}
		placeKey := strings.TrimSpace(r.FormValue("place_api_key"))
		if placeKey != "" {
			if len(placeKey) < 16 || len(placeKey) > 256 || strings.ContainsAny(placeKey, "\r\n\t ") {
				fail("카카오 REST API 키 형식을 확인해 주세요", 400)
				return true
			}
			encrypted, e := protect([]byte(placeKey))
			if e != nil {
				fail("카카오 키를 보호해 저장하지 못했습니다", 500)
				return true
			}
			cfg.PlaceKeyCipher = encrypted
		}
		if r.FormValue("remove_place_key") == "1" {
			cfg.PlaceKeyCipher = nil
		}
		cfg.Address, cfg.RadiusKM, cfg.Candidates, cfg.MonthlyLimit = address, radius, int(count), int(limit)
		cfg.Revision++
		if err := a.commitAnnouncement(func(s *State) error { s.Food = &cfg; return nil }); err != nil {
			fail("설정을 저장하지 못했습니다. 기존 설정을 유지합니다", 500)
			return true
		}
		jsonReply(w, map[string]any{"ok": true, "revision": cfg.Revision, "has_key": len(cfg.KeyCipher) > 0, "has_place_key": len(cfg.PlaceKeyCipher) > 0})
		return true
	case "/nearby-food/analyse":
		if len(cfg.PlaceKeyCipher) == 0 && a.foodResearch == nil {
			fail("먼저 카카오 REST API 키를 설정에 저장해 주세요. 장소 데이터 없이 AI를 호출하지 않습니다", 400)
			return true
		}
		if a.foodBusy {
			fail("다른 조사가 진행 중입니다. 중복 실행하지 않았습니다", 409)
			return true
		}
		if cfg.Address == "" || len(cfg.KeyCipher) == 0 {
			fail("먼저 기준 주소와 Gemini API 키를 저장해 주세요", 400)
			return true
		}
		if number(r.FormValue("revision")) != cfg.Revision {
			fail("검색 설정이 바뀌었습니다. 저장한 설정을 다시 확인해 주세요", 409)
			return true
		}
		activeDrafts := 0
		for _, draft := range a.state.FoodDrafts {
			if draft.PostID == "" {
				activeDrafts++
			}
		}
		if activeDrafts >= 100 {
			fail("초안이 100개입니다. 기존 초안을 확인해 주세요", 409)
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
		key, err := unprotect(cfg.KeyCipher)
		if err != nil {
			fail("이 PC에서 API 키를 읽지 못했습니다. 키를 다시 저장해 주세요", 400)
			return true
		}
		cfg.Analyses++
		if err = a.commitAnnouncement(func(s *State) error { s.Food = &cfg; return nil }); err != nil {
			fail("분석 횟수를 저장하지 못해 외부 요청을 실행하지 않았습니다", 500)
			return true
		}
		probe := a.foodResearch
		if probe == nil {
			probe = foodPlacesResearch
		}
		a.foodBusy = true
		a.mu.Unlock()
		result, probeErr := probe(r.Context(), string(key), cfg)
		a.mu.Lock()
		a.foodBusy = false
		current, valid := a.session(r)
		if !valid || current.AccountID != "" || !equal(current.CSRF, session.CSRF) {
			fail("로그인 상태가 바뀌어 조사 결과를 저장하지 않았습니다", 403)
			return true
		}
		if foodSettings(&a.state).Revision != cfg.Revision {
			fail("조사 중 검색 설정이 바뀌었습니다. 이전 조건 결과는 저장하지 않았습니다", 409)
			return true
		}
		if probeErr != nil {
			fail(strings.ReplaceAll(probeErr.Error(), string(key), "[숨김]"), 502)
			return true
		}
		if len(result.Venues) < 1 || len(result.Venues) > cfg.Candidates || len(result.Sources) < 1 || len(result.Sources) > 40 {
			fail("조사 결과가 없거나 출처를 확인할 수 없습니다. 미확인 정보를 게시하지 않았습니다", 502)
			return true
		}
		for _, source := range result.Sources {
			if !foodSourceURL(source.URL) || !foodPlain(source.Title, 250) {
				fail("조사 출처를 확인하지 못했습니다", 502)
				return true
			}
		}
		for _, venue := range result.Venues {
			if err := validateFoodVenue(venue, len(result.Sources)); err != nil {
				fail("조사 결과의 메뉴·출처 형식이 올바르지 않습니다", 502)
				return true
			}
		}
		d := FoodDraft{DataNote: result.DataNote, Model: result.Model, SearchEntry: result.SearchEntry, Address: cfg.Address, RadiusKM: cfg.RadiusKM, ID: token(), Revision: 1, CreatedAt: time.Now(), Venues: result.Venues, Sources: result.Sources, Usage: result.Usage}
		if err := a.commitAnnouncement(func(s *State) error { s.FoodDrafts = append(s.FoodDrafts, d); return nil }); err != nil {
			fail("초안을 저장하지 못했습니다. 게시글은 등록하지 않았습니다", 500)
			return true
		}
		jsonReply(w, map[string]any{"ok": true, "draft": foodView(d), "used": cfg.Analyses})
		return true
	case "/nearby-food/duplicate":
		d := foodDraft(&a.state, r.FormValue("draft"))
		if d == nil {
			fail("복제할 초안을 확인해 주세요", 404)
			return true
		}
		if len(a.state.FoodDrafts) >= 1000 {
			fail("초안 저장 한도에 도달했습니다", 409)
			return true
		}
		copy := *d
		copy.ID = token()
		copy.Revision = 1
		copy.PostID = ""
		copy.PostFingerprint = ""
		copy.Title = ""
		copy.Intro = ""
		if err := a.commitAnnouncement(func(s *State) error { s.FoodDrafts = append(s.FoodDrafts, copy); return nil }); err != nil {
			fail("초안을 복제하지 못했습니다", 500)
			return true
		}
		jsonReply(w, map[string]any{"ok": true, "draft": foodView(copy)})
		return true
	case "/nearby-food/photo":
		if r.FormValue("confirm") != "1" {
			fail("사용 가능한 사진인지 확인해 주세요", 400)
			return true
		}
		imageFetch := a.foodImageFetch
		if imageFetch == nil {
			imageFetch = fetchFoodImage
		}
		a.mu.Unlock()
		data, mime, err := imageFetch(r.Context(), r.FormValue("url"))
		a.mu.Lock()
		current, valid := a.session(r)
		if !valid || current.AccountID != "" || !equal(current.CSRF, session.CSRF) {
			fail("로그인 상태를 다시 확인해 주세요", 403)
			return true
		}
		if err != nil {
			fail("사진을 가져오지 못했습니다. 원문을 확인하거나 직접 업로드해 주세요", 400)
			return true
		}
		jsonReply(w, map[string]any{"ok": true, "data": data, "mime": mime})
		return true
	case "/nearby-food/publish":
		d := foodDraft(&a.state, r.FormValue("draft"))
		if d == nil {
			fail("저장된 초안을 선택해 주세요", 404)
			return true
		}
		if number(r.FormValue("revision")) != d.Revision {
			fail("다른 화면에서 초안이 변경되었습니다", 409)
			return true
		}
		if r.FormValue("confirm") != "1" {
			fail("메뉴·가격·사진·위치·출처를 확인한 뒤 게시해 주세요", 400)
			return true
		}
		raw := r.FormValue("venue")
		if len(raw) > 20000 {
			fail("식당 내용이 너무 깁니다", 400)
			return true
		}
		var venue FoodVenue
		if json.Unmarshal([]byte(raw), &venue) != nil || validateFoodVenue(venue, len(d.Sources)) != nil {
			fail("식당 이름·메뉴·출처를 확인해 주세요", 400)
			return true
		}
		index := int(number(r.FormValue("selected")))
		if index < 0 || index >= len(d.Venues) {
			fail("선택한 식당을 확인해 주세요", 400)
			return true
		}
		original := d.Venues[index]
		if original.Place != nil {
			if venue.Name != original.Name || venue.Address != original.Address || string(jsonRaw(venue.Place)) != string(jsonRaw(original.Place)) {
				fail("장소 API의 식당 이름·주소·좌표는 바꿀 수 없습니다. 원본 후보를 다시 선택해 주세요", 409)
				return true
			}
			venue.Distance = original.Distance
			venue.SourceIndices = append([]int(nil), original.SourceIndices...)
		} else {
			venue.Place = nil
		}
		title, intro := strings.TrimSpace(r.FormValue("title")), strings.TrimSpace(r.FormValue("intro"))
		if title == "" || !foodPlain(title, 120) || !foodPlain(intro, 5000) {
			fail("제목·소개 글 길이를 확인해 주세요", 400)
			return true
		}
		if intro == "" {
			intro = "주변 식당 정보를 공유합니다. 방문 전 메뉴·가격·영업 여부를 확인해 주세요."
		}
		var old *CommunityPost
		if d.PostID != "" {
			old = findCommunity(&a.state, d.PostID)
			if old == nil || !equal(d.PostFingerprint, foodFingerprint(*old)) {
				fail("게시글이 다른 화면에서 수정되거나 삭제됐습니다. 기존 글을 확인해 주세요", 409)
				return true
			}
		}
		files := 0
		if r.MultipartForm != nil {
			files = len(r.MultipartForm.File["photos"])
		}
		if files > 5 {
			fail("사진은 최대 5장입니다", 400)
			return true
		}
		photos, err := a.uploadCommunityPhotos(r)
		if err != nil {
			fail("사진을 확인해 주세요. JPG·PNG 등 이미지 5장까지 지원합니다", 400)
			return true
		}
		now := time.Now()
		post := CommunityPost{ID: token(), Author: nativeAccountLabel(&a.state, session.AccountID), Category: "daily", Owner: communityIdentity(w, r, true), CreatedAt: now}
		if old != nil {
			post = *old
		}
		removed := []Photo{}
		if r.FormValue("replace_photos") == "1" {
			removed = post.Photos
			post.Photos = nil
		}
		if len(post.Photos)+len(photos) > 5 {
			a.pruneCommunityPhotos(photos)
			fail("기존 사진과 새 사진을 합쳐 최대5장입니다", 400)
			return true
		}
		post.Title, post.Text, post.UpdatedAt = title, intro, now
		post.Photos = append(post.Photos, photos...)
		credits := []string{}
		for _, source := range r.Form["photo_source"] {
			if !foodPublicURL(source) || len(credits) >= 5 {
				a.pruneCommunityPhotos(photos)
				fail("사진 출처를 확인해 주세요", 400)
				return true
			}
			credits = append(credits, source)
		}
		if old != nil && old.Food != nil && r.FormValue("replace_photos") != "1" {
			credits = append(old.Food.PhotoSources, credits...)
		}
		venue.PhotoURL = ""
		post.Food = &FoodArticle{PhotoSources: credits, SearchEntry: d.SearchEntry, DraftID: d.ID, ResearchedAt: d.CreatedAt, Venue: venue, Sources: foodSources(*d, venue), CheckedAt: now}
		post.Revision++
		draftID := d.ID
		if err = a.commitAnnouncement(func(s *State) error {
			if old == nil {
				s.Community = append(s.Community, post)
			} else {
				*findCommunity(s, post.ID) = post
			}
			draft := foodDraft(s, draftID)
			draft.Venues[index] = venue
			draft.Selected = index
			draft.Title = title
			draft.Intro = intro
			draft.PostID, draft.PostFingerprint = post.ID, foodFingerprint(post)
			draft.Revision++
			return nil
		}); err != nil {
			a.pruneCommunityPhotos(photos)
			fail("게시글을 저장하지 못했습니다. 기존 글은 유지됩니다", 500)
			return true
		}
		a.pruneCommunityPhotos(removed)
		jsonReply(w, map[string]any{"ok": true, "post": post.ID, "next": "/community-admin/" + post.ID, "revision": foodDraft(&a.state, draftID).Revision})
		return true
	}
	http.NotFound(w, r)
	return true
}
