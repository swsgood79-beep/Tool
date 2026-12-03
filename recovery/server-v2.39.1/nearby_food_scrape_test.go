package main

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
)

func TestFoodPlaceLinkPhotoAndIdentityBoundaries(t *testing.T) {
	for _, raw := range []string{"https://m.place.naver.com/restaurant/123/home", "https://place.naver.com/restaurant/123/menu/list"} {
		if foodPlaceID(raw) != "123" {
			t.Fatal(raw)
		}
	}
	for _, raw := range []string{"http://m.place.naver.com/restaurant/123/home", "https://m.place.naver.com.evil.test/restaurant/123/home", "https://user:secret@m.place.naver.com/restaurant/123/home", "https://m.place.naver.com/restaurant/abc/home"} {
		if foodPlaceID(raw) != "" {
			t.Fatal("unsafe place URL", raw)
		}
	}
	if !foodPlacePhoto("https://search.pstatic.net/food.jpg") {
		t.Fatal("public photo rejected")
	}
	for _, raw := range []string{"https://search.pstatic.net/icon.png", "https://evilpstatic.net/food.jpg", "https://pstatic.net.evil.test/food.jpg", "http://search.pstatic.net/food.jpg"} {
		if foodPlacePhoto(raw) {
			t.Fatal("bad image", raw)
		}
	}
	data := foodTestResearch()
	data.Venues[0].PhotoCandidates = []FoodImage{{URL: "https://example.com/api.jpg"}}
	data.Venues[0].PhotoURL = "https://example.com/api.jpg"
	enrichFoodPlaces(context.Background(), &data, func(context.Context, string, string) (string, []string, string, error) {
		return "가상 국수집 가상시 식당로100 국수 9,000원 09:00~21:00", []string{"https://search.pstatic.net/place-food.jpg"}, "https://m.place.naver.com/restaurant/123/home", nil
	}, 0)
	v := data.Venues[0]
	if v.PlaceText == "" || v.PhotoURL != "https://search.pstatic.net/place-food.jpg" || foodSources(FoodDraft{Sources: data.Sources}, v)[0].Title != "네이버 플레이스 · 가상 국수집" || !foodMenuEvidence(v, "국수", "9,000원", "국수 9,000원") {
		t.Fatal("place priority/evidence missing", v)
	}
	before := v.PlaceText
	enrichFoodPlaces(context.Background(), &data, func(context.Context, string, string) (string, []string, string, error) {
		return "", nil, "", errors.New("synthetic CAPTCHA")
	}, 0)
	if data.Venues[0].PlaceText != before {
		t.Fatal("failed scrape deleted existing data")
	}
}
func TestFoodPlacePreferredPhotoSurvivesJSONChoice(t *testing.T) {
	a := fixture(t)
	owner := adminCookie(a)
	call(a, "POST", "/nearby-food/settings", foodTestSettings(a, "0"), owner)
	cfg := foodSettings(&a.state)
	cfg.Candidates = 1
	var calls []string
	var queries []url.Values
	n, g := foodNaverFakeClients("normal", &calls, &queries)
	scrape := func(ctx context.Context, name, address string) (string, []string, string, error) {
		return name + " " + address + " 국수 8,000원 영업시간 11:00~20:00", []string{"https://search.pstatic.net/place-food.jpg"}, "https://m.place.naver.com/restaurant/123/home", nil
	}
	result, e := researchNaverFoodWithScrape(context.Background(), syntheticFoodKey, cfg, n, g, scrape, 0)
	if e != nil || len(result.Venues) != 1 || result.Venues[0].PhotoURL != "https://search.pstatic.net/place-food.jpg" {
		t.Fatal("JSON overrode preferred place photo", e)
	}
}

func TestFood154ScrapeChromiumLocalFixtures(t *testing.T) {
	if os.Getenv("ALPHA154_SCRAPE") != "1" {
		t.Skip("optional real Chromium on local synthetic pages")
	}
	browser := foodFindBrowser()
	if browser == "" {
		t.Fatal("fixture Chromium unavailable")
	}
	image := base64.StdEncoding.EncodeToString(noticePNG(t))
	photoHTML := `<img id="food" src="data:image/png;base64,` + image + `"><script>Object.defineProperty(document.getElementById('food'),'currentSrc',{value:'https://search.pstatic.net/synthetic-food.jpg'});Object.defineProperty(document.getElementById('food'),'naturalWidth',{value:240});Object.defineProperty(document.getElementById('food'),'naturalHeight',{value:160});</script>`
	for _, mode := range []string{"place", "search-only", "captcha", "wrong-address", "menu-error", "timeout"} {
		t.Run(mode, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				if mode == "menu-error" && r.URL.Path == "/menu" {
					http.Error(w, "synthetic menu error", 500)
					return
				}
				fmt.Fprint(w, `<meta name="viewport" content="width=device-width,initial-scale=1">`)
				if !strings.Contains(r.UserAgent(), "Windows NT 10.0") {
					t.Error("browser User-Agent missing")
				}
				if mode == "captcha" {
					fmt.Fprint(w, "<body>보안문자를 입력하세요</body>")
					return
				}
				switch r.URL.Path {
				case "/search":
					if mode == "search-only" {
						fmt.Fprint(w, "<body>가상국수 가상시 예시동 100 영업시간11:00~20:00"+photoHTML+`<p id="metrics"></p><script>document.getElementById("metrics").textContent="viewport="+innerWidth+"x"+innerHeight+" language="+navigator.language</script></body>`)
					} else {
						fmt.Fprint(w, `<a href="https://m.place.naver.com/restaurant/123/home">가상국수</a>`)
					}
				case "/home":
					address := "가상시 예시동 100"
					if mode == "wrong-address" {
						address = "다른시 잘못된동 999"
					}
					fmt.Fprint(w, "<body>가상국수 "+address+" 영업시간11:00~20:00"+photoHTML+`<p id="metrics"></p><script>document.getElementById("metrics").textContent="viewport="+innerWidth+"x"+innerHeight+" language="+navigator.language</script></body>`)
				case "/menu":
					fmt.Fprint(w, "<body>국수 7,000원 정식 9,000원</body>")
				default:
					http.NotFound(w, r)
				}
			}))
			defer server.Close()
			cfg := foodPlaceBrowserConfig{searchURL: server.URL + "/search", homeURL: func(string) string { return server.URL + "/home" }, menuURL: func(string) string { return server.URL + "/menu" }, wait: 10 * time.Millisecond, options: []chromedp.ExecAllocatorOption{chromedp.ExecPath(browser), chromedp.Flag("no-sandbox", true)}}
			ctx := context.Background()
			if mode == "timeout" {
				var cancel context.CancelFunc
				ctx, cancel = context.WithTimeout(ctx, 20*time.Millisecond)
				defer cancel()
			}
			text, photos, source, e := scrapeNaverPlaceBrowser(ctx, "가상국수", "가상시 예시동 100", cfg)
			if mode == "captcha" || mode == "wrong-address" || mode == "menu-error" || mode == "timeout" {
				if e == nil || text != "" || len(photos) > 0 || source != "" {
					t.Fatal("blocked/mismatched source accepted")
				}
				return
			}
			if e != nil || len(photos) != 1 || !strings.Contains(text, "영업시간") || !strings.Contains(text, "viewport=430x900") || !strings.Contains(text, "language=ko-KR") {
				t.Fatal("browser extraction", e, text, photos)
			}
			if mode == "place" && (!strings.Contains(text, "정식 9,000원") || source != "https://m.place.naver.com/restaurant/123/home") {
				t.Fatal("home/menu/source missing", text, source)
			}
			if mode == "search-only" && source != cfg.searchURL {
				t.Fatal("fallback source missing")
			}
		})
	}
}
