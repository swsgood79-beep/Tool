package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

const syntheticFoodKey = "synthetic-food-key-for-tests-only"

func foodTestResearch() FoodResearch {
	return FoodResearch{Venues: []FoodVenue{{Name: "가상 국수집", Address: "가상시 식당로100", Summary: "공개 자료로 정리한 가상 추천입니다", Hours: "영업시간 확인 필요", Distance: "범위 확인 필요", Menus: []FoodMenu{{Name: "가상 국수", Price: "8,000원"}, {Name: "추가 메뉴", Price: "가격 확인 필요"}}, SourceIndices: []int{0}}}, Sources: []FoodSource{{Title: "가상 식당 안내", URL: "https://example.com/food"}}, Usage: FoodUsage{Input: 1000, Output: 500, SearchQueries: 3}}
}
func foodTestSettings(a *App, revision string) url.Values {
	return url.Values{"csrf": {"admin-csrf"}, "revision": {revision}, "address": {"가상시 테스트산단로100"}, "radius": {"1.5"}, "candidates": {"5"}, "monthly_limit": {"3"}, "api_key": {syntheticFoodKey}}
}
func TestFoodSettingsPermissionsSecretPersistenceAndNoCalls(t *testing.T) {
	a := fixture(t)
	owner := adminCookie(a)
	member := talkMember139(a)
	var calls atomic.Int32
	a.foodResearch = func(context.Context, string, FoodSettings) (FoodResearch, error) {
		calls.Add(1)
		return foodTestResearch(), nil
	}
	beforeP, beforeA, beforeE := string(jsonRaw(a.state.Projects)), string(jsonRaw(a.state.AdminAccounts)), string(jsonRaw(a.state.Events))
	if w := call(a, "GET", "/nearby-food", nil); w.Code != 303 {
		t.Fatal("anonymous", w.Code)
	}
	if w := call(a, "GET", "/nearby-food", nil, member); w.Code != 403 {
		t.Fatal("ordinary admin", w.Code)
	}
	values := foodTestSettings(a, "0")
	values.Set("csrf", "wrong")
	if w := call(a, "POST", "/nearby-food/settings", values, owner); w.Code != 403 {
		t.Fatal("csrf", w.Code)
	}
	values.Set("csrf", "admin-csrf")
	if w := call(a, "POST", "/nearby-food/settings", values, owner); w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := call(a, "GET", "/nearby-food", nil, owner); w.Code != 200 || strings.Contains(w.Body.String(), syntheticFoodKey) || !strings.Contains(w.Body.String(), "가상시 테스트산단로100") {
		t.Fatal("settings page/key leak", w.Code)
	}
	if calls.Load() != 0 {
		t.Fatal("saving/viewing settings called paid API")
	}
	fresh, e := newApp(a.dir)
	if e != nil {
		t.Fatal(e)
	}
	key, e := unprotect(fresh.state.Food.KeyCipher)
	if e != nil || string(key) != syntheticFoodKey || fresh.state.Food.RadiusKM != 1.5 {
		t.Fatal("settings lost on restart", e)
	}
	values.Set("revision", "1")
	values.Set("api_key", "")
	values.Set("radius", "3")
	if w := call(a, "POST", "/nearby-food/settings", values, owner); w.Code != 200 {
		t.Fatal(w.Body.String())
	}
	if string(a.state.Food.KeyCipher) == "" {
		t.Fatal("blank field erased key")
	}
	if w := call(a, "POST", "/nearby-food/settings", values, owner); w.Code != 409 {
		t.Fatal("stale settings", w.Code)
	}
	values.Set("revision", "2")
	values.Set("remove_key", "1")
	if w := call(a, "POST", "/nearby-food/settings", values, owner); w.Code != 200 || len(a.state.Food.KeyCipher) != 0 {
		t.Fatal("key removal", w.Code)
	}
	if beforeP != string(jsonRaw(a.state.Projects)) || beforeA != string(jsonRaw(a.state.AdminAccounts)) || beforeE != string(jsonRaw(a.state.Events)) {
		t.Fatal("food settings changed operating data/accounts")
	}
}
func TestFoodResearchReviewPublishCloneAndPreserveLikes(t *testing.T) {
	a := fixture(t)
	owner := adminCookie(a)
	if w := call(a, "POST", "/nearby-food/settings", foodTestSettings(a, "0"), owner); w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var calls int
	a.foodResearch = func(_ context.Context, key string, c FoodSettings) (FoodResearch, error) {
		calls++
		if key != syntheticFoodKey || c.RadiusKM != 1.5 {
			t.Fatal("wrong saved config")
		}
		return foodTestResearch(), nil
	}
	form := url.Values{"csrf": {"admin-csrf"}, "revision": {"1"}}
	if w := call(a, "POST", "/nearby-food/analyse", form, owner); w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	if calls != 1 || len(a.state.Community) != 0 || a.state.Food.Analyses != 1 {
		t.Fatal("analysis auto-published or count wrong")
	}
	d := a.state.FoodDrafts[0]
	p := url.Values{"csrf": {"admin-csrf"}, "draft": {d.ID}, "revision": {"1"}, "selected": {"0"}, "title": {"가상 회사 주변 맛집"}, "intro": {"가상 소개"}, "venue": {string(jsonRaw(d.Venues[0]))}}
	if w := call(a, "POST", "/nearby-food/publish", p, owner); w.Code != 400 {
		t.Fatal("unreviewed post", w.Code)
	}
	p.Set("confirm", "1")
	if w := call(a, "POST", "/nearby-food/publish", p, owner); w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	if len(a.state.Community) != 1 {
		t.Fatal("missing post")
	}
	post := &a.state.Community[0]
	if post.Category != "daily" || post.Food == nil || post.Food.Venue.Name != "가상 국수집" || post.Text != "가상 소개" {
		t.Fatal("wrong article")
	}
	created, author, identity := post.CreatedAt, post.Author, post.Owner
	post.Likes = []string{"synthetic-like"}
	post.Comments = []CommunityComment{{ID: token(), Author: "가상 동료", Text: "가상 댓글"}}
	post.Revision++
	if w := call(a, "POST", "/nearby-food/publish", p, owner); w.Code != 409 {
		t.Fatal("duplicate publish", w.Code)
	}
	p.Set("revision", "2")
	p.Set("title", "수정한 가상 제목")
	if w := call(a, "POST", "/nearby-food/publish", p, owner); w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	post = &a.state.Community[0]
	if !post.CreatedAt.Equal(created) || post.Author != author || post.Owner != identity || len(post.Likes) != 1 || len(post.Comments) != 1 {
		t.Fatal("edit destroyed other data")
	}
	worker := call(a, "GET", "/community/"+a.state.Board+"/"+post.ID, nil)
	if worker.Code != 200 || !strings.Contains(worker.Body.String(), "가상 국수집") || !strings.Contains(worker.Body.String(), "8,000원") || !strings.Contains(worker.Body.String(), "data-food-map-toggle") || strings.Contains(worker.Body.String(), "맛집 정보 수정") {
		t.Fatal("worker card/map leak", worker.Code)
	}
	if !strings.Contains(worker.Header().Get("Content-Security-Policy"), "frame-src 'self' https://maps.google.com") {
		t.Fatal("map CSP missing")
	}
	if w := call(a, "POST", "/nearby-food/duplicate", url.Values{"csrf": {"admin-csrf"}, "draft": {d.ID}}, owner); w.Code != 200 {
		t.Fatal(w.Code)
	}
	if calls != 1 || a.state.Food.Analyses != 1 || a.state.FoodDrafts[1].PostID != "" {
		t.Fatal("copy charged/reused published post")
	}
	a.state.Community[0].Title = "다른 화면에서 수정"
	p.Set("revision", "3")
	if w := call(a, "POST", "/nearby-food/publish", p, owner); w.Code != 409 {
		t.Fatal("overwrote concurrent content edit", w.Code)
	}
}
func TestFoodResearchQuotaConcurrentAndDiscardChangedSettings(t *testing.T) {
	a := fixture(t)
	owner := adminCookie(a)
	call(a, "POST", "/nearby-food/settings", foodTestSettings(a, "0"), owner)
	started, release := make(chan struct{}), make(chan struct{})
	a.foodResearch = func(context.Context, string, FoodSettings) (FoodResearch, error) {
		close(started)
		<-release
		return foodTestResearch(), nil
	}
	done := make(chan int, 1)
	go func() {
		done <- call(a, "POST", "/nearby-food/analyse", url.Values{"csrf": {"admin-csrf"}, "revision": {"1"}}, owner).Code
	}()
	<-started
	if w := call(a, "POST", "/nearby-food/analyse", url.Values{"csrf": {"admin-csrf"}, "revision": {"1"}}, owner); w.Code != 409 {
		t.Fatal("duplicate concurrent API call", w.Code)
	}
	settings := foodTestSettings(a, "1")
	settings.Set("radius", "4")
	if w := call(a, "POST", "/nearby-food/settings", settings, owner); w.Code != 200 {
		t.Fatal(w.Code)
	}
	close(release)
	if code := <-done; code != 409 || len(a.state.FoodDrafts) != 0 {
		t.Fatal("stale search saved", code)
	}
	a.foodResearch = func(context.Context, string, FoodSettings) (FoodResearch, error) {
		return FoodResearch{}, errors.New("provider failed " + syntheticFoodKey)
	}
	for i := 0; i < 2; i++ {
		w := call(a, "POST", "/nearby-food/analyse", url.Values{"csrf": {"admin-csrf"}, "revision": {"2"}}, owner)
		if w.Code != 502 || strings.Contains(w.Body.String(), syntheticFoodKey) {
			t.Fatal("failure/key leak", w.Code)
		}
	}
	if w := call(a, "POST", "/nearby-food/analyse", url.Values{"csrf": {"admin-csrf"}, "revision": {"2"}}, owner); w.Code != 429 {
		t.Fatal("quota bypass", w.Code)
	}
	a.mu.Lock()
	a.state.Food.Month = time.Now().AddDate(0, -1, 0).In(kst).Format("2006-01")
	a.mu.Unlock()
	a.foodResearch = func(context.Context, string, FoodSettings) (FoodResearch, error) { return foodTestResearch(), nil }
	if w := call(a, "POST", "/nearby-food/analyse", url.Values{"csrf": {"admin-csrf"}, "revision": {"2"}}, owner); w.Code != 200 || a.state.Food.Analyses != 1 {
		t.Fatal("monthly reset", w.Code)
	}
}

type foodRoundTrip func(*http.Request) (*http.Response, error)

func (f foodRoundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestFoodGeminiTwoPhaseGroundingAndBoundedErrors(t *testing.T) {
	var calls int
	key := syntheticFoodKey
	client := &http.Client{Transport: foodRoundTrip(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.URL.String() != foodGeminiEndpoint || r.Header.Get("x-goog-api-key") != key || strings.Contains(r.URL.RawQuery, key) {
			t.Fatal("key not header-only")
		}
		var body map[string]any
		json.NewDecoder(r.Body).Decode(&body)
		var content string
		extra := ""
		if calls == 1 {
			if body["tools"] == nil {
				t.Fatal("search missing")
			}
			content = "가상 식당 조사 자료"
			extra = `,"groundingMetadata":{"groundingChunks":[{"web":{"uri":"https://example.com/food","title":"가상 원문"}}],"webSearchQueries":["가상 검색"]}`
		} else {
			if body["tools"] != nil {
				t.Fatal("second step unexpectedly searches")
			}
			config := body["generationConfig"].(map[string]any)
			if config["responseMimeType"] != "application/json" {
				t.Fatal("structured extraction missing")
			}
			content = string(jsonRaw(map[string]any{"venues": foodTestResearch().Venues}))
		}
		raw := `{"candidates":[{"finishReason":"STOP","content":{"parts":[{"text":` + string(jsonRaw(content)) + `}]}` + extra + `}],"usageMetadata":{"promptTokenCount":100,"candidatesTokenCount":50,"thoughtsTokenCount":20}}`
		return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(raw)), Request: r}, nil
	})}
	result, e := researchFoodWithClient(context.Background(), key, FoodSettings{Address: "가상 기준 주소", RadiusKM: 2, Candidates: 5}, client)
	if e != nil || calls != 2 || len(result.Venues) != 1 || result.Usage.Input != 200 || result.Usage.Thoughts != 40 {
		t.Fatal(result, e, calls)
	}
	bad := &http.Client{Transport: foodRoundTrip(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 403, Body: io.NopCloser(strings.NewReader(key)), Request: r}, nil
	})}
	_, e = foodGeminiCall(context.Background(), key, map[string]string{}, bad)
	if e == nil || strings.Contains(e.Error(), key) {
		t.Fatal("raw provider error/key leaked")
	}
	truncated := &http.Client{Transport: foodRoundTrip(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"candidates":[{"finishReason":"MAX_TOKENS"}]}`)), Request: r}, nil
	})}
	if _, e = foodGeminiCall(context.Background(), key, nil, truncated); e == nil {
		t.Fatal("truncated response accepted")
	}
}
func TestFoodURLAndPhotoNetworkBoundaries(t *testing.T) {
	for _, ip := range []string{"127.0.0.1", "10.0.0.1", "192.168.1.1", "169.254.169.254", "100.100.100.200", "::1", "::ffff:127.0.0.1", "fe80::1", "fc00::1", "2001:db8::1", "2002:7f00:1::1"} {
		if foodPublicIP(netip.MustParseAddr(ip)) {
			t.Fatal("private/special network accepted", ip)
		}
	}
	for _, raw := range []string{"http://example.com/photo", "https://localhost/", "https://localhost./", "https://127.0.0.1/a", "https://user:password@example.com/a", "file:///etc/passwd", "https://example.com:443/a", "javascript:alert(1)"} {
		if foodPublicURL(raw) {
			t.Fatal("unsafe source accepted", raw)
		}
	}
	if !foodPublicURL("https://example.com/a?b=c") || !foodPublicIP(netip.MustParseAddr("8.8.8.8")) {
		t.Fatal("public URL/IP rejected")
	}
	base, _ := url.Parse("https://example.com/post")
	photo := foodOGImage([]byte(`<meta content='/photo.jpg' property='og:image'>`), base)
	if photo != "https://example.com/photo.jpg" {
		t.Fatal("photo metadata", photo)
	}
}

func TestFoodPhotoPageImageAndRejectsInvalid(t *testing.T) {
	var paths []string
	client := &http.Client{Transport: foodRoundTrip(func(r *http.Request) (*http.Response, error) {
		paths = append(paths, r.URL.Path)
		if r.Header.Get("x-goog-api-key") != "" || r.Header.Get("Cookie") != "" {
			t.Fatal("photo request carries credentials")
		}
		data, content := string(noticePNG(t)), "image/png"
		if r.URL.Path == "/page" {
			data, content = `<meta property="og:image" content="/actual.png">`, "text/html"
		}
		if r.URL.Path == "/bad" {
			data = "invalid image"
		}
		return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {content}}, Body: io.NopCloser(strings.NewReader(data)), Request: r}, nil
	})}
	data, mime, e := fetchFoodImageWithClient(context.Background(), "https://example.com/page", client, 0)
	if e != nil || mime != "image/png" || string(data) != string(noticePNG(t)) || len(paths) != 2 || paths[1] != "/actual.png" {
		t.Fatal("original image import failed", paths, e)
	}
	if _, _, e = fetchFoodImageWithClient(context.Background(), "https://example.com/bad", client, 0); e == nil {
		t.Fatal("invalid image accepted")
	}
	before := len(paths)
	if _, _, e = fetchFoodImageWithClient(context.Background(), "https://127.0.0.1/private", client, 0); e == nil || len(paths) != before {
		t.Fatal("internal request escaped validation")
	}
}
