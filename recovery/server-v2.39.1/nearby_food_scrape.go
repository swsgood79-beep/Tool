package main

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/chromedp/chromedp"
)

const foodBrowserAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"

func foodFindBrowser() string {
	if runtime.GOOS == "windows" {
		for _, root := range []string{os.Getenv("ProgramFiles"), os.Getenv("ProgramFiles(x86)"), os.Getenv("LOCALAPPDATA")} {
			if root == "" {
				continue
			}
			for _, suffix := range []string{`Google/Chrome/Application/chrome.exe`, `Microsoft/Edge/Application/msedge.exe`} {
				path := filepath.Join(root, filepath.FromSlash(suffix))
				if st, e := os.Stat(path); e == nil && !st.IsDir() {
					return path
				}
			}
		}
	}
	for _, name := range []string{"google-chrome", "chromium", "chromium-browser", "chrome", "msedge"} {
		if path, e := exec.LookPath(name); e == nil {
			return path
		}
	}
	if runtime.GOOS == "darwin" {
		for _, path := range []string{"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome", "/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge"} {
			if _, e := os.Stat(path); e == nil {
				return path
			}
		}
	}
	return ""
}

var foodPlaceIDPath = regexp.MustCompile(`^/restaurant/([0-9]+)(?:/|$)`)

func foodPlaceID(raw string) string {
	u, e := url.Parse(raw)
	if e != nil || u.Scheme != "https" || u.User != nil || u.Port() != "" {
		return ""
	}
	if u.Hostname() != "m.place.naver.com" && u.Hostname() != "place.naver.com" {
		return ""
	}
	m := foodPlaceIDPath.FindStringSubmatch(u.Path)
	if len(m) != 2 || len(m[1]) > 24 {
		return ""
	}
	return m[1]
}
func foodPlacePhoto(raw string) bool {
	u, e := url.Parse(raw)
	if e != nil || !foodPublicURL(raw) {
		return false
	}
	host := strings.ToLower(u.Hostname())
	if host != "pstatic.net" && !strings.HasSuffix(host, ".pstatic.net") {
		return false
	}
	lower := strings.ToLower(u.Path)
	for _, bad := range []string{"logo", "icon", "sprite", "favicon", ".svg"} {
		if strings.Contains(lower, bad) {
			return false
		}
	}
	return true
}
func foodPlaceIdentity(text, name, address string) bool {
	key := foodEvidenceKey(text)
	return name != "" && address != "" && strings.Contains(key, foodEvidenceKey(name)) && strings.Contains(key, foodEvidenceKey(address))
}
func foodPlaceCaptcha(text string) bool {
	lower := strings.ToLower(text)
	for _, term := range []string{"captcha", "보안문자", "자동입력 방지", "자동 입력 방지", "비정상적인 접근"} {
		if strings.Contains(lower, term) {
			return true
		}
	}
	return false
}

type foodPlacePage struct {
	Text   string   `json:"text"`
	Links  []string `json:"links"`
	Photos []string `json:"photos"`
}

const foodPlacePageJS = `(()=>{const photos=[];for(const img of document.querySelectorAll('img[src]')){let u;try{u=new URL(img.currentSrc||img.src,location.href)}catch{continue}if(u.protocol!=='https:'||!(u.hostname==='pstatic.net'||u.hostname.endsWith('.pstatic.net')))continue;const label=(u.pathname+' '+(img.alt||'')+' '+img.className).toLowerCase();if(/logo|icon|sprite|favicon|\.svg|로고|아이콘/.test(label)||img.naturalWidth<120||img.naturalHeight<80)continue;if(!photos.includes(u.href))photos.push(u.href);if(photos.length===3)break}return{text:Array.from(document.body?.innerText||'').slice(0,4000).join(''),links:Array.from(document.querySelectorAll('a[href]'),a=>a.href),photos}})()`

type foodPlaceBrowserConfig struct {
	searchURL        string
	homeURL, menuURL func(string) string
	wait             time.Duration
	options          []chromedp.ExecAllocatorOption
}

// A fresh temporary browser profile is used; the user's open ERP/Chrome windows
// and logged-in browser profile are never automated or modified.
func scrapeNaverPlace(ctx context.Context, name, address string) (placeText string, photoURLs []string, placeURL string, err error) {
	browser := foodFindBrowser()
	if browser == "" {
		return "", nil, "", errors.New("Chrome 또는 Edge를 찾지 못했습니다")
	}
	region := foodRegion(address)
	config := foodPlaceBrowserConfig{
		searchURL: "https://m.search.naver.com/search.naver?" + url.Values{"query": {name + " " + region}}.Encode(),
		homeURL:   func(id string) string { return "https://m.place.naver.com/restaurant/" + id + "/home" },
		menuURL:   func(id string) string { return "https://m.place.naver.com/restaurant/" + id + "/menu/list" },
		wait:      2 * time.Second,
		options:   []chromedp.ExecAllocatorOption{chromedp.ExecPath(browser)},
	}
	return scrapeNaverPlaceBrowser(ctx, name, address, config)
}
func scrapeNaverPlaceBrowser(parent context.Context, name, address string, config foodPlaceBrowserConfig) (string, []string, string, error) {
	ctx, stop := context.WithTimeout(parent, 20*time.Second)
	defer stop()
	options := append([]chromedp.ExecAllocatorOption{}, chromedp.DefaultExecAllocatorOptions[:]...)
	options = append(options, chromedp.Flag("headless", true), chromedp.UserAgent(foodBrowserAgent), chromedp.Flag("lang", "ko-KR"), chromedp.Flag("accept-lang", "ko-KR,ko"), chromedp.WindowSize(430, 900), chromedp.Flag("disable-extensions", true))
	options = append(options, config.options...)
	allocator, cancelAllocator := chromedp.NewExecAllocator(ctx, options...)
	defer cancelAllocator()
	browser, cancelBrowser := chromedp.NewContext(allocator)
	defer cancelBrowser()
	if _, err := chromedp.Run(browser, chromedp.EmulateViewport(430, 900, chromedp.EmulateMobile)); err != nil {
		return "", nil, "", err
	}
	page := func(raw string) (foodPlacePage, error) {
		var p foodPlacePage
		response, err := chromedp.Run(browser, chromedp.NavigateResponse(raw))
		if err == nil && response != nil && response.Status >= 400 {
			err = fmt.Errorf("네이버 화면 HTTP %d", response.Status)
		}
		if err == nil {
			_, err = chromedp.Run(browser, chromedp.Sleep(config.wait))
		}
		if err == nil {
			p, err = chromedp.Run(browser, chromedp.Evaluate[foodPlacePage](foodPlacePageJS))
		}
		if err != nil {
			return p, err
		}
		if foodPlaceCaptcha(p.Text) {
			return p, errors.New("네이버 보안 확인 화면은 건너뜁니다")
		}
		return p, nil
	}
	search, e := page(config.searchURL)
	if e != nil {
		return "", nil, "", e
	}
	id := ""
	for _, link := range search.Links {
		if id = foodPlaceID(link); id != "" {
			break
		}
	}
	text, photos, source := search.Text, search.Photos, config.searchURL
	if id != "" {
		home, e := page(config.homeURL(id))
		if e != nil {
			return "", nil, "", e
		}
		// The first result may be an advertisement or another branch. Never merge it.
		if !foodPlaceIdentity(home.Text, name, address) {
			return "", nil, "", errors.New("플레이스 이름·주소가 일치하지 않아 API 자료를 유지합니다")
		}
		menu, e := page(config.menuURL(id))
		if e != nil {
			return "", nil, "", e
		}
		text, photos, source = home.Text+"\n\n메뉴·가격\n"+menu.Text, home.Photos, "https://m.place.naver.com/restaurant/"+id+"/home"
	} else if !foodPlaceIdentity(text, name, address) {
		return "", nil, "", errors.New("검색 화면의 식당 이름·주소를 확인하지 못했습니다")
	}
	var accepted []string
	seen := map[string]bool{}
	for _, photo := range photos {
		if foodPlacePhoto(photo) && !seen[photo] {
			accepted = append(accepted, photo)
			seen[photo] = true
			if len(accepted) == 3 {
				break
			}
		}
	}
	return text, accepted, source, nil
}

func enrichFoodPlaces(ctx context.Context, data *FoodResearch, scrape func(context.Context, string, string) (string, []string, string, error), pause time.Duration) {
	if scrape == nil {
		return
	}
	success := 0
	for i := range data.Venues {
		if i > 0 && pause > 0 {
			timer := time.NewTimer(pause)
			select {
			case <-ctx.Done():
				timer.Stop()
				return
			case <-timer.C:
			}
		}
		if ctx.Err() != nil {
			return
		}
		v := &data.Venues[i]
		text, photos, source, err := scrape(ctx, v.Name, v.Address)
		if err != nil || text == "" || !foodPlain(text, 8500) || !foodPlaceIdentity(text, v.Name, v.Address) || !foodSourceURL(source) {
			continue
		}
		v.PlaceText, v.PlaceURL = text, source
		index := len(data.Sources)
		title := "네이버 플레이스 · " + v.Name
		if foodPlaceID(source) == "" {
			title = "네이버 검색 화면 · " + v.Name
		}
		data.Sources = append(data.Sources, FoodSource{Title: title, URL: source})
		v.SourceIndices = append([]int{index}, v.SourceIndices...)
		var preferred []FoodImage
		for _, raw := range photos {
			if foodPlacePhoto(raw) {
				preferred = append(preferred, FoodImage{URL: raw, Title: "네이버 플레이스 사진"})
				v.PlacePhotos = append(v.PlacePhotos, raw)
				if len(preferred) == 3 {
					break
				}
			}
		}
		if len(preferred) > 0 {
			v.PhotoCandidates = append(preferred, v.PhotoCandidates...)
			v.PhotoURL = preferred[0].URL
		}
		success++
	}
	data.DataNote += fmt.Sprintf(" 플레이스 자동 확인 %d/%d곳 · 보안 확인/시간 초과/주소 불일치 시 API 자료 유지.", success, len(data.Venues))
}
