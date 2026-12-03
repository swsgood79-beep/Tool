package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"image"
	"io"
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
	NaverClientIDCipher      []byte `json:",omitempty"`
	NaverClientSecretCipher  []byte `json:",omitempty"`
	Keywords                 string
	Criteria                 string `json:"-"`
	TargetNames              string `json:"-"`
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
	PlaceText       string      `json:"place_text,omitempty"`
	PlaceURL        string      `json:"place_url,omitempty"`
	PlacePhotos     []string    `json:"place_photos,omitempty"`
	NaverLink       string      `json:"naver_link,omitempty"`
	Category        string      `json:"category,omitempty"`
	Blogs           []FoodBlog  `json:"blogs,omitempty"`
	PhotoCandidates []FoodImage `json:"photo_candidates,omitempty"`
	PhotoThumbnail  string      `json:"photo_thumbnail,omitempty"`
	Name            string      `json:"name"`
	Address         string      `json:"address"`
	Summary         string      `json:"summary"`
	Hours           string      `json:"hours"`
	Distance        string      `json:"distance"`
	Menus           []FoodMenu  `json:"menus"`
	PhotoURL        string      `json:"photo_url"`
	SourceIndices   []int       `json:"source_indices"`
}
type FoodUsage struct{ Input, Output, Thoughts int }
type FoodResearch struct {
	DataNote, Model string

	Venues  []FoodVenue
	Sources []FoodSource
	Usage   FoodUsage
}
type FoodDraft struct {
	DataNote, Model string
	Title, Intro    string
	Selected        int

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
	Blog         *FoodBlogContent `json:",omitempty"`
	BlogDraftID  string           `json:",omitempty"`
	PhotoSources []string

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

	Address  string
	RadiusKM float64
	ID       string
	Revision int64
	Created  string
	Venues   []FoodVenue
	Sources  []FoodSource
	Usage    FoodUsage
	PostID   string
}

func foodSettings(s *State) FoodSettings {
	if s.Food != nil {
		c := *s.Food
		if !(c.RadiusKM >= 0.5 && c.RadiusKM <= 20) {
			c.RadiusKM = 1
		}
		if c.Keywords == "" {
			c.Keywords = "점심 맛집"
		}
		if c.Candidates < 1 || c.Candidates > 5 {
			c.Candidates = 5
		}
		return c
	}
	return FoodSettings{RadiusKM: 1, Keywords: "점심 맛집", Candidates: 5, MonthlyLimit: 30}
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

// Source links are displayed; image fetching uses stricter HTTPS validation.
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
	if len(v.SourceIndices) == 0 || len(v.SourceIndices) > 40 {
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
	if v.PhotoURL != "" && !foodPublicURL(v.PhotoURL) {
		return errors.New("사진은 공개 HTTPS 주소를 사용해 주세요")
	}
	return nil
}
func foodFingerprint(p CommunityPost) string {
	return digest(jsonRaw([]any{p.Author, p.Title, p.Text, p.Food, p.Photos}))
}
func foodView(d FoodDraft) FoodDraftView {
	return FoodDraftView{DataNote: d.DataNote, Model: d.Model, Title: d.Title, Intro: d.Intro, Selected: d.Selected, Address: d.Address, RadiusKM: d.RadiusKM, ID: d.ID, Revision: d.Revision, Created: d.CreatedAt.In(kst).Format("2006.01.02 15:04"), Venues: d.Venues, Sources: d.Sources, Usage: d.Usage, PostID: d.PostID}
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
	return "https://maps.google.com/maps?" + url.Values{"q": {v.Name + " " + v.Address}, "output": {"embed"}, "hl": {"ko"}, "z": {"16"}}.Encode()
}
func foodMapLink(v FoodVenue) string {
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
		blogs := []map[string]any{}
		for i := len(a.state.FoodBlogDrafts) - 1; i >= 0; i-- {
			blogs = append(blogs, foodBlogView(a.state.FoodBlogDrafts[i]))
		}
		_, blogKeyErr := foodBlogKey(cfg)
		a.render(w, "nearby-food.html", map[string]any{"CSRF": session.CSRF, "WorkerURL": "/work/" + a.state.Board, "Settings": cfg, "HasKey": len(cfg.KeyCipher) > 0, "HasNaverKeys": len(cfg.NaverClientIDCipher) > 0 && len(cfg.NaverClientSecretCipher) > 0, "Used": count, "DraftsJSON": string(jsonRaw(drafts)), "BlogDraftsJSON": string(jsonRaw(blogs)), "BlogHasKey": blogKeyErr == nil})
		return true
	}
	if strings.HasPrefix(r.URL.Path, "/nearby-food/blog/") {
		return a.foodBlogHTTP(w, r, session, cfg)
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
		keywords := strings.TrimSpace(r.FormValue("keywords"))
		if keywords == "" {
			keywords = "점심 맛집"
		}
		limit := number(r.FormValue("monthly_limit"))
		count := number(r.FormValue("candidates"))
		address := strings.TrimSpace(r.FormValue("address"))
		if limit < 1 || limit > 500 || count < 1 || count > 5 || address == "" || !foodPlain(address, 250) || !foodPlain(keywords, 200) {
			fail("주소·기본 키워드·후보 수(1~5)·월 분석 한도(1~500)를 확인해 주세요", 400)
			return true
		}
		if raw := strings.TrimSpace(r.FormValue("radius")); raw != "" {
			radius, err := strconv.ParseFloat(raw, 64)
			if err != nil || !(radius >= 0.5 && radius <= 20) {
				fail("검색 범위는0.5~20km로 입력해 주세요", 400)
				return true
			}
			cfg.RadiusKM = radius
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
		for _, credential := range []struct {
			name string
			dest *[]byte
		}{{"naver_client_id", &cfg.NaverClientIDCipher}, {"naver_client_secret", &cfg.NaverClientSecretCipher}} {
			value := strings.TrimSpace(r.FormValue(credential.name))
			if value == "" {
				continue
			}
			if len(value) > 256 || strings.ContainsAny(value, "\r\n\t ") {
				fail("네이버 키 형식을 확인해 주세요", 400)
				return true
			}
			encrypted, e := protect([]byte(value))
			if e != nil {
				fail("네이버 키를 보호해 저장하지 못했습니다", 500)
				return true
			}
			*credential.dest = encrypted
		}
		if r.FormValue("remove_naver_keys") == "1" {
			cfg.NaverClientIDCipher = nil
			cfg.NaverClientSecretCipher = nil
		}
		cfg.Address, cfg.Keywords, cfg.Candidates, cfg.MonthlyLimit = address, keywords, int(count), int(limit)

		cfg.Revision++
		if err := a.commitAnnouncement(func(s *State) error { s.Food = &cfg; return nil }); err != nil {
			fail("설정을 저장하지 못했습니다. 기존 설정을 유지합니다", 500)
			return true
		}
		jsonReply(w, map[string]any{"ok": true, "revision": cfg.Revision, "has_key": len(cfg.KeyCipher) > 0, "has_naver_keys": len(cfg.NaverClientIDCipher) > 0 && len(cfg.NaverClientSecretCipher) > 0, "blog_has_key": foodBlogHasKey(cfg)})
		return true
	case "/nearby-food/analyse":
		if a.foodBusy {
			fail("다른 조사가 진행 중입니다. 중복 실행하지 않았습니다", 409)
			return true
		}
		if cfg.Address == "" || len(cfg.KeyCipher) == 0 || len(cfg.NaverClientIDCipher) == 0 || len(cfg.NaverClientSecretCipher) == 0 {
			fail("먼저 기준 주소·네이버 Client ID/Secret·Gemini API 키를 저장해 주세요", 400)
			return true
		}
		if number(r.FormValue("revision")) != cfg.Revision {
			fail("검색 설정이 바뀌었습니다. 저장한 설정을 다시 확인해 주세요", 409)
			return true
		}
		criteria, targets := strings.TrimSpace(r.FormValue("criteria")), strings.TrimSpace(r.FormValue("target_names"))
		if !foodPlain(criteria, 300) || !foodPlain(targets, 600) {
			fail("이번 조사 조건·식당명 길이를 확인해 주세요", 400)
			return true
		}
		if _, e := foodTargetNames(targets); e != nil {
			fail(e.Error(), 400)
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
			probe = researchNearbyFood
		}
		a.foodBusy = true
		a.mu.Unlock()
		callCfg := cfg
		callCfg.Criteria, callCfg.TargetNames = criteria, targets
		result, probeErr := probe(r.Context(), string(key), callCfg)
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
		if len(result.Venues) < 1 || len(result.Venues) > cfg.Candidates || len(result.Sources) < 1 || len(result.Sources) > 160 {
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
		d := FoodDraft{DataNote: result.DataNote, Model: result.Model, Address: cfg.Address, RadiusKM: cfg.RadiusKM, ID: token(), Revision: 1, CreatedAt: time.Now(), Venues: result.Venues, Sources: result.Sources, Usage: result.Usage}
		if err := a.commitAnnouncement(func(s *State) error { s.FoodDrafts = append(s.FoodDrafts, d); return nil }); err != nil {
			fail("초안을 저장하지 못했습니다. 게시글은 등록하지 않았습니다", 500)
			return true
		}
		jsonReply(w, map[string]any{"ok": true, "draft": foodView(d), "used": cfg.Analyses})
		return true
	case "/nearby-food/parse-paste":
		if a.foodBusy {
			fail("다른 분석이 진행 중입니다. 중복 호출하지 않았습니다", 409)
			return true
		}
		if len(cfg.KeyCipher) == 0 {
			fail("Gemini API 키를 설정에 저장해 주세요", 400)
			return true
		}
		if number(r.FormValue("revision")) != cfg.Revision {
			fail("설정이 바뀌었습니다. 새로고침 후 확인해 주세요", 409)
			return true
		}
		draft := foodDraft(&a.state, r.FormValue("draft"))
		index, idxErr := strconv.Atoi(r.FormValue("selected"))
		if draft == nil || idxErr != nil || index < 0 || index >= len(draft.Venues) {
			fail("현재 편집할 초안·식당을 선택해 주세요", 400)
			return true
		}
		if number(r.FormValue("draft_revision")) != draft.Revision {
			fail("다른 화면에서 초안이 바뀌었습니다", 409)
			return true
		}
		draftID, draftRevision := draft.ID, draft.Revision
		text := strings.TrimSpace(r.FormValue("text"))
		if !foodPlain(text, 20000) {
			fail("붙여넣은 텍스트는2만자 이내로 입력해 주세요", 400)
			return true
		}
		var picture []byte
		mime := ""
		if r.MultipartForm != nil {
			files := r.MultipartForm.File["image"]
			if len(files) > 1 {
				fail("캡처 이미지는 한 번에1장입니다", 400)
				return true
			}
			if len(files) == 1 {
				if files[0].Size > 8<<20 {
					fail("캡처 이미지는8MB 이내로 넣어 주세요", 400)
					return true
				}
				file, e := files[0].Open()
				if e != nil {
					fail("캡처 파일을 읽지 못했습니다", 400)
					return true
				}
				picture, e = io.ReadAll(io.LimitReader(file, (8<<20)+1))
				file.Close()
				if e != nil || len(picture) > 8<<20 {
					fail("캡처 이미지를 읽지 못했거나8MB를 초과했습니다", 400)
					return true
				}
				config, format, e := image.DecodeConfig(bytes.NewReader(picture))
				if e != nil || config.Width < 1 || config.Height < 1 || int64(config.Width)*int64(config.Height) > 32000000 {
					fail("유효한 캡처 이미지(최대3200만 화소)를 넣어 주세요", 400)
					return true
				}
				switch format {
				case "png":
					mime = "image/png"
				case "jpeg":
					mime = "image/jpeg"
				case "webp":
					mime = "image/webp"
				default:
					fail("PNG·JPG·WebP 캡처를 넣어 주세요", 400)
					return true
				}
				if _, _, e = image.Decode(bytes.NewReader(picture)); e != nil {
					fail("손상된 캡처 이미지는 분석하지 않습니다", 400)
					return true
				}
			}
		}
		if text == "" && len(picture) == 0 {
			fail("텍스트나 메뉴판 캡처를 먼저 붙여넣어 주세요", 400)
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
		key, e := unprotect(cfg.KeyCipher)
		if e != nil || len(key) == 0 {
			fail("이 PC에서 Gemini 키를 읽지 못했습니다", 400)
			return true
		}
		cfg.Analyses++
		if e = a.commitAnnouncement(func(s *State) error { s.Food = &cfg; return nil }); e != nil {
			fail("분석 횟수를 저장하지 못해 외부 호출하지 않았습니다", 500)
			return true
		}
		parse := a.foodPaste
		if parse == nil {
			parse = parseFoodPaste
		}
		a.foodBusy = true
		a.mu.Unlock()
		result, parseErr := parse(r.Context(), string(key), text, picture, mime)
		a.mu.Lock()
		a.foodBusy = false
		current, valid := a.session(r)
		if !valid || current.AccountID != "" || !equal(current.CSRF, session.CSRF) {
			fail("로그인 상태가 바뀌어 결과를 반영하지 않았습니다", 403)
			return true
		}
		latest := foodDraft(&a.state, draftID)
		if foodSettings(&a.state).Revision != cfg.Revision || latest == nil || latest.Revision != draftRevision {
			fail("설정이나 초안이 바뀌어 결과를 반영하지 않았습니다", 409)
			return true
		}
		if parseErr != nil {
			fail(strings.ReplaceAll(parseErr.Error(), string(key), "[숨김]"), 502)
			return true
		}
		jsonReply(w, map[string]any{"ok": true, "hours": result.Hours, "summary": result.Summary, "menus": result.Menus, "used": foodSettings(&a.state).Analyses, "usage": result.Usage})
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
		if r.FormValue("confirm") != "1" && r.FormValue("auto") != "1" {
			fail("사용 가능한 사진인지 확인해 주세요", 400)
			return true
		}
		imageFetch := a.foodImageFetch
		if imageFetch == nil {
			imageFetch = fetchFoodImage
		}
		photoURL, fallback := r.FormValue("url"), ""
		if d := foodDraft(&a.state, r.FormValue("draft")); d != nil {
			index := int(number(r.FormValue("selected")))
			if index >= 0 && index < len(d.Venues) {
				v := d.Venues[index]
				if photoURL == v.PhotoURL {
					fallback = v.PhotoThumbnail
				}
			}
		}
		if r.FormValue("auto") == "1" {
			d := foodDraft(&a.state, r.FormValue("draft"))
			index := int(number(r.FormValue("selected")))
			if d == nil || index < 0 || index >= len(d.Venues) || photoURL == "" || photoURL != d.Venues[index].PhotoURL {
				fail("자동 사진의 초안·후보를 확인해 주세요", 400)
				return true
			}
		}
		a.mu.Unlock()
		data, mime, usedURL, err := fetchFoodImageWithFallback(r.Context(), photoURL, fallback, imageFetch)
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
		jsonReply(w, map[string]any{"ok": true, "data": data, "mime": mime, "source_url": usedURL})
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
		if original.NaverLink != "" {
			if venue.Name != original.Name || venue.Address != original.Address || venue.NaverLink != original.NaverLink {
				fail("네이버 원본의 상호·주소·링크는 바꿀 수 없습니다", 409)
				return true
			}
			venue.SourceIndices = append([]int(nil), original.SourceIndices...)
			venue.Category = original.Category
			venue.Blogs = original.Blogs
			venue.PhotoCandidates = original.PhotoCandidates
			venue.PhotoThumbnail = original.PhotoThumbnail
			venue.PlaceText, venue.PlaceURL, venue.PlacePhotos = original.PlaceText, original.PlaceURL, original.PlacePhotos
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
		post.Food = &FoodArticle{PhotoSources: credits, DraftID: d.ID, ResearchedAt: d.CreatedAt, Venue: venue, Sources: foodSources(*d, venue), CheckedAt: now}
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
