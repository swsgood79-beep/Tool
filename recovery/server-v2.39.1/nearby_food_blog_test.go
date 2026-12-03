package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
)

func syntheticBlogContent() FoodBlogContent {
	c := FoodBlogContent{Title: "가상 주제로 준비하는 알찬 하루", Intro: "새로운 하루를 준비하는 이야기를 나눠요. 취향에 맞게 골라보면 더 즐거워요.", Closing: "작은 준비가 하루를 더 편안하게 만들어줘요. 마음에 드는 방법으로 시작해보세요.", Tips: []string{"필요한 준비를 먼저 확인해요.", "사진과 글이 잘 어울리는지 살펴봐요.", "일정에 맞게 여유를 두면 좋아요."}, Hashtags: []string{"#가상주제", "#하루준비", "#일상기록", "#취향찾기", "#알찬하루", "#생활팁", "#블로그", "#이야기"}}
	for i := 0; i < 4; i++ {
		c.Sections = append(c.Sections, FoodBlogSection{Heading: fmt.Sprintf("%d. 취향을 살리는 작은 장면", i+1), Body: "처음에는 가볍게 살펴보면 좋아요. 눈에 들어오는 특징부터 정리해봐요.\n" + foodBlogMarker(i) + "\n작은 차이를 찾아보는 것도 재미있어요. 나에게 맞는 방식으로 즐겨보세요.", ImageKeywords: []string{fmt.Sprintf("가상 주제 %d 장면", i), fmt.Sprintf("가상 주제 %d 분위기", i), fmt.Sprintf("가상 주제 %d 준비", i), fmt.Sprintf("가상 주제 %d 기록", i)}, Caption: fmt.Sprintf("가상 주제와 어울리는 장면 %d", i+1)})
	}
	return c
}
func blogFakeGemini(t *testing.T, mode string, calls *atomic.Int32) *http.Client {
	t.Helper()
	return &http.Client{Transport: foodRoundTrip(func(r *http.Request) (*http.Response, error) {
		phase := calls.Add(1)
		var body map[string]any
		if json.NewDecoder(r.Body).Decode(&body) != nil {
			t.Fatal("bad body")
		}
		config := body["generationConfig"].(map[string]any)
		thinking := config["thinkingConfig"].(map[string]any)
		if r.URL.String() != foodGeminiEndpoint || r.Header.Get("x-goog-api-key") != syntheticFoodKey || body["tools"] != nil || config["responseMimeType"] != "application/json" || thinking["thinkingLevel"] != "LOW" {
			t.Fatal("incorrect JSON blog payload")
		}
		c := syntheticBlogContent()
		var answer any
		if phase%2 == 1 {
			for i := range c.Sections {
				c.Sections[i].Body = ""
			}
			if mode == "bad-plan" {
				c.Sections = c.Sections[:3]
			}
			answer = c
		} else {
			var sections []any
			for _, i := range []int{3, 1, 0, 2} {
				text := c.Sections[i].Body
				if mode == "short" {
					text = "짧은 문장입니다. " + foodBlogMarker(i)
				}
				if mode == "unknown-price" {
					text += " 가격은 99,000원이에요."
				}
				if mode == "wrong-marker" {
					text = strings.ReplaceAll(text, foodBlogMarker(i), "{{IMG_99}}")
				}
				sections = append(sections, map[string]any{"index": i, "body": text})
			}
			answer = map[string]any{"sections": sections}
		}
		finish := "STOP"
		if mode == "truncated" && phase%2 == 0 {
			finish = "MAX_TOKENS"
		}
		raw := map[string]any{"candidates": []any{map[string]any{"finishReason": finish, "content": map[string]any{"parts": []any{map[string]string{"text": string(jsonRaw(answer))}}}}}, "usageMetadata": map[string]int{"promptTokenCount": 100, "candidatesTokenCount": 200, "thoughtsTokenCount": 10}}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(string(jsonRaw(raw)))), Request: r}, nil
	})}
}
func TestFoodBlogTwoJSONPhasesFourSectionsMarkersAndEightTags(t *testing.T) {
	for _, mode := range []string{"normal", "bad-plan", "short", "wrong-marker", "unknown-price", "truncated"} {
		t.Run(mode, func(t *testing.T) {
			var calls atomic.Int32
			c, usage, e := generateFoodBlogWithClient(context.Background(), syntheticFoodKey, "가상 주제", "가상 확인 자료", blogFakeGemini(t, mode, &calls))
			if mode != "normal" {
				if e == nil {
					t.Fatal("bad blog accepted")
				}
				if mode == "bad-plan" && calls.Load() != 1 {
					t.Fatal("called second phase after invalid plan")
				}
				return
			}
			if e != nil || validateFoodBlog(c) != nil || len(c.Sections) != 4 || len(c.Hashtags) != 8 || calls.Load() != 2 || usage.Input != 200 || usage.Output != 400 {
				t.Fatal(e, c, usage)
			}
			for i, s := range c.Sections {
				if !strings.Contains(s.Body, foodBlogMarker(i)) || len(s.ImageKeywords) != 4 {
					t.Fatal("markers/keywords missing")
				}
			}
		})
	}
}
func blogSyntheticImage(t *testing.T, width int, variant byte) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, width, 360))
	for y := 0; y < 360; y++ {
		for x := 0; x < width; x++ {
			img.SetRGBA(x, y, color.RGBA{uint8(40 + variant*31), uint8(90 + variant*19), uint8(150 + variant*11), 255})
		}
	}
	var b bytes.Buffer
	if e := png.Encode(&b, img); e != nil {
		t.Fatal(e)
	}
	return b.Bytes()
}
func blogMockImages(t *testing.T, a *App, generation *atomic.Int32) {
	t.Helper()
	pictures := map[string][]byte{}
	for i := 0; i < 4; i++ {
		pictures[strconv.Itoa(i)] = blogSyntheticImage(t, 640, byte(i+1))
	}
	tiny := blogSyntheticImage(t, 399, 1)
	a.foodBlogImageSearch = func(ctx context.Context, cfg FoodSettings, q string) ([]foodBlogImageCandidate, error) {
		parts := strings.Fields(q)
		index := "0"
		for _, p := range parts {
			if p == "0" || p == "1" || p == "2" || p == "3" {
				index = p
				break
			}
		}
		return []foodBlogImageCandidate{{URL: "https://images.example.com/fail-" + index}, {URL: "https://images.example.com/tiny-" + index}, {URL: fmt.Sprintf("https://images.example.com/good-%s-%d", index, generation.Load())}}, nil
	}
	a.foodImageFetch = func(ctx context.Context, raw string) ([]byte, string, error) {
		if strings.Contains(raw, "fail-") {
			return nil, "", errors.New("synthetic HTTP403")
		}
		if strings.Contains(raw, "tiny-") {
			return tiny, "image/png", nil
		}
		parts := strings.Split(raw, "good-")
		if len(parts) != 2 {
			return nil, "", errors.New("unexpected URL")
		}
		index := strings.Split(parts[1], "-")[0]
		if generation.Load() > 0 {
			return blogSyntheticImage(t, 640, byte(generation.Load()*4+int32(index[0]-'0')+1)), "image/png", nil
		}
		return pictures[index], "image/png", nil
	}
}
func TestFoodBlogImageProvidersAndCredentialBoundaries(t *testing.T) {
	for _, legacy := range []bool{false, true} {
		t.Run(fmt.Sprint(legacy), func(t *testing.T) {
			client := &http.Client{Transport: foodRoundTrip(func(r *http.Request) (*http.Response, error) {
				if strings.Contains(r.URL.RawQuery, syntheticNaverID) || strings.Contains(r.URL.RawQuery, syntheticNaverSecret) {
					t.Fatal("credentials in URL")
				}
				if legacy {
					if r.URL.Host != "openapi.naver.com" || r.URL.Path != "/v1/search/image" || r.Header.Get("X-Naver-Client-Secret") != syntheticNaverSecret || r.Header.Get("X-NCP-APIGW-API-KEY") != "" {
						t.Fatal("wrong legacy route")
					}
				} else {
					if r.URL.Host != "naverapihub.apigw.ntruss.com" || r.URL.Query().Get("format") != "json" || r.Header.Get("X-NCP-APIGW-API-KEY") != syntheticNaverSecret || r.Header.Get("X-Naver-Client-Secret") != "" {
						t.Fatal("wrong HUB route")
					}
				}
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"items":[{"link":"https://images.example.com/valid.jpg","thumbnail":"https://search.pstatic.net/valid.jpg","sizewidth":"640"},{"link":"http://127.0.0.1/private","thumbnail":"https://search.pstatic.net/thumb.jpg","sizewidth":320}]}`)), Request: r}, nil
			})}
			result, e := searchFoodBlogImagesWithClient(context.Background(), syntheticNaverID, syntheticNaverSecret, legacy, "가상 장면", client)
			if e != nil || len(result) != 2 || result[0].Width != 640 || result[1].URL != "https://search.pstatic.net/thumb.jpg" {
				t.Fatal(e, result)
			}
		})
	}
}
func TestFoodBlogMinimumImageWidthFallbackAndNoKeys(t *testing.T) {
	a := fixture(t)
	var generation atomic.Int32
	blogMockImages(t, a, &generation)
	original := syntheticBlogContent()
	content, photos := a.populateFoodBlogImages(context.Background(), FoodSettings{}, original)
	if len(photos) != 4 {
		t.Fatalf("next candidates not used: %d", len(photos))
	}
	for i, s := range content.Sections {
		if s.Photo == nil || s.Photo.Width < 400 || !strings.Contains(s.SourceURL, "good-") || s.Body != original.Sections[i].Body {
			t.Fatal("bad image or changed text", s)
		}
		raw, e := os.ReadFile(filepath.Join(a.dir, "photos", s.Photo.ID))
		if e != nil || bytes.HasPrefix(raw, []byte("\x89PNG")) {
			t.Fatal("image not protected")
		}
	}
	refreshed, newPhotos := a.populateFoodBlogImages(context.Background(), FoodSettings{}, content)
	if len(newPhotos) != 0 {
		t.Fatal("same image fetched as replacement")
	}
	for i, s := range refreshed.Sections {
		if s.Photo.ID != content.Sections[i].Photo.ID || s.Body != content.Sections[i].Body {
			t.Fatal("failed refresh lost photo or text")
		}
	}
	a.foodBlogImageSearch = nil
	a.foodImageFetch = func(context.Context, string) ([]byte, string, error) {
		t.Fatal("fetched without keys")
		return nil, "", nil
	}
	t.Setenv("NAVER_CLIENT_ID", "")
	t.Setenv("NAVER_CLIENT_SECRET", "")
	missing, p := a.populateFoodBlogImages(context.Background(), FoodSettings{}, original)
	if len(p) != 0 || missing.Sections[0].ImageNote == "" {
		t.Fatal("missing keys did not give safe guidance")
	}
}
func blogTestForm() url.Values {
	return url.Values{"csrf": {"admin-csrf"}, "revision": {"1"}, "topic": {"가상 주제로 준비하는 하루"}, "notes": {"가상 확인 자료"}}
}
func TestFoodBlogPermissionsPersistencePublishAndPhotoOnlyRefresh(t *testing.T) {
	a := fixture(t)
	owner := adminCookie(a)
	member := talkMember139(a)
	settings := foodTestSettings(a, "0")
	settings.Set("monthly_limit", "10")
	call(a, "POST", "/nearby-food/settings", settings, owner)
	var generateCalls, generation atomic.Int32
	a.foodBlogGenerate = func(context.Context, string, string, string) (FoodBlogContent, FoodUsage, error) {
		generateCalls.Add(1)
		return syntheticBlogContent(), FoodUsage{Input: 20, Output: 50}, nil
	}
	blogMockImages(t, a, &generation)
	form := blogTestForm()
	before := string(jsonRaw([]any{a.state.Projects, a.state.Events, a.state.AdminAccounts, a.state.FoodDrafts}))
	if w := call(a, "POST", "/nearby-food/blog/generate", form); w.Code != 401 {
		t.Fatal(w.Code)
	}
	if w := call(a, "POST", "/nearby-food/blog/generate", form, member); w.Code != 403 {
		t.Fatal(w.Code)
	}
	form.Set("csrf", "wrong")
	if w := call(a, "POST", "/nearby-food/blog/generate", form, owner); w.Code != 403 {
		t.Fatal(w.Code)
	}
	form.Set("csrf", "admin-csrf")
	if generateCalls.Load() != 0 {
		t.Fatal("unauthorized generation")
	}
	w := call(a, "POST", "/nearby-food/blog/generate", form, owner)
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	if len(a.state.FoodBlogDrafts) != 1 || a.state.Food.Analyses != 1 {
		t.Fatal("draft not saved")
	}
	d := a.state.FoodBlogDrafts[0]
	if len(foodBlogAllPhotos(d.Content)) != 4 {
		t.Fatal("photos missing")
	}
	restarted, e := newApp(a.dir)
	if e != nil || len(restarted.state.FoodBlogDrafts) != 1 {
		t.Fatal("blog not recovered on restart", e)
	}
	if after := string(jsonRaw([]any{a.state.Projects, a.state.Events, a.state.AdminAccounts, a.state.FoodDrafts})); after != before {
		t.Fatal("business records changed")
	}
	for i, s := range d.Content.Sections {
		path := fmt.Sprintf("/nearby-food/blog/image/%s/%d/%s", d.ID, i, s.Photo.ID)
		if call(a, "GET", path, nil, owner).Code != 200 {
			t.Fatal("private preview unavailable")
		}
		if call(a, "GET", path, nil, member).Code != 403 {
			t.Fatal("private preview leaked")
		}
	}
	publish := url.Values{"csrf": {"admin-csrf"}, "revision": {"1"}, "draft": {d.ID}, "draft_revision": {"1"}}
	if w := call(a, "POST", "/nearby-food/blog/publish", publish, owner); w.Code != 400 {
		t.Fatal("published without confirmation")
	}
	publish.Set("confirm", "1")
	if w := call(a, "POST", "/nearby-food/blog/publish", publish, owner); w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	post := a.state.Community[0]
	if post.Food.Blog == nil || len(post.Photos) != 4 {
		t.Fatal("inline post not stored")
	}
	a.state.Community[0].Likes = []string{"synthetic-like"}
	generation.Add(1)
	refresh := url.Values{"csrf": {"admin-csrf"}, "revision": {"1"}, "draft": {d.ID}, "draft_revision": {"2"}}
	if w := call(a, "POST", "/nearby-food/blog/images", refresh, owner); w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	latest := a.state.FoodBlogDrafts[0]
	if generateCalls.Load() != 1 || a.state.Food.Analyses != 1 {
		t.Fatal("photo refresh called AI or charged analysis")
	}
	for i, s := range latest.Content.Sections {
		if s.Body != d.Content.Sections[i].Body || s.Photo.ID == d.Content.Sections[i].Photo.ID {
			t.Fatal("photo-only refresh changed text or kept photo")
		}
		if _, e := os.Stat(filepath.Join(a.dir, "photos", post.Photos[i].ID)); e != nil {
			t.Fatal("published photo deleted during draft refresh")
		}
	}
	publish.Set("draft_revision", "3")
	if w := call(a, "POST", "/nearby-food/blog/publish", publish, owner); w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	if len(a.state.Community) != 1 || len(a.state.Community[0].Likes) != 1 {
		t.Fatal("post replacement lost metadata")
	}
	page := call(a, "GET", "/community-admin/"+post.ID, nil, owner)
	if page.Code != 200 || strings.Count(page.Body.String(), `class="food-blog-section"`) != 4 || strings.Contains(page.Body.String(), "{{IMG_") {
		t.Fatal("bad article", page.Code)
	}
}
