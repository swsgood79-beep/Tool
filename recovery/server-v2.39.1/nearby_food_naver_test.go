package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

const syntheticNaverID = "synthetic-naver-id"
const syntheticNaverSecret = "synthetic-naver-secret"

func foodNaverFakeClients(mode string, calls *[]string, queries *[]url.Values) (*http.Client, *http.Client) {
	naver := &http.Client{Transport: foodRoundTrip(func(r *http.Request) (*http.Response, error) {
		*calls = append(*calls, r.URL.Path)
		*queries = append(*queries, r.URL.Query())
		if r.URL.Host != "naverapihub.apigw.ntruss.com" || r.URL.Query().Get("format") != "json" || r.Header.Get("X-Naver-Client-Id") != "" || r.Header.Get("X-Naver-Client-Secret") != "" || r.Header.Get("X-NCP-APIGW-API-KEY-ID") != syntheticNaverID || r.Header.Get("X-NCP-APIGW-API-KEY") != syntheticNaverSecret || strings.Contains(r.URL.RawQuery, syntheticNaverSecret) || r.Header.Get("x-goog-api-key") != "" {
			return nil, fmt.Errorf("synthetic credential boundary failure")
		}
		var items []any
		switch r.URL.Path {
		case "/search/v1/local":
			if mode != "empty" {
				name := "가상 국수집"
				if strings.Contains(r.URL.Query().Get("query"), "가상 반점") {
					name = "가상 반점"
				}
				items = []any{map[string]string{"title": "<b>" + name + "</b> &amp; 식당", "roadAddress": "가상시 테스트동 식당로 100", "address": "가상시 테스트동 100", "category": "음식점&gt;한식", "link": "https://map.naver.com/p/entry/place/10001"}}
				if r.URL.Query().Get("display") == "5" {
					items = append(items, map[string]string{"title": "가상 반점", "address": "가상시 테스트동 200", "category": "음식점>중식", "link": "https://map.naver.com/p/entry/place/10002"})
				}
			}
			if mode == "full15" {
				for len(items) < 5 {
					items = append(items, map[string]string{"title": fmt.Sprintf("가상식당%d", len(items)), "address": "가상시 테스트동 100", "link": "https://map.naver.com/test"})
				}
			}
		case "/search/v1/blog":
			hoursQuery := strings.HasSuffix(r.URL.Query().Get("query"), `" 영업시간`)
			wantDisplay := "15"
			if hoursQuery {
				wantDisplay = "5"
			}
			if !strings.HasPrefix(r.URL.Query().Get("query"), `"`) || r.URL.Query().Get("display") != wantDisplay || (!hoursQuery && !strings.HasSuffix(r.URL.Query().Get("query"), `" 메뉴 가격`)) {
				return nil, fmt.Errorf("incorrect menu price search")
			}
			items = []any{map[string]string{"title": "<b>가상 메뉴 후기</b>", "description": "국수 8,000원 · 영업시간 11:00~20:00. 방문 정보는 가상 자료입니다.", "link": "https://blog.naver.com/synthetic/100"}}
			if mode == "full15" {
				blogCount := 15
				if hoursQuery {
					blogCount = 5
					items = nil
				}
				for len(items) < blogCount {
					items = append(items, map[string]string{"title": "가상 메뉴 후기", "description": fmt.Sprintf("원문후기%d 국수 8,000원", len(items)), "link": fmt.Sprintf("https://blog.naver.com/synthetic/%s/%d", wantDisplay, len(items))})
				}
			}
		case "/search/v1/image":
			items = []any{map[string]string{"title": "가상 음식사진", "link": "https://example.com/original.jpg", "thumbnail": "https://search.pstatic.net/synthetic-thumb.png"}}
		default:
			return nil, fmt.Errorf("unexpected endpoint")
		}
		if mode == "auth" {
			return &http.Response{StatusCode: 403, Body: io.NopCloser(strings.NewReader(syntheticNaverSecret)), Request: r}, nil
		}
		if mode == "malformed" {
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"items":`)), Request: r}, nil
		}
		if items == nil {
			items = []any{}
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(string(jsonRaw(map[string]any{"items": items})))), Request: r}, nil
	})}
	gemini := &http.Client{Transport: foodRoundTrip(func(r *http.Request) (*http.Response, error) {
		*calls = append(*calls, "gemini")
		var body map[string]any
		json.NewDecoder(r.Body).Decode(&body)
		if r.URL.String() != foodGeminiEndpoint || r.Header.Get("x-goog-api-key") != syntheticFoodKey || r.Header.Get("X-NCP-APIGW-API-KEY") != "" {
			return nil, fmt.Errorf("synthetic Gemini boundary failure")
		}
		if body["tools"] != nil {
			config, _ := body["generationConfig"].(map[string]any)
			if config["responseMimeType"] != nil || config["responseSchema"] != nil || string(jsonRaw(body["tools"])) != `[{"google_search":{}}]` {
				return nil, fmt.Errorf("wrong search payload")
			}
			raw := map[string]any{"candidates": []any{map[string]any{"finishReason": "STOP", "content": map[string]any{"parts": []any{map[string]string{"text": "보충 정보 없음"}}}}}}
			if mode == "browser" {
				count := 0
				for _, call := range *calls {
					if call == "/search/v1/image" {
						count++
					}
				}
				var text strings.Builder
				var chunks, supports []any
				for i := 0; i < count; i++ {
					name, address := "가상 국수집 & 식당", "가상시 테스트동 식당로 100"
					if i == 1 {
						name, address = "가상 반점", "가상시 테스트동 200"
					}
					if count == 1 && strings.Contains((*queries)[0].Get("query"), "가상 반점") {
						name = "가상 반점 & 식당"
					}
					snippet := name + " 국수 8,000원 영업시간 11:00~20:00"
					fmt.Fprintf(&text, "[식당ID=%d]\n%s %s\n%s\n", i, name, address, snippet)
					chunks = append(chunks, map[string]any{"web": map[string]string{"uri": fmt.Sprintf("https://example.com/grounded/%d", i), "title": "가상 Google 인용"}})
					supports = append(supports, map[string]any{"segment": map[string]string{"text": snippet}, "groundingChunkIndices": []int{i}})
				}
				raw = map[string]any{"candidates": []any{map[string]any{"finishReason": "STOP", "content": map[string]any{"parts": []any{map[string]string{"text": text.String()}}}, "groundingMetadata": map[string]any{"groundingChunks": chunks, "groundingSupports": supports}}}}
			}

			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(string(jsonRaw(raw)))), Request: r}, nil
		}
		config, _ := body["generationConfig"].(map[string]any)
		thinking, _ := config["thinkingConfig"].(map[string]any)
		if config["maxOutputTokens"] != float64(8192) || config["responseMimeType"] != "application/json" || thinking["thinkingLevel"] != "LOW" || config["responseSchema"] == nil {
			return nil, fmt.Errorf("incorrect single JSON configuration")
		}
		encoded := string(jsonRaw(body))
		if strings.Contains(encoded, syntheticNaverID) || strings.Contains(encoded, syntheticNaverSecret) || strings.Contains(encoded, "테스트산단로100") {
			return nil, fmt.Errorf("private configuration leaked to AI")
		}
		count := 0
		for _, c := range *calls {
			if c == "/search/v1/blog" {
				count++
			}
		}
		var venues []any
		for i := 0; i < count/2; i++ {
			photo := "https://example.com/original.jpg"
			if mode == "invented-photo" {
				photo = "https://example.com/not-a-candidate.jpg"
			}
			id := i
			if mode == "invented-id" {
				id = 999
			}
			venues = append(venues, map[string]any{"id": id, "summary": "네이버 자료를 바탕으로 정리한 가상 소개입니다.", "hours": "11:00~20:00", "photo_url": photo, "menus": []any{
				map[string]string{"name": "국수", "price": "8,000원", "evidence": "국수 8,000원"}, map[string]string{"name": "국수", "price": "99,000원", "evidence": "국수 99,000원"}, map[string]string{"name": "없는 메뉴", "price": "2,000원", "evidence": ""},
			}})
		}
		raw := map[string]any{"candidates": []any{map[string]any{"finishReason": "STOP", "content": map[string]any{"parts": []any{map[string]string{"text": string(jsonRaw(map[string]any{"venues": venues}))}}}}}, "usageMetadata": map[string]int{"promptTokenCount": 100, "candidatesTokenCount": 50, "thoughtsTokenCount": 10}}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(string(jsonRaw(raw)))), Request: r}, nil
	})}
	return naver, gemini
}
func TestFoodNaverSingleAIQuerySelectionAndEvidence(t *testing.T) {
	for _, mode := range []string{"normal", "target", "empty", "auth", "malformed", "invented-id", "invented-photo"} {
		t.Run(mode, func(t *testing.T) {
			a := fixture(t)
			owner := adminCookie(a)
			call(a, "POST", "/nearby-food/settings", foodTestSettings(a, "0"), owner)
			cfg := foodSettings(&a.state)
			cfg.Criteria = "한식"
			if mode == "target" {
				cfg.TargetNames = "가상 국수집, 가상 반점"
			}
			var calls []string
			var queries []url.Values
			n, g := foodNaverFakeClients(mode, &calls, &queries)
			result, e := researchNaverFoodWithClients(context.Background(), syntheticFoodKey, cfg, n, g)
			if mode == "empty" || mode == "auth" || mode == "malformed" || mode == "invented-id" {
				if e == nil || strings.Contains(e.Error(), syntheticNaverSecret) {
					t.Fatal("invalid result accepted or secret leaked", e)
				}
				if mode != "invented-id" && strings.Contains(strings.Join(calls, ","), "gemini") {
					t.Fatal("AI called without source data")
				}
				return
			}
			if e != nil || len(result.Venues) != 2 {
				t.Fatal(e, result)
			}
			ai := 0
			local := 0
			for _, c := range calls {
				if c == "gemini" {
					ai++
				}
				if c == "/search/v1/local" {
					local++
				}
			}
			if ai != 2 || local != 1 && mode != "target" || local != 2 && mode == "target" {
				t.Fatal("wrong API call count", calls)
			}
			if queries[0].Get("sort") != "comment" || !strings.Contains(queries[0].Get("query"), "가상시 테스트동") {
				t.Fatal("region/comment missing", queries)
			}
			if mode == "target" && queries[0].Get("display") != "1" || mode != "target" && queries[0].Get("display") != "5" {
				t.Fatal("wrong local display count")
			}
			for _, v := range result.Venues {
				if strings.Contains(v.Name, "<b>") || strings.Contains(v.Name, "&amp;") || v.NaverLink == "" || len(v.Blogs) != 1 || len(v.PhotoCandidates) != 1 || len(v.Menus) != 2 || v.Menus[0].Price != "8,000원" || v.Menus[1].Price != "가격 확인 필요" || v.Hours != "11:00~20:00" {
					t.Fatal("source/evidence processing wrong", v)
				}
				if mode == "invented-photo" && v.PhotoURL != "https://example.com/original.jpg" {
					t.Fatal("invented image accepted")
				}
			}
		})
	}
}
func TestFoodNaverCredentialsPersistenceDeleteAndOldJSON(t *testing.T) {
	a := fixture(t)
	owner := adminCookie(a)
	values := foodTestSettings(a, "0")
	call(a, "POST", "/nearby-food/settings", values, owner)
	fresh, e := newApp(a.dir)
	if e != nil {
		t.Fatal(e)
	}
	id, e1 := unprotect(fresh.state.Food.NaverClientIDCipher)
	secret, e2 := unprotect(fresh.state.Food.NaverClientSecretCipher)
	if e1 != nil || e2 != nil || string(id) != syntheticNaverID || string(secret) != syntheticNaverSecret {
		t.Fatal("naver keys not saved")
	}
	page := call(a, "GET", "/nearby-food", nil, owner).Body.String()
	if strings.Contains(page, syntheticNaverID) || strings.Contains(page, syntheticNaverSecret) || strings.Contains(page, syntheticFoodKey) {
		t.Fatal("keys echoed")
	}
	values.Set("revision", "1")
	values.Set("naver_client_id", "")
	values.Set("naver_client_secret", "")
	values.Set("api_key", "")
	call(a, "POST", "/nearby-food/settings", values, owner)
	if len(a.state.Food.NaverClientIDCipher) == 0 || len(a.state.Food.NaverClientSecretCipher) == 0 {
		t.Fatal("blank fields erased saved keys")
	}
	values.Set("revision", "2")
	values.Set("remove_naver_keys", "1")
	call(a, "POST", "/nearby-food/settings", values, owner)
	if len(a.state.Food.NaverClientIDCipher) != 0 || len(a.state.Food.NaverClientSecretCipher) != 0 || len(a.state.Food.KeyCipher) == 0 {
		t.Fatal("independent removal failed")
	}
	var old State
	raw := `{"Food":{"Address":"가상시 테스트동","PlaceKeyCipher":"b2xk","OldProvider":"ignored"},"FoodDrafts":[{"ID":"old","SearchEntry":"old markup","Venues":[{"name":"기존 식당","address":"기존 주소","place":{"id":"old"}}]}]}`
	if json.Unmarshal([]byte(raw), &old) != nil || old.FoodDrafts[0].Venues[0].Name != "기존 식당" {
		t.Fatal("old saved file incompatible")
	}
	saved := string(jsonRaw(old))
	if strings.Contains(saved, "PlaceKeyCipher") || strings.Contains(saved, "SearchEntry") {
		t.Fatal("retired fields still serialized")
	}
}
func TestFoodNaverAutomaticPhotoFallbackAndIdentity(t *testing.T) {
	a := fixture(t)
	owner := adminCookie(a)
	call(a, "POST", "/nearby-food/settings", foodTestSettings(a, "0"), owner)
	var calls []string
	var queries []url.Values
	n, g := foodNaverFakeClients("normal", &calls, &queries)
	a.foodResearch = func(ctx context.Context, key string, c FoodSettings) (FoodResearch, error) {
		return researchNaverFoodWithClients(ctx, key, c, n, g)
	}
	w := call(a, "POST", "/nearby-food/analyse", url.Values{"csrf": {"admin-csrf"}, "revision": {"1"}, "criteria": {"국밥"}, "target_names": {"가상 국수집"}}, owner)
	if w.Code != 200 || len(a.state.Community) != 0 {
		t.Fatal(w.Code, w.Body.String())
	}
	d := a.state.FoodDrafts[0]
	var images []string
	a.foodImageFetch = func(_ context.Context, u string) ([]byte, string, error) {
		images = append(images, u)
		if len(images) == 1 {
			return nil, "", fmt.Errorf("synthetic original403")
		}
		return noticePNG(t), "image/png", nil
	}
	p := url.Values{"csrf": {"admin-csrf"}, "draft": {d.ID}, "selected": {"0"}, "url": {d.Venues[0].PhotoURL}, "auto": {"1"}}
	w = call(a, "POST", "/nearby-food/photo", p, owner)
	if w.Code != 200 || len(images) != 2 || images[1] != d.Venues[0].PhotoThumbnail {
		t.Fatal("thumbnail fallback failed", w.Code, images)
	}
	p.Set("url", "https://example.com/unlisted.jpg")
	if call(a, "POST", "/nearby-food/photo", p, owner).Code != 400 {
		t.Fatal("unlisted auto image allowed")
	}
	changed := d.Venues[0]
	changed.Name = "다른 식당"
	pub := url.Values{"csrf": {"admin-csrf"}, "draft": {d.ID}, "selected": {"0"}, "revision": {"1"}, "title": {"가상 글"}, "confirm": {"1"}, "venue": {string(jsonRaw(changed))}}
	if call(a, "POST", "/nearby-food/publish", pub, owner).Code != 409 {
		t.Fatal("provider identity can be forged")
	}
}
func TestFoodImageNaverHeaders(t *testing.T) {
	client := &http.Client{Transport: foodRoundTrip(func(r *http.Request) (*http.Response, error) {
		if !strings.Contains(r.Header.Get("User-Agent"), "Mozilla") || r.Header.Get("Referer") != "https://search.naver.com/" {
			return nil, fmt.Errorf("missing photo headers")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(string(noticePNG(t)))), Request: r}, nil
	})}
	if _, _, e := fetchFoodImageWithClient(context.Background(), "https://example.com/test.png", client, 0); e != nil {
		t.Fatal(e)
	}
}

func TestFoodNaverHubFailureDetailsBoundedAndCredentialsHidden(t *testing.T) {
	for _, status := range []int{400, 401, 403, 404, 429, 500} {
		t.Run(fmt.Sprint(status), func(t *testing.T) {
			body := `{"error":{"message":"synthetic HUB permission error"}} ` + syntheticNaverID + " " + syntheticNaverSecret + " " + strings.Repeat("x", 400) + "MUST_NOT_READ"
			client := &http.Client{Transport: foodRoundTrip(func(r *http.Request) (*http.Response, error) {
				if r.URL.String() != "https://naverapihub.apigw.ntruss.com/search/v1/local?format=json&query=test" {
					t.Fatalf("unexpected HUB URL: %s", r.URL)
				}
				return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
			})}
			params := url.Values{"query": {"test"}}
			var out any
			err := foodNaverRequest(context.Background(), client, syntheticNaverID, syntheticNaverSecret, "local", params, &out)
			if err == nil {
				t.Fatal("failure accepted")
			}
			message := err.Error()
			wantDetail := body[:300]
			for _, credential := range []string{syntheticNaverID, syntheticNaverSecret} {
				wantDetail = strings.ReplaceAll(wantDetail, credential, "[API 키 숨김]")
			}
			if !strings.HasSuffix(message, ": "+wantDetail+")") {
				t.Fatal("response body must be limited to exactly300bytes before masking")
			}
			for _, value := range []string{fmt.Sprintf("HTTP %d:", status), "synthetic HUB permission error", "[API 키 숨김]"} {
				if !strings.Contains(message, value) {
					t.Fatalf("missing diagnostic: %s", message)
				}
			}
			for _, value := range []string{syntheticNaverID, syntheticNaverSecret, "MUST_NOT_READ"} {
				if strings.Contains(message, value) {
					t.Fatal("credential or oversized body exposed")
				}
			}
			if params.Get("format") != "" {
				t.Fatal("caller query changed")
			}
		})
	}
}

func TestFoodRadiusScopeAndExplicitCriteria(t *testing.T) {
	address := "가상도 예시군 샘플읍 도로명100"
	for _, tc := range []struct {
		radius float64
		want   string
	}{{0.5, "예시군 샘플읍"}, {3, "예시군 샘플읍"}, {3.5, "예시군"}, {10, "예시군"}, {10.5, "가상도 예시군"}, {20, "가상도 예시군"}} {
		if got := foodSearchRegion(address, tc.radius); got != tc.want {
			t.Fatalf("%v got %q want %q", tc.radius, got, tc.want)
		}
	}
	for _, tc := range []struct {
		criteria string
		override bool
	}{{"정관 국밥", true}, {"일광 한식", true}, {"해운대 중식", true}, {"다른동 맛집", true}, {"점심 국밥", false}, {"주차 가능 한식", false}} {
		if got := foodCriteriaHasLocation(tc.criteria, address); got != tc.override {
			t.Fatalf("location recognition: %s", tc.criteria)
		}
		a := fixture(t)
		owner := adminCookie(a)
		call(a, "POST", "/nearby-food/settings", foodTestSettings(a, "0"), owner)
		cfg := foodSettings(&a.state)
		cfg.Address = address
		cfg.Criteria = tc.criteria
		cfg.RadiusKM = 5
		var calls []string
		var queries []url.Values
		n, g := foodNaverFakeClients("normal", &calls, &queries)
		if _, err := researchNaverFoodWithClients(context.Background(), syntheticFoodKey, cfg, n, g); err != nil {
			t.Fatal(err)
		}
		want := "예시군 " + tc.criteria
		if tc.override {
			want = tc.criteria
		}
		if queries[0].Get("query") != want {
			t.Fatalf("query %q want %q", queries[0].Get("query"), want)
		}
	}
}
func TestFoodFifteenBlogsAllCandidatesAndRadiusSaved(t *testing.T) {
	a := fixture(t)
	owner := adminCookie(a)
	form := foodTestSettings(a, "0")
	form.Set("radius", "12")
	form.Set("candidates", "5")
	if w := call(a, "POST", "/nearby-food/settings", form, owner); w.Code != 200 {
		t.Fatal(w.Body.String())
	}
	if foodSettings(&a.state).RadiusKM != 12 {
		t.Fatal("radius not saved")
	}
	a.foodResearch = func(ctx context.Context, key string, cfg FoodSettings) (FoodResearch, error) {
		var calls []string
		var queries []url.Values
		n, g := foodNaverFakeClients("full15", &calls, &queries)
		return researchNaverFoodWithClients(ctx, key, cfg, n, g)
	}
	w := call(a, "POST", "/nearby-food/analyse", url.Values{"csrf": {"admin-csrf"}, "revision": {"1"}}, owner)
	if w.Code != 200 {
		t.Fatal(w.Body.String())
	}
	if len(a.state.FoodDrafts) != 1 || len(a.state.FoodDrafts[0].Sources) != 105 || len(a.state.FoodDrafts[0].Venues[4].Blogs) != 20 {
		t.Fatal("all100 blog results must survive saving")
	}
	for _, v := range []string{"NaN", "Inf", "0", "21"} {
		form.Set("revision", "1")
		form.Set("radius", v)
		if w := call(a, "POST", "/nearby-food/settings", form, owner); w.Code != 400 {
			t.Fatalf("invalid radius %s accepted: %d", v, w.Code)
		}
	}
}
