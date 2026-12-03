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
	"testing"
	"time"
)

func TestMenu161Browser(t *testing.T) {
	if os.Getenv("MENU161_BROWSER") != "1" {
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
				case "/menu":
					for i := 0; i < 2; i++ {
						fmt.Fprint(w, imageHTML(fmt.Sprintf("menu%d", i), fmt.Sprintf("https://ldb-phinf.pstatic.net/menu%d.jpg?type=w200", i), "메뉴판 가격표", 1000))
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
			cfg := foodPlacePhotosConfig{MenuURL: func(string) string { return server.URL + "/menu" }, SearchURL: server.URL + "/search", HomeURL: func(string) string { return server.URL + "/home" }, PhotoURL: func(string) string { return server.URL + "/photo" }, VisitorURL: func(string) string { return server.URL + "/visitor" }, Wait: 10 * time.Millisecond, Options: opts}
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
			if len(result.MenuPhotos) != 2 {
				t.Fatal("missing separate menu boards", result)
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
