package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func restaurantSyntheticEvidence() FoodRestaurantEvidence {
	e := FoodRestaurantEvidence{Query: "가상시 가상국밥", Venue: FoodRestaurantInfo{Name: "가상국밥", RoadAddress: "가상시 가상로 10", Address: "가상시 가상동 1", Category: "음식점 > 한식", Telephone: "051-000-0000", Link: "https://example.com/store"}}
	for i := 0; i < 10; i++ {
		e.Reviews = append(e.Reviews, FoodBlog{Title: fmt.Sprintf("가상국밥 후기%d", i), Description: "국밥 8,000원입니다. 담백하다는 후기가 있어요. 영업시간은 10:00부터로 소개해요. 주차는 방문 전에 확인해요.", URL: fmt.Sprintf("https://example.com/review/%d", i)})
	}
	for i := 0; i < 15; i++ {
		e.Images = append(e.Images, FoodRestaurantImage{URL: fmt.Sprintf("https://images.example.com/food-%d", i), Title: fmt.Sprintf("가상국밥 음식 사진%d", i), Width: 600})
	}
	return e
}
func restaurantSyntheticContent(e FoodRestaurantEvidence, media []FoodBlogMedia) FoodBlogContent {
	c := FoodBlogContent{Version: 2, Title: "가상국밥 한 그릇을 살펴봐요", Intro: "따뜻한 한 끼를 찾을 때 살펴볼 곳이에요. 가상국밥의 정보를 모아봤어요. 메뉴와 분위기를 함께 알아봐요.", Restaurant: &e.Venue, Closing: "국밥을 좋아하는 분께 추천해요. 방문 전 최신 정보를 확인해요.", Tips: []string{"주차는 방문 전에 확인해요."}, Media: media, Hashtags: []string{"#가상국밥", "#가상시", "#국밥", "#한식", "#식사", "#점심", "#따뜻한한끼", "#메뉴", "#맛집정보", "#방문팁"}}
	for i := 0; i < 4; i++ {
		markers := foodBlogMarker(i)
		if i == 3 {
			markers += "\n" + foodBlogMarker(4)
		}
		c.Sections = append(c.Sections, FoodBlogSection{Heading: []string{"매장과 분위기", "대표 메뉴를 살펴봐요", "후기로 보는 맛 특징", "방문 꿀팁"}[i], Body: "확인한 자료를 살펴봐요. 국밥을 소개하는 곳이에요. 담백하다는 후기가 있어요. 방문 전 최신 안내도 함께 확인해요.\n" + markers})
	}
	for i := range c.Media {
		if c.Media[i].Caption == "" {
			c.Media[i].Caption = fmt.Sprintf("가상국밥 관련 사진%d", i+1)
		}
	}
	return c
}
func restaurantFakeNaver(t *testing.T, started chan<- string, release <-chan struct{}) *http.Client {
	return &http.Client{Transport: foodRoundTrip(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host != "openapi.naver.com" || r.Header.Get("X-Naver-Client-Id") != "synthetic-id" || r.Header.Get("X-Naver-Client-Secret") != "synthetic-secret" || r.Header.Get("X-NCP-APIGW-API-KEY") != "" || r.URL.Query().Get("query") == "" {
			t.Error("wrong Naver endpoint/headers")
		}
		kind := ""
		var items any
		switch r.URL.Path {
		case "/v1/search/local.json":
			kind = "local"
			if r.URL.Query().Get("display") != "5" {
				t.Error("local display")
			}
			items = []any{map[string]string{"title": "<b>다른식당</b>", "address": "가상시 다른동"}, map[string]string{"title": "<b>가상국밥</b>", "roadAddress": "가상시 가상로 10", "address": "가상시 가상동 1", "category": "음식점 &gt; 한식", "telephone": "051-000-0000", "link": "https://example.com/store"}}
		case "/v1/search/blog.json":
			kind = "blog"
			if r.URL.Query().Get("display") != "10" || r.URL.Query().Get("sort") != "sim" || !strings.HasSuffix(r.URL.Query().Get("query"), " 후기") {
				t.Error("blog query")
			}
			rows := []any{}
			for _, b := range restaurantSyntheticEvidence().Reviews {
				rows = append(rows, map[string]string{"title": "<b>" + b.Title + "</b>", "description": b.Description, "link": b.URL})
			}
			items = rows
		case "/v1/search/image":
			kind = "image"
			if r.URL.Query().Get("display") != "15" || r.URL.Query().Get("filter") != "large" {
				t.Error("image query")
			}
			rows := []any{}
			for _, img := range restaurantSyntheticEvidence().Images {
				rows = append(rows, map[string]any{"title": img.Title, "link": img.URL, "sizewidth": "600"})
			}
			items = rows
		default:
			t.Error("unexpected endpoint", r.URL.Path)
		}
		if started != nil {
			started <- kind
			<-release
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(string(jsonRaw(map[string]any{"items": items})))), Request: r}, nil
	})}
}
func TestRestaurantNaverParallelThreeAPIsAndExactVenue(t *testing.T) {
	t.Setenv("NAVER_CLIENT_ID", "synthetic-id")
	t.Setenv("NAVER_CLIENT_SECRET", "synthetic-secret")
	started := make(chan string, 3)
	release := make(chan struct{})
	done := make(chan FoodRestaurantEvidence, 1)
	var failure error
	go func() {
		e, err := collectFoodRestaurantWithClient(context.Background(), FoodSettings{}, "가상시 가상국밥", restaurantFakeNaver(t, started, release))
		failure = err
		done <- e
	}()
	seen := map[string]bool{}
	for i := 0; i < 3; i++ {
		select {
		case kind := <-started:
			seen[kind] = true
		case <-time.After(2 * time.Second):
			close(release)
			t.Fatal("searches were not parallel")
		}
	}
	close(release)
	e := <-done
	if failure != nil || len(seen) != 3 || e.Venue.Name != "가상국밥" || e.Venue.Category != "음식점 > 한식" || len(e.Reviews) != 10 || len(e.Images) != 15 || e.Venue.RoadAddress == "" || e.Venue.Telephone == "" {
		t.Fatal(failure, e)
	}
}
func restaurantImageFixture(t *testing.T, a *App, generation *atomic.Int32) {
	a.foodImageFetch = func(ctx context.Context, raw string) ([]byte, string, error) {
		if strings.Contains(raw, "fail") {
			return nil, "", fmt.Errorf("synthetic403")
		}
		w := 600
		if strings.Contains(raw, "small") {
			w = 499
		}
		var index int
		fmt.Sscanf(raw, "https://images.example.com/food-%d", &index)
		if strings.Contains(raw, "same") {
			index = 0
		}
		img := image.NewRGBA(image.Rect(0, 0, w, 400))
		shade := uint8(50 + index*11 + int(generation.Load())*19)
		for y := 0; y < 400; y++ {
			for x := 0; x < w; x++ {
				img.Set(x, y, color.RGBA{shade, uint8(180 - index*5), 100, 255})
			}
		}
		var b bytes.Buffer
		png.Encode(&b, img)
		return b.Bytes(), "image/png", nil
	}
}
func TestRestaurantFivePhotosActualWidthLogoAndDuplicateFallback(t *testing.T) {
	a := fixture(t)
	var generation atomic.Int32
	restaurantImageFixture(t, a, &generation)
	e := restaurantSyntheticEvidence()
	e.Images = append([]FoodRestaurantImage{{URL: "https://images.example.com/logo", Title: "로고 배너", Width: 600}, {URL: "https://images.example.com/small", Title: "식당사진", Width: 700}, {URL: "https://images.example.com/fail", Thumbnail: "https://images.example.com/food-0", Title: "실패원본의 대체 사진", Width: 600}, {URL: "https://images.example.com/same", Title: "같은사진다른URL", Width: 600}}, e.Images...)
	media, photos := a.selectRestaurantPhotos(context.Background(), e.Images, nil)
	if len(media) != 5 || len(photos) != 5 {
		t.Fatal("five usable photos missing", len(photos))
	}
	seen := map[string]bool{}
	for _, m := range media {
		if m.Photo == nil || m.Photo.Width < 500 || seen[m.ImageHash] || strings.Contains(m.Title, "배너") {
			t.Fatal("bad image selection")
		}
		seen[m.ImageHash] = true
		b, err := os.ReadFile(filepath.Join(a.dir, "photos", m.Photo.ID))
		if err != nil || bytes.HasPrefix(b, []byte("\x89PNG")) {
			t.Fatal("photo storage")
		}
	}
	refreshed, added := a.selectRestaurantPhotos(context.Background(), nil, media)
	if len(added) != 0 || string(jsonRaw(refreshed[0].Photo)) != string(jsonRaw(media[0].Photo)) {
		t.Fatal("missing-image refresh lost original")
	}
}
func restaurantFakeGemini(t *testing.T, calls *atomic.Int32, mode string) *http.Client {
	return &http.Client{Transport: foodRoundTrip(func(r *http.Request) (*http.Response, error) {
		calls.Add(1)
		var body map[string]any
		json.NewDecoder(r.Body).Decode(&body)
		cfg := body["generationConfig"].(map[string]any)
		if cfg["responseMimeType"] != "application/json" || cfg["thinkingConfig"].(map[string]any)["thinkingLevel"] != "LOW" || body["tools"] != nil {
			t.Error("wrong single JSON payload")
		}
		raw := string(jsonRaw(body))
		if !strings.Contains(raw, "actual_blog_summaries") || !strings.Contains(raw, "후기9") || !strings.Contains(raw, "selected_photo_titles") {
			t.Error("evidence missing")
		}
		e := restaurantSyntheticEvidence()
		c := restaurantSyntheticContent(e, make([]FoodBlogMedia, 5))
		captions := []string{}
		for _, m := range c.Media {
			captions = append(captions, m.Caption)
		}
		if mode == "price" {
			c.Sections[0].Body += " 가격은 99,000원이에요."
		}
		if mode == "short" {
			c.Sections[0].Body = "한 문장이에요. {{IMG_1}}"
		}
		if mode == "marker" {
			c.Sections[0].Body = strings.ReplaceAll(c.Sections[0].Body, "{{IMG_1}}", "{{IMG_5}}")
		}
		if mode == "tags" {
			c.Hashtags = c.Hashtags[:8]
		}
		answer := map[string]any{"title": c.Title, "intro": c.Intro, "sections": c.Sections, "closing": c.Closing, "tips": c.Tips, "hashtags": c.Hashtags, "captions": captions}
		result := map[string]any{"candidates": []any{map[string]any{"finishReason": "STOP", "content": map[string]any{"parts": []any{map[string]string{"text": string(jsonRaw(answer))}}}}}, "usageMetadata": map[string]int{"promptTokenCount": 100, "candidatesTokenCount": 200}}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(string(jsonRaw(result)))), Request: r}, nil
	})}
}
func TestRestaurantSingleJSONEvidenceAndNoInventedNumbers(t *testing.T) {
	for _, mode := range []string{"normal", "price", "short", "marker", "tags"} {
		t.Run(mode, func(t *testing.T) {
			var calls atomic.Int32
			c, usage, e := writeRestaurantBlogWithClient(context.Background(), syntheticFoodKey, restaurantSyntheticEvidence(), make([]FoodBlogMedia, 5), "", restaurantFakeGemini(t, &calls, mode))
			if calls.Load() != 1 {
				t.Fatal("more than one Gemini call")
			}
			if mode != "normal" {
				if e == nil {
					t.Fatal("invalid content accepted")
				}
				return
			}
			if e != nil || validateFoodBlog(c) != nil || usage.Input != 100 || len(c.Media) != 5 || len(c.Sources) != 11 {
				t.Fatal(e, c)
			}
		})
	}
}

func TestRestaurantHTTPFailureCleanupAndRefreshKeepsText(t *testing.T) {
	for _, mode := range []string{"normal", "naver-failure", "save-failure", "settings-change"} {
		t.Run(mode, func(t *testing.T) {
			a := fixture(t)
			owner := adminCookie(a)
			call(a, "POST", "/nearby-food/settings", foodTestSettings(a, "0"), owner)
			var generation, writes atomic.Int32
			restaurantImageFixture(t, a, &generation)
			a.foodRestaurantCollect = func(context.Context, FoodSettings, string) (FoodRestaurantEvidence, error) {
				if mode == "naver-failure" {
					return FoodRestaurantEvidence{}, fmt.Errorf("synthetic search failure")
				}
				return restaurantSyntheticEvidence(), nil
			}
			a.foodRestaurantWrite = func(ctx context.Context, key string, e FoodRestaurantEvidence, m []FoodBlogMedia, notes string) (FoodBlogContent, FoodUsage, error) {
				writes.Add(1)
				if mode == "save-failure" {
					a.mu.Lock()
					a.directHook = func(phase, name string) error {
						if phase == "written" {
							return fmt.Errorf("synthetic disk failure")
						}
						return nil
					}
					a.mu.Unlock()
				}
				if mode == "settings-change" {
					a.mu.Lock()
					a.commitAnnouncement(func(s *State) error { s.Food.Revision++; return nil })
					a.mu.Unlock()
				}
				return restaurantSyntheticContent(e, m), FoodUsage{Input: 100}, nil
			}
			form := blogTestForm()
			form.Set("topic", "가상시 가상국밥")
			w := call(a, "POST", "/nearby-food/blog/generate", form, owner)
			if mode != "normal" {
				if w.Code < 400 || len(a.state.FoodBlogDrafts) != 0 {
					t.Fatal("failure saved draft", w.Code, w.Body.String())
				}
				files, _ := os.ReadDir(filepath.Join(a.dir, "photos"))
				if len(files) != 0 {
					t.Fatal("failed generation leaked files")
				}
				if mode == "naver-failure" && writes.Load() != 0 {
					t.Fatal("paid AI without evidence")
				}
				return
			}
			if w.Code != 200 {
				t.Fatal(w.Code, w.Body.String())
			}
			d := a.state.FoodBlogDrafts[0]
			if d.Content.Version != 2 || d.Research == nil || len(foodBlogAllPhotos(d.Content)) != 5 {
				t.Fatal("new schema not stored")
			}
			fresh, e := newApp(a.dir)
			if e != nil || fresh.state.FoodBlogDrafts[0].Content.Restaurant.Name != "가상국밥" {
				t.Fatal("restart lost evidence", e)
			}
			before := string(jsonRaw(d.Content.Sections))
			a.foodRestaurantImages = func(context.Context, FoodSettings, string) ([]FoodRestaurantImage, error) {
				return restaurantSyntheticEvidence().Images, nil
			}
			generation.Add(1)
			refresh := url.Values{"csrf": {"admin-csrf"}, "revision": {"1"}, "draft": {d.ID}, "draft_revision": {"1"}}
			if w = call(a, "POST", "/nearby-food/blog/images", refresh, owner); w.Code != 200 {
				t.Fatal(w.Code, w.Body.String())
			}
			if string(jsonRaw(a.state.FoodBlogDrafts[0].Content.Sections)) != before || writes.Load() != 1 || a.state.Food.Analyses != 1 {
				t.Fatal("image refresh regenerated text or charged quota")
			}
		})
	}
}
