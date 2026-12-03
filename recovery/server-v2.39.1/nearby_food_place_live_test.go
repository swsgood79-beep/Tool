package main

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/chromedp/chromedp"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Explicit opt-in only: public real-restaurant photo collection, without API keys
// or paid Gemini calls. Live pictures/screenshots stay outside the public repo.
func TestPlacePhoto160Live(t *testing.T) {
	if os.Getenv("PLACE160_LIVE") != "1" {
		t.Skip("opt-in live Naver photo test requires approved host access")
	}
	out := "/workspace/work/live160"
	os.MkdirAll(out, 0700)
	record := map[string]any{"restaurant": "밀양순대돼지국밥", "area": "부산 해운대", "live_place_verified": false, "live_photo_render_verified": false, "gemini_called": false}
	defer func() {
		b, _ := json.MarshalIndent(record, "", "  ")
		os.WriteFile(filepath.Join(out, "result.json"), b, 0600)
	}()
	venue := FoodRestaurantInfo{Name: "밀양순대돼지국밥", RoadAddress: "부산광역시 해운대구 구남로 28"}
	options, e := foodPhotoBrowserOptions()
	if e != nil {
		record["error"] = e.Error()
		t.Fatal(e)
	}
	options = append(options, chromedp.Flag("no-sandbox", true)) // Cloud test only; never enabled in production.
	cfg := foodPlacePhotosConfig{SearchURL: "https://m.search.naver.com/search.naver?" + url.Values{"query": {"해운대 밀양순대돼지국밥"}}.Encode(), HomeURL: func(id string) string { return "https://m.place.naver.com/restaurant/" + id + "/home" }, VisitorURL: func(id string) string { return "https://m.place.naver.com/restaurant/" + id + "/review/visitor" }, PhotoURL: func(id string) string { return "https://m.place.naver.com/restaurant/" + id + "/photo" }, Wait: 2200 * time.Millisecond, Options: options}
	result, e := collectNaverPlacePhotosBrowser(context.Background(), venue, cfg)
	if e != nil {
		record["error"] = e.Error()
		t.Fatal(e)
	}
	record["candidate_count"] = len(result.Images)
	record["place_id"] = result.PlaceID
	record["live_place_verified"] = true
	a := fixture(t)
	a.state.OwnerName = "사진 연결 테스트"
	owner := adminCookie(a)
	ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
	defer cancel()
	media, photos := a.selectRestaurantPhotos(ctx, result.Images, nil)
	record["downloaded_count"] = len(photos)
	visitors := 0
	for _, m := range media {
		if m.Photo != nil && m.Origin == "place-visitor" {
			visitors++
		}
	}
	record["visitor_photo_count"] = visitors
	if len(photos) < 3 || visitors < 1 {
		record["error"] = "실제 방문자 사진1장·전체3장 이상을 확인하지 못했습니다"
		t.Fatal(record["error"])
	}
	evidence := FoodRestaurantEvidence{Venue: venue}
	content := restaurantSyntheticContent(evidence, media)
	content.Title = "플레이스 사진 연결 테스트 · " + venue.Name
	content.Intro = "실제 식당의 사진 연결을 확인하는 테스트입니다. 메뉴나 맛에 대한 글 생성은 실행하지 않았습니다. 사진의 수집과 표시만 확인합니다."
	content.Closing = "사진 연결 테스트입니다."
	content.Tips = nil
	for i := range content.Sections {
		markers := foodBlogMarker(i)
		if i == 3 {
			markers += "\n" + foodBlogMarker(4)
		}
		content.Sections[i].Heading = "플레이스 사진"
		content.Sections[i].Body = "수집된 식당 사진의 표시를 확인합니다.\n" + markers
	}
	a.state.FoodBlogDrafts = []FoodBlogDraft{{ID: "live-place", Revision: 1, Topic: venue.Name, Content: content}}
	server := httptest.NewServer(a)
	defer server.Close()
	script := `const{chromium}=require('playwright'),assert=require('assert/strict');(async()=>{const[origin,cookie,path]=process.argv.slice(1),b=await chromium.launch({executablePath:'/usr/bin/chromium',args:['--no-sandbox']});try{const c=await b.newContext({viewport:{width:1200,height:1600}});await c.addCookies([{...JSON.parse(cookie),url:origin}]);const p=await c.newPage();await p.goto(origin+'/nearby-food?blog=live-place');const imgs=p.locator('#food-blog-result img');assert(await imgs.count()>=3);for(const img of await imgs.all()){await img.scrollIntoViewIfNeeded();await img.evaluate(e=>e.decode());assert(await img.evaluate(e=>e.naturalWidth>=500))}await p.locator('#food-blog-result').screenshot({path});await c.close()}finally{await b.close()}})().catch(e=>{console.error(e);process.exit(1)})`
	cookie := string(jsonRaw(map[string]string{"name": owner.Name, "value": owner.Value}))
	cmd := exec.Command("node", "-e", script, server.URL, cookie, filepath.Join(out, "render.png"))
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if e := cmd.Run(); e != nil {
		record["error"] = strings.TrimSpace(fmt.Sprint(e))
		t.Fatal(e)
	}
	record["live_photo_render_verified"] = true
}
