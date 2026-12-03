package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync/atomic"
	"testing"
)

func TestMenu161ClassificationValidationAndMultimodal(t *testing.T) {
	for _, mode := range []string{"normal", "none", "invalid", "duplicate", "failure"} {
		t.Run(mode, func(t *testing.T) {
			calls := 0
			client := &http.Client{Transport: foodRoundTrip(func(r *http.Request) (*http.Response, error) {
				calls++
				b, _ := io.ReadAll(r.Body)
				raw := string(b)
				if !strings.Contains(raw, "inlineData") || !strings.Contains(raw, "image/jpeg") || !strings.Contains(raw, "thinkingLevel") || strings.Contains(raw, "google_search") {
					t.Error("wrong multimodal request")
				}
				indices := []int{1}
				if mode == "none" {
					indices = nil
				}
				if mode == "invalid" {
					indices = []int{3}
				}
				if mode == "duplicate" {
					indices = []int{0, 0}
				}
				answer := foodMenuAnalysis{Indices: indices, Menus: []FoodMenu{{Name: "가상국밥", Price: "7,000원"}}}
				if mode == "failure" {
					return nil, fmt.Errorf("synthetic network failure")
				}
				result := map[string]any{"candidates": []any{map[string]any{"finishReason": "STOP", "content": map[string]any{"parts": []any{map[string]string{"text": string(jsonRaw(answer))}}}}}, "usageMetadata": map[string]int{"promptTokenCount": 12, "candidatesTokenCount": 34}}
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(string(jsonRaw(result)))), Request: r}, nil
			})}
			out, usage, e := analyzeRestaurantMenu(context.Background(), syntheticFoodKey, []foodMenuPicture{{Data: []byte("a")}, {Data: []byte("b")}}, false, client)
			if calls != 1 {
				t.Fatal(calls)
			}
			if mode == "invalid" || mode == "duplicate" || mode == "failure" {
				if e == nil {
					t.Fatal("invalid accepted")
				}
				return
			}
			if e != nil || usage.Input != 12 {
				t.Fatal(e, usage)
			}
			if mode == "none" && len(out.Menus) != 0 {
				t.Fatal("facts without a menu photo")
			}
		})
	}
}
func TestMenu161PipelinePersistenceAndRefresh(t *testing.T) {
	for _, direct := range []bool{true, false} {
		t.Run(fmt.Sprint(direct), func(t *testing.T) {
			a := fixture(t)
			owner := adminCookie(a)
			call(a, "POST", "/nearby-food/settings", foodTestSettings(a, "0"), owner)
			var gen atomic.Int32
			restaurantImageFixture(t, a, &gen)
			e := restaurantSyntheticEvidence()
			a.foodRestaurantCollect = func(context.Context, FoodSettings, string) (FoodRestaurantEvidence, error) { return e, nil }
			a.foodPlacePhotoCollect = func(context.Context, FoodRestaurantInfo) (FoodPlacePhotoResult, error) {
				r := FoodPlacePhotoResult{Images: e.Images}
				if direct {
					r.MenuPhotos = e.Images[5:7]
				}
				return r, nil
			}
			a.foodBlogPhotoCollect = func(context.Context, FoodRestaurantEvidence) ([]FoodRestaurantImage, error) { return nil, nil }
			analyzeCalls := 0
			a.foodMenuAnalyze = func(ctx context.Context, key string, p []foodMenuPicture, d bool) (foodMenuAnalysis, FoodUsage, error) {
				analyzeCalls++
				if d != direct || len(p) > 10 || len(p) < 2 {
					t.Error("candidate mode/count", d, len(p))
				}
				return foodMenuAnalysis{Indices: []int{0, 1}, Menus: []FoodMenu{{Name: "가상국밥", Price: "7,000원"}}}, FoodUsage{Input: 10, Output: 20}, nil
			}
			a.foodRestaurantWrite = func(ctx context.Context, key string, ev FoodRestaurantEvidence, m []FoodBlogMedia, notes string) (FoodBlogContent, FoodUsage, error) {
				if len(ev.MenuPictures) != 2 || len(ev.MenuFacts) != 1 {
					t.Error("menu evidence not passed to writer")
				}
				return restaurantSyntheticContent(ev, m), FoodUsage{Input: 100}, nil
			}
			c, usage, research, photos, err := a.runRestaurantBlog(context.Background(), foodSettings(&a.state), syntheticFoodKey, "가상국밥", "", func(int) {})
			if err != nil || len(c.MenuPhotos) != 2 || len(photos) < 2 || usage.Input != 110 || len(research.MenuPictures) != 0 || c.Sections[c.MenuSection].Heading != "메뉴 및 가격" {
				t.Fatal(err, c.MenuPhotos, usage)
			}
			if len(foodBlogMenus(&c, c.Sections[c.MenuSection])) != 2 {
				t.Fatal("wrong placement")
			}
			d := FoodBlogDraft{ID: "menu-test", Revision: 1, Topic: "가상국밥", Content: c, Research: research}
			a.state.FoodBlogDrafts = append(a.state.FoodBlogDrafts, d)
			for i, m := range c.MenuPhotos {
				path := fmt.Sprintf("/nearby-food/blog/image/menu-test/%d/%s", 5+i, m.Photo.ID)
				if call(a, "GET", path, nil, owner).Code != 200 {
					t.Fatal("menu photo not served")
				}
				if call(a, "GET", path, nil).Code == 200 {
					t.Fatal("private draft image leaked")
				}
			}
			if err := a.commitAnnouncement(func(*State) error { return nil }); err != nil {
				t.Fatal(err)
			}
			a.foodRestaurantImages = func(context.Context, FoodSettings, string) ([]FoodRestaurantImage, error) { return e.Images, nil }
			before := string(jsonRaw(c.MenuPhotos))
			f := foodTestSettings(a, "1")
			f.Set("draft", "menu-test")
			f.Set("draft_revision", "1")
			resp := call(a, "POST", "/nearby-food/blog/images", f, owner)
			if resp.Code != 200 {
				t.Fatal(resp.Code, resp.Body.String())
			}
			current := foodBlogDraft(&a.state, "menu-test")
			if string(jsonRaw(current.Content.MenuPhotos)) != before || analyzeCalls != 1 {
				t.Fatal("refresh changed menu or called AI")
			}
			for _, m := range current.Content.MenuPhotos {
				if _, e := os.Stat(a.dir + "/photos/" + m.Photo.ID); e != nil {
					t.Fatal("menu photo pruned", e)
				}
			}
		})
	}
}

func TestMenu161WriterReceivesImagesAndGuardsPrice(t *testing.T) {
	for _, bad := range []bool{false, true} {
		t.Run(fmt.Sprint(bad), func(t *testing.T) {
			e := restaurantSyntheticEvidence()
			e.MenuPictures = []foodMenuPicture{{Data: []byte("synthetic-menu-image")}}
			e.MenuFacts = []FoodMenu{{Name: "가상국밥", Price: "7,000원"}}
			client := &http.Client{Transport: foodRoundTrip(func(r *http.Request) (*http.Response, error) {
				b, _ := io.ReadAll(r.Body)
				if !strings.Contains(string(b), "inlineData") || !strings.Contains(string(b), "menu_board_readback") {
					t.Fatal("menu image not sent to writer")
				}
				c := restaurantSyntheticContent(e, make([]FoodBlogMedia, 5))
				price := "7,000원"
				if bad {
					price = "99,000원"
				}
				c.Sections[1].Body += " 가상국밥은 " + price + "으로 적혀 있어요."
				captions := []string{}
				for _, m := range c.Media {
					captions = append(captions, m.Caption)
				}
				answer := map[string]any{"title": c.Title, "intro": c.Intro, "sections": c.Sections, "closing": c.Closing, "tips": c.Tips, "hashtags": c.Hashtags, "captions": captions}
				result := map[string]any{"candidates": []any{map[string]any{"finishReason": "STOP", "content": map[string]any{"parts": []any{map[string]string{"text": string(jsonRaw(answer))}}}}}}
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(string(jsonRaw(result)))), Request: r}, nil
			})}
			_, _, err := writeRestaurantBlogWithClient(context.Background(), syntheticFoodKey, e, make([]FoodBlogMedia, 5), "", client)
			if bad && err == nil || !bad && err != nil {
				t.Fatal("price guard", err)
			}
		})
	}
}
