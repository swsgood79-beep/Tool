package main

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/chromedp/chromedp"
)

const foodPhotoMobileAgent = "Mozilla/5.0 (Linux; Android 13; Pixel 7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Mobile Safari/537.36"

var foodPhotoPlacePath = regexp.MustCompile(`^/(?:restaurant|place)/([0-9]{1,24})(?:/|$)`)

func foodPhotoPlaceID(raw string) string {
	u, e := url.Parse(raw)
	if e != nil || u.Scheme != "https" || u.User != nil || u.Port() != "" || (u.Hostname() != "m.place.naver.com" && u.Hostname() != "place.naver.com") {
		return ""
	}
	m := foodPhotoPlacePath.FindStringSubmatch(u.Path)
	if len(m) != 2 {
		return ""
	}
	return m[1]
}
func foodPlacePhotoHost(raw string) bool {
	u, e := url.Parse(raw)
	if e != nil || !foodPublicURL(raw) {
		return false
	}
	switch strings.ToLower(u.Hostname()) {
	case "ldb-phinf.pstatic.net", "pup-review-phinf.pstatic.net", "search.pstatic.net":
		return true
	}
	return false
}
func foodPlaceHighPhoto(raw string) string {
	if !foodPlacePhotoHost(raw) {
		return ""
	}
	u, _ := url.Parse(raw)
	q := u.Query()
	if u.Hostname() == "search.pstatic.net" {
		if src := q.Get("src"); src != "" && foodPlacePhotoHost(src) {
			return foodPlaceHighPhoto(src)
		}
	}
	for _, bad := range []string{"profile", "avatar", "icon", "logo", "sprite", "favicon", "mapthumb", "marker", ".svg"} {
		if strings.Contains(strings.ToLower(u.Path), bad) {
			return ""
		}
	}
	// Known Naver resize parameters only; preserve other query values/signatures.
	if q.Get("type") != "" {
		q.Set("type", "w1200")
		u.RawQuery = q.Encode()
	}
	return u.String()
}
func foodPlacePhotoIdentity(text string, v FoodRestaurantInfo) bool {
	key := foodEvidenceKey(text)
	if v.Name == "" || !strings.Contains(key, foodEvidenceKey(v.Name)) {
		return false
	}
	for _, address := range []string{v.RoadAddress, v.Address} {
		if address == "" {
			continue
		}
		if strings.Contains(key, foodEvidenceKey(address)) {
			return true
		}
		parts := strings.Fields(address)
		if len(parts) >= 3 {
			district, street := parts[1], strings.Join(parts[2:], " ")
			if len([]rune(street)) >= 3 && strings.Contains(key, foodEvidenceKey(district)) && strings.Contains(key, foodEvidenceKey(street)) {
				return true
			}
		}
	}
	return false
}

type foodPlacePhotoPage struct {
	Text   string   `json:"text"`
	Links  []string `json:"links"`
	Images []struct {
		URL, Alt string
		Width    int
		Menu     bool
	} `json:"images"`
}

const foodPlacePhotoPageJS = `(()=>{const images=[];for(const img of document.querySelectorAll('img')){const raw=[img.currentSrc,img.getAttribute('data-src'),img.getAttribute('data-lazy-src'),img.src].find(u=>/^https:/.test(u||''));if(!raw)continue;const label=((img.alt||'')+' '+img.className).toLowerCase();if(/profile|avatar|icon|logo|sprite|favicon|로고|프로필|지도|아이콘/.test(label)||img.closest('[class*=avatar],[class*=profile],[class*=mapThumbnail],[class*=map_thumb]'))continue;images.push({URL:raw,Alt:img.alt||'',Width:img.naturalWidth||img.width||0,Menu:/메뉴판|가격표|menu\s*board|price\s*list/i.test((img.alt||'')+' '+(img.closest('a')?.getAttribute('aria-label')||''))||!!img.closest('[data-menu-board],[class*=menu_board],[class*=menuBoard]')||Array.from((img.closest('section,[role=tabpanel]')||img.parentElement)?.querySelectorAll('h2,h3,h4,[role=heading]')||[]).some(h=>/^(메뉴판|가격표)$/.test(h.textContent.trim()))})}return {text:(document.body?.innerText||'').slice(0,16000),links:Array.from(document.querySelectorAll('a[href]'),a=>a.href).slice(0,300),images:images.slice(0,150)}})()`

type FoodPlacePhotoResult struct {
	PlaceID, PlaceURL string
	Images            []FoodRestaurantImage
	MenuPhotos        []FoodRestaurantImage `json:"menu_photos,omitempty"`
}
type foodPlacePhotosConfig struct {
	SearchURL                     string
	HomeURL, PhotoURL, VisitorURL func(string) string
	MenuURL                       func(string) string
	Wait                          time.Duration
	Options                       []chromedp.ExecAllocatorOption
	AllowTestHosts                bool
}

func foodPhotoBrowserOptions() ([]chromedp.ExecAllocatorOption, error) {
	browser := foodFindBrowser()
	if browser == "" {
		return nil, errors.New("Chrome 또는 Edge가 없어 기존 사진 자료를 사용합니다")
	}
	options := []chromedp.ExecAllocatorOption{chromedp.ExecPath(browser), chromedp.Flag("headless", true), chromedp.UserAgent(foodPhotoMobileAgent), chromedp.WindowSize(430, 900), chromedp.Flag("lang", "ko-KR"), chromedp.Flag("accept-lang", "ko-KR,ko"), chromedp.Flag("disable-extensions", true)}
	if raw := os.Getenv("HTTPS_PROXY"); raw != "" {
		if u, e := url.Parse(raw); e == nil && u.User == nil && (u.Scheme == "http" || u.Scheme == "https") {
			options = append(options, chromedp.ProxyServer(raw))
		}
	}
	return options, nil
}
func collectNaverPlacePhotos(ctx context.Context, v FoodRestaurantInfo) (FoodPlacePhotoResult, error) {
	options, e := foodPhotoBrowserOptions()
	if e != nil {
		return FoodPlacePhotoResult{}, e
	}
	address := v.RoadAddress
	if address == "" {
		address = v.Address
	}
	cfg := foodPlacePhotosConfig{SearchURL: "https://m.search.naver.com/search.naver?" + url.Values{"query": {foodRegion(address) + " " + v.Name}}.Encode(), HomeURL: func(id string) string { return "https://m.place.naver.com/restaurant/" + id + "/home" }, VisitorURL: func(id string) string { return "https://m.place.naver.com/restaurant/" + id + "/review/visitor" }, PhotoURL: func(id string) string { return "https://m.place.naver.com/restaurant/" + id + "/photo" }, MenuURL: func(id string) string { return "https://m.place.naver.com/restaurant/" + id + "/menu/list" }, Wait: 2200 * time.Millisecond, Options: options}
	return collectNaverPlacePhotosBrowser(ctx, v, cfg)
}
func foodPhotoBrowser(parent context.Context, options []chromedp.ExecAllocatorOption) (context.Context, context.CancelFunc) {
	opts := append([]chromedp.ExecAllocatorOption{}, chromedp.DefaultExecAllocatorOptions[:]...)
	opts = append(opts, options...)
	allocator, cancelA := chromedp.NewExecAllocator(parent, opts...)
	browser, cancelB := chromedp.NewContext(allocator)
	return browser, func() { cancelB(); cancelA() }
}
func foodReadPhotoPage(ctx context.Context, raw string, wait time.Duration) (foodPlacePhotoPage, error) {
	var page foodPlacePhotoPage
	response, e := chromedp.Run(ctx, chromedp.NavigateResponse(raw))
	if e == nil && response != nil && response.Status >= 400 {
		e = fmt.Errorf("화면 HTTP %d", response.Status)
	}
	if e != nil {
		return page, e
	}
	if _, e = chromedp.Run(ctx, chromedp.Sleep(wait)); e != nil {
		return page, e
	}
	if _, e = chromedp.Run(ctx, chromedp.Evaluate[bool](`(()=>{window.scrollBy(0,600);return true})()`)); e != nil {
		return page, e
	}
	if _, e = chromedp.Run(ctx, chromedp.Sleep(wait/2)); e != nil {
		return page, e
	}
	page, e = chromedp.Run(ctx, chromedp.Evaluate[foodPlacePhotoPage](foodPlacePhotoPageJS))
	if e != nil {
		return page, e
	}
	if foodPlaceCaptcha(page.Text) {
		return page, errors.New("보안 확인 화면을 건너뛰고 기존 사진으로 대체합니다")
	}
	return page, nil
}
func placePageCandidates(p foodPlacePhotoPage, name, kind string) []FoodRestaurantImage {
	var images []FoodRestaurantImage
	seen := map[string]bool{}
	for _, i := range p.Images {
		raw := foodPlaceHighPhoto(i.URL)
		if kind == "blog-body" && raw == "" {
			raw = foodBlogHighPhoto(i.URL)
		}
		if raw == "" || seen[raw] || i.Width <= 200 && raw == i.URL {
			continue
		}
		seen[raw] = true
		origin := kind
		if kind != "blog-body" {
			if strings.Contains(raw, "pup-review-phinf.pstatic.net") {
				origin = "place-visitor"
			} else {
				origin = "place-owner"
			}
		}
		title := foodNaverText(i.Alt)
		if title == "" {
			title = name + " 관련 사진"
		}
		images = append(images, FoodRestaurantImage{URL: raw, Thumbnail: i.URL, Title: title, Origin: origin})
	}
	sort.SliceStable(images, func(i, j int) bool { return images[i].Origin == "place-visitor" && images[j].Origin != "place-visitor" })
	if len(images) > 10 {
		images = images[:10]
	}
	return images
}
func collectNaverPlacePhotosBrowser(parent context.Context, v FoodRestaurantInfo, cfg foodPlacePhotosConfig) (FoodPlacePhotoResult, error) {
	ctx, stop := context.WithTimeout(parent, 35*time.Second)
	defer stop()
	browser, cancel := foodPhotoBrowser(ctx, cfg.Options)
	defer cancel()
	if _, e := chromedp.Run(browser, chromedp.EmulateViewport(430, 900, chromedp.EmulateMobile)); e != nil {
		return FoodPlacePhotoResult{}, e
	}
	search, e := foodReadPhotoPage(browser, cfg.SearchURL, cfg.Wait)
	if e != nil {
		return FoodPlacePhotoResult{}, e
	}
	ids := []string{}
	seen := map[string]bool{}
	for _, raw := range append([]string{v.Link}, search.Links...) {
		id := foodPhotoPlaceID(raw)
		if id != "" && !seen[id] {
			ids = append(ids, id)
			seen[id] = true
		}
	}
	for i, id := range ids {
		if i >= 3 {
			break
		}
		home, e := foodReadPhotoPage(browser, cfg.HomeURL(id), cfg.Wait)
		if e != nil || !foodPlacePhotoIdentity(home.Text, v) {
			continue
		}
		result := FoodPlacePhotoResult{PlaceID: id, PlaceURL: "https://m.place.naver.com/restaurant/" + id + "/photo"}
		if cfg.MenuURL != nil {
			page, err := foodReadPhotoPage(browser, cfg.MenuURL(id), cfg.Wait)
			if err == nil {
				result.MenuPhotos = foodMenuPageCandidates(page, v.Name)
			}
		}
		for _, raw := range []string{cfg.VisitorURL(id), cfg.PhotoURL(id)} {
			page, e := foodReadPhotoPage(browser, raw, cfg.Wait)
			if e != nil {
				continue
			}
			result.Images = append(result.Images, placePageCandidates(page, v.Name, "place-owner")...)
			result.MenuPhotos = foodMergeMenuCandidates(result.MenuPhotos, foodMenuPageCandidates(page, v.Name))
			if len(result.MenuPhotos) == 0 && raw == cfg.PhotoURL(id) {
				clicked, _ := chromedp.Run(browser, chromedp.Evaluate[bool](`(()=>{const a=Array.from(document.querySelectorAll("a,button,[role=tab]")).find(e=>e.textContent.trim()==="메뉴판");if(!a)return false;a.click();return true})()`))
				if clicked {
					_, _ = chromedp.Run(browser, chromedp.Sleep(cfg.Wait))
					p, err := chromedp.Run(browser, chromedp.Evaluate[foodPlacePhotoPage](foodPlacePhotoPageJS))
					if err == nil && !foodPlaceCaptcha(p.Text) {
						for i := range p.Images {
							p.Images[i].Menu = true
						}
						result.MenuPhotos = foodMergeMenuCandidates(result.MenuPhotos, foodMenuPageCandidates(p, v.Name))
					}
				}
			}
		}
		unique := []FoodRestaurantImage{}
		seenPhotos := map[string]bool{}
		sort.SliceStable(result.Images, func(i, j int) bool {
			return result.Images[i].Origin == "place-visitor" && result.Images[j].Origin != "place-visitor"
		})
		for _, image := range result.Images {
			if !seenPhotos[image.URL] {
				unique = append(unique, image)
				seenPhotos[image.URL] = true
			}
			if len(unique) == 10 {
				break
			}
		}
		result.Images = unique
		if len(unique) > 0 || len(result.MenuPhotos) > 0 {
			return result, nil
		}
		return result, errors.New("플레이스 사진을 찾지 못했습니다")
	}
	return FoodPlacePhotoResult{}, errors.New("식당 이름·주소가 일치하는 플레이스를 확인하지 못했습니다")
}

var foodBlogIDPart = regexp.MustCompile(`^[A-Za-z0-9_-]{1,80}$`)

func foodMobileBlogURL(raw string) string {
	u, e := url.Parse(raw)
	if e != nil || u.Scheme != "https" || u.User != nil || u.Port() != "" || (u.Hostname() != "blog.naver.com" && u.Hostname() != "m.blog.naver.com") {
		return ""
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	id, post := "", ""
	if len(parts) == 2 {
		id, post = parts[0], parts[1]
	} else if u.Path == "/PostView.naver" {
		id, post = u.Query().Get("blogId"), u.Query().Get("logNo")
	}
	if !foodBlogIDPart.MatchString(id) || !regexp.MustCompile(`^[0-9]{1,24}$`).MatchString(post) {
		return ""
	}
	return "https://m.blog.naver.com/" + id + "/" + post
}
func collectRestaurantBlogPhotos(parent context.Context, evidence FoodRestaurantEvidence) ([]FoodRestaurantImage, error) {
	options, e := foodPhotoBrowserOptions()
	if e != nil {
		return nil, e
	}
	ctx, stop := context.WithTimeout(parent, 15*time.Second)
	defer stop()
	browser, cancel := foodPhotoBrowser(ctx, options)
	defer cancel()
	_, e = chromedp.Run(browser, chromedp.EmulateViewport(430, 900, chromedp.EmulateMobile))
	if e != nil {
		return nil, e
	}
	var images []FoodRestaurantImage
	attempts := 0
	for _, review := range evidence.Reviews {
		raw := foodMobileBlogURL(review.URL)
		if raw == "" {
			continue
		}
		attempts++
		if attempts > 2 {
			break
		}
		page, e := foodReadPhotoPage(browser, raw, 1500*time.Millisecond)
		if e != nil || !foodPlacePhotoIdentity(page.Text, evidence.Venue) {
			continue
		}
		images = append(images, placePageCandidates(page, evidence.Venue.Name, "blog-body")...)
		if len(images) >= 5 {
			break
		}
	}
	if len(images) == 0 {
		return nil, errors.New("식당 정보가 일치하는 블로그 본문 사진을 찾지 못했습니다")
	}
	return images, nil
}

func foodBlogHighPhoto(raw string) string {
	u, e := url.Parse(raw)
	if e != nil || !foodPublicURL(raw) {
		return ""
	}
	switch u.Hostname() {
	case "postfiles.pstatic.net", "blogfiles.pstatic.net", "mblogthumb-phinf.pstatic.net", "blogthumb.pstatic.net":
	default:
		return ""
	}
	lower := strings.ToLower(u.Path)
	for _, bad := range []string{"profile", "avatar", "logo", "icon", ".svg"} {
		if strings.Contains(lower, bad) {
			return ""
		}
	}
	q := u.Query()
	if q.Get("type") != "" {
		q.Set("type", "w1200")
		u.RawQuery = q.Encode()
	}
	return u.String()
}
