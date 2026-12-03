package main

import (
	"context"
	"encoding/base64"
	"fmt"
	"github.com/chromedp/chromedp"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestPlacePhoto160URLAndIdentityBoundaries(t *testing.T) {
	for _, raw := range []string{"https://m.place.naver.com/restaurant/123/photo", "https://m.place.naver.com/place/123"} {
		if foodPhotoPlaceID(raw) != "123" {
			t.Fatal(raw)
		}
	}
	for _, raw := range []string{"http://m.place.naver.com/place/123", "https://m.place.naver.com.evil.test/place/123", "https://user:pass@m.place.naver.com/place/123", "https://m.place.naver.com/place/not-id"} {
		if foodPhotoPlaceID(raw) != "" {
			t.Fatal(raw)
		}
	}
	for _, raw := range []string{"https://ldb-phinf.pstatic.net/food.jpg?type=f200_200", "https://pup-review-phinf.pstatic.net/food.jpg?type=w200", "https://search.pstatic.net/food.jpg"} {
		if foodPlaceHighPhoto(raw) == "" {
			t.Fatal(raw)
		}
	}
	for _, raw := range []string{"https://evilpstatic.net/food.jpg", "https://ldb-phinf.pstatic.net.evil.test/food.jpg", "https://pup-review-phinf.pstatic.net/profile.jpg", "https://127.0.0.1/a.jpg", "http://ldb-phinf.pstatic.net/food.jpg"} {
		if foodPlaceHighPhoto(raw) != "" {
			t.Fatal(raw)
		}
	}
	if !strings.Contains(foodPlaceHighPhoto("https://pup-review-phinf.pstatic.net/food.jpg?type=w200"), "w1200") {
		t.Fatal("high-resolution conversion")
	}
	if foodMobileBlogURL("https://blog.naver.com/sample/1234") != "https://m.blog.naver.com/sample/1234" || foodMobileBlogURL("https://blog.naver.com.evil.test/sample/1234") != "" {
		t.Fatal("blog boundary")
	}
	v := FoodRestaurantInfo{Name: "가상식당", RoadAddress: "가상광역시 예시구 가상로 10"}
	if !foodPlacePhotoIdentity("가상식당 가상시 예시구 가상로10", v) || foodPlacePhotoIdentity("가상식당 다른구 가상로10", v) {
		t.Fatal("branch identity")
	}
}
func TestPlacePhoto160PreferredAndFallbackPreservesStoredPhotos(t *testing.T) {
	for _, mode := range []string{"place", "too-few", "error", "broken-download"} {
		t.Run(mode, func(t *testing.T) {
			a := fixture(t)
			var generation atomic.Int32
			restaurantImageFixture(t, a, &generation)
			e := restaurantSyntheticEvidence()
			blogCalls := 0
			a.foodPlacePhotoCollect = func(context.Context, FoodRestaurantInfo) (FoodPlacePhotoResult, error) {
				if mode == "error" {
					return FoodPlacePhotoResult{}, fmt.Errorf("synthetic CAPTCHA")
				}
				n := 5
				if mode == "too-few" {
					n = 2
				}
				images := append([]FoodRestaurantImage(nil), e.Images[:n]...)
				for i := range images {
					images[i].Origin = "place-visitor"
					if mode == "broken-download" {
						images[i].URL = "https://images.example.com/fail" + fmtID(int64(i))
					}
				}
				return FoodPlacePhotoResult{PlaceID: "123", Images: images}, nil
			}
			a.foodBlogPhotoCollect = func(context.Context, FoodRestaurantEvidence) ([]FoodRestaurantImage, error) {
				blogCalls++
				images := append([]FoodRestaurantImage(nil), e.Images[5:10]...)
				for i := range images {
					images[i].Origin = "blog-body"
				}
				return images, nil
			}
			media, photos := a.restaurantPreferredPhotos(context.Background(), FoodSettings{}, e, nil)
			if len(photos) != 5 {
				t.Fatal("fallback did not fill photos", len(photos))
			}
			if mode == "place" {
				if blogCalls != 0 || media[0].Origin != "place-visitor" {
					t.Fatal("place priority")
				}
				a.foodPlacePhotoCollect = func(context.Context, FoodRestaurantInfo) (FoodPlacePhotoResult, error) {
					return FoodPlacePhotoResult{}, fmt.Errorf("blocked")
				}
				again, added := a.restaurantPreferredPhotos(context.Background(), FoodSettings{}, e, media)
				if len(added) != 0 || again[0].Photo.ID != media[0].Photo.ID {
					t.Fatal("refresh replaced accurate saved Place photos with generic images")
				}
			} else if blogCalls != 1 {
				t.Fatal("blog fallback not called", blogCalls)
			}
		})
	}
}
func TestPlacePhoto160Browser(t *testing.T) {
	if os.Getenv("PLACE160_BROWSER") != "1" {
		t.Skip("optional actual Chrome local DOM fixtures")
	}
	browser := foodFindBrowser()
	if browser == "" {
		t.Fatal("Chromium missing")
	}
	data := base64.StdEncoding.EncodeToString(noticePNG(t))
	imageHTML := func(id, raw, alt string, width int) string {
		return fmt.Sprintf(`<img id="%s" alt="%s" src="data:image/png;base64,%s"><script>Object.defineProperty(document.getElementById('%s'),'currentSrc',{value:%q});Object.defineProperty(document.getElementById('%s'),'naturalWidth',{value:%d})</script>`, id, alt, data, id, raw, id, width)
	}
	for _, mode := range []string{"normal", "captcha", "wrong-address", "too-few"} {
		t.Run(mode, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				if !strings.Contains(r.UserAgent(), "Mobile") {
					t.Error("not mobile User-Agent")
				}
				if mode == "captcha" {
					fmt.Fprint(w, "보안문자를 입력하세요 CAPTCHA")
					return
				}
				switch r.URL.Path {
				case "/search":
					fmt.Fprint(w, `<a href="https://m.place.naver.com/place/123">가상식당</a>`)
				case "/home":
					if mode == "wrong-address" {
						fmt.Fprint(w, "가상식당 다른구 다른길99")
					} else {
						fmt.Fprint(w, "가상식당 가상광역시 예시구 가상로10")
					}
				case "/visitor", "/photo":
					fmt.Fprint(w, "가상식당")
					n := 8
					if mode == "too-few" {
						n = 2
					}
					for i := 0; i < n; i++ {
						host := "ldb-phinf.pstatic.net"
						if i%2 == 0 {
							host = "pup-review-phinf.pstatic.net"
						}
						fmt.Fprint(w, imageHTML(fmtID(int64(i)), fmt.Sprintf("https://%s/food%d.jpg?type=w200", host, i), "실제음식 가상사진", 800))
					}
					fmt.Fprint(w, imageHTML("avatar", "https://pup-review-phinf.pstatic.net/avatar.jpg", "프로필", 800))
					fmt.Fprint(w, imageHTML("tiny", "https://ldb-phinf.pstatic.net/tiny.jpg", "음식", 199))
				default:
					http.NotFound(w, r)
				}
			}))
			defer server.Close()
			opts := []chromedp.ExecAllocatorOption{chromedp.ExecPath(browser), chromedp.UserAgent(foodPhotoMobileAgent), chromedp.Flag("headless", true), chromedp.Flag("no-sandbox", true)}
			cfg := foodPlacePhotosConfig{SearchURL: server.URL + "/search", HomeURL: func(string) string { return server.URL + "/home" }, PhotoURL: func(string) string { return server.URL + "/photo" }, VisitorURL: func(string) string { return server.URL + "/visitor" }, Wait: 10 * time.Millisecond, Options: opts}
			result, e := collectNaverPlacePhotosBrowser(context.Background(), FoodRestaurantInfo{Name: "가상식당", RoadAddress: "가상광역시 예시구 가상로10"}, cfg)
			if mode == "captcha" || mode == "wrong-address" {
				if e == nil || len(result.Images) != 0 {
					t.Fatal("invalid place accepted")
				}
				return
			}
			if e != nil {
				t.Fatal(e)
			}
			expected := 8
			if mode == "too-few" {
				expected = 2
			}
			if len(result.Images) != expected || result.Images[0].Origin != "place-visitor" || !strings.Contains(result.Images[0].URL, "w1200") {
				t.Fatal(result)
			}
		})
	}
}
