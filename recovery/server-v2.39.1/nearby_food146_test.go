package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

const foodTestPlaceKey = "synthetic-kakao-rest-key-for-tests"

func food146Settings(a *App, rev string) url.Values {
	v := foodTestSettings(a, rev)
	v.Set("place_api_key", foodTestPlaceKey)
	return v
}
func food146PlaceFixture() map[string]any {
	return map[string]any{"meta": map[string]any{"total_count": 5, "is_end": false}, "documents": []any{
		map[string]any{"id": "10001", "place_name": "가상 실제자료 식당A", "road_address_name": "가상시 식당로 100", "category_group_code": "FD6", "category_name": "음식점 > 한식", "x": "127.001", "y": "37.001", "place_url": "http://place.map.kakao.com/10001"},
		map[string]any{"id": "10002", "place_name": "가상 실제자료 식당B", "address_name": "가상시 식당동 200", "category_group_code": "FD6", "category_name": "음식점 > 중식", "x": "127.002", "y": "37.002", "place_url": "http://place.map.kakao.com/10002"},
		map[string]any{"id": "10001", "place_name": "가상 중복", "road_address_name": "가상", "category_group_code": "FD6", "x": "127.001", "y": "37.001", "place_url": "http://place.map.kakao.com/10001"},
		map[string]any{"id": "10003", "place_name": "범위밖", "road_address_name": "가상", "category_group_code": "FD6", "x": "129", "y": "39", "place_url": "http://place.map.kakao.com/10003"},
		map[string]any{"id": "10004", "place_name": "카테고리오류", "road_address_name": "가상", "category_group_code": "CE7", "x": "127.001", "y": "37.001", "place_url": "http://place.map.kakao.com/10004"},
	}}
}
func food146Clients(t *testing.T, mode string, calls *[]string) (*http.Client, *http.Client) {
	t.Helper()
	place := &http.Client{Transport: foodRoundTrip(func(r *http.Request) (*http.Response, error) {
		*calls = append(*calls, r.URL.Path)
		if r.Header.Get("Authorization") != "KakaoAK "+foodTestPlaceKey || r.Header.Get("x-goog-api-key") != "" || r.URL.Host != "dapi.kakao.com" || strings.Contains(r.URL.RawQuery, foodTestPlaceKey) {
			t.Fatal("place credentials escaped header boundary")
		}
		status := 200
		var data any
		if strings.HasSuffix(r.URL.Path, "address.json") {
			data = map[string]any{"meta": map[string]int{"total_count": 1}, "documents": []any{map[string]string{"x": "127", "y": "37"}}}
			if mode == "ambiguous" {
				data = map[string]any{"meta": map[string]int{"total_count": 2}, "documents": []any{}}
			}
		} else {
			if r.URL.Query().Get("category_group_code") != "FD6" || (r.URL.Query().Get("radius") != "1500" && !(mode == "browser" && r.URL.Query().Get("radius") == "3000")) || r.URL.Query().Get("sort") != "distance" {
				t.Fatal("search not bounded by actual center/radius")
			}
			data = food146PlaceFixture()
			if mode == "empty" {
				data = map[string]any{"meta": map[string]any{"total_count": 0, "is_end": true}, "documents": []any{}}
			}
			if mode == "partial" {
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"meta":`)), Request: r}, nil
			}
		}
		if mode == "auth" {
			status = 403
			data = map[string]string{"secret": foodTestPlaceKey}
		}
		return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(string(jsonRaw(data)))), Request: r}, nil
	})}
	gemini := &http.Client{Transport: foodRoundTrip(func(r *http.Request) (*http.Response, error) {
		*calls = append(*calls, "gemini")
		if r.URL.String() != foodGeminiEndpoint || !strings.Contains(r.URL.Path, "gemini-3.5-flash-lite") || r.Header.Get("x-goog-api-key") != syntheticFoodKey || r.Header.Get("Authorization") != "" {
			t.Fatal("wrong model/credential boundary")
		}
		body, _ := io.ReadAll(r.Body)
		if strings.Contains(string(body), "google_search") || strings.Contains(string(body), "가상시 테스트산단로100") || strings.Contains(string(body), foodTestPlaceKey) || strings.Contains(string(body), syntheticFoodKey) {
			t.Fatal("search tool or private config sent to Gemini")
		}
		intros := []map[string]any{{"id": "10001", "intro": "확인한 장소 자료를 정리한 가상 한식 식당 소개입니다.", "menus": []any{map[string]string{"name": "가짜메뉴", "price": "1원"}}, "photo_url": "https://example.com/fake.jpg"}, {"id": "10002", "intro": "확인한 가상 중식 식당 자료입니다."}}
		if mode == "invented" {
			intros[1]["id"] = "99999"
		}
		if mode == "duplicate" {
			intros[1]["id"] = "10001"
		}
		text := string(jsonRaw(map[string]any{"introductions": intros}))
		raw := map[string]any{"candidates": []any{map[string]any{"finishReason": "STOP", "content": map[string]any{"parts": []any{map[string]any{"text": text}}}}}, "usageMetadata": map[string]int{"promptTokenCount": 100, "candidatesTokenCount": 50}}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(string(jsonRaw(raw)))), Request: r}, nil
	})}
	return place, gemini
}
func TestFood146ActualPlacesThenAIAndBoundaries(t *testing.T) {
	for _, mode := range []string{"success", "ambiguous", "empty", "auth", "partial", "invented", "duplicate"} {
		t.Run(mode, func(t *testing.T) {
			a := fixture(t)
			owner := adminCookie(a)
			w := call(a, "POST", "/nearby-food/settings", food146Settings(a, "0"), owner)
			if w.Code != 200 {
				t.Fatal(w.Code, w.Body.String())
			}
			var calls []string
			p, g := food146Clients(t, mode, &calls)
			result, e := researchFoodPlacesWithClients(context.Background(), syntheticFoodKey, foodSettings(&a.state), p, g)
			if mode != "success" {
				if e == nil || strings.Contains(e.Error(), foodTestPlaceKey) {
					t.Fatal("bad data accepted or key leaked", e)
				}
				if mode != "invented" && mode != "duplicate" && strings.Contains(strings.Join(calls, ","), "gemini") {
					t.Fatal("paid AI called before validated data", calls)
				}
				return
			}
			if len(calls) != 3 || calls[2] != "gemini" || len(result.Venues) != 2 || len(result.Sources) != 2 || result.Model != "gemini-3.5-flash-lite" || !strings.Contains(result.DataNote, "전체 목록은 아닙니다") {
				t.Fatal("pipeline mismatch", calls, result)
			}
			for i, v := range result.Venues {
				if !foodPlaceValid(v.Place) || len(v.Menus) != 0 || v.PhotoURL != "" || v.SourceIndices[0] != i || v.Place.DistanceM > 1500 || v.Name == "가상 중복" {
					t.Fatal("AI invented identity/menu/photo or outside radius", v)
				}
			}
			if !strings.Contains(foodMapURL(result.Venues[0]), "37.0010000%2C127.0010000") || foodMapLink(result.Venues[0]) != "https://place.map.kakao.com/10001" {
				t.Fatal("map ignored actual coordinates")
			}
		})
	}
}
func TestFood146KeysPreservedAndVerifiedIdentityOnPublish(t *testing.T) {
	a := fixture(t)
	owner := adminCookie(a)
	if w := call(a, "POST", "/nearby-food/analyse", url.Values{"csrf": {"admin-csrf"}}, owner); w.Code != 400 || a.state.Food != nil {
		t.Fatal("missing place key consumed attempt", w.Code)
	}
	if w := call(a, "POST", "/nearby-food/settings", food146Settings(a, "0"), owner); w.Code != 200 {
		t.Fatal(w.Code)
	}
	fresh, err := newApp(a.dir)
	if err != nil {
		t.Fatal(err)
	}
	restored, err := unprotect(fresh.state.Food.PlaceKeyCipher)
	if err != nil || string(restored) != foodTestPlaceKey {
		t.Fatal("place key not preserved after restart", err)
	}
	saved := foodSettings(&a.state)
	v := food146Settings(a, "1")
	v.Set("api_key", "")
	v.Set("place_api_key", "")
	call(a, "POST", "/nearby-food/settings", v, owner)
	if string(a.state.Food.KeyCipher) != string(saved.KeyCipher) || string(a.state.Food.PlaceKeyCipher) != string(saved.PlaceKeyCipher) {
		t.Fatal("blank settings erased keys")
	}
	html := call(a, "GET", "/nearby-food", nil, owner).Body.String()
	if strings.Contains(html, syntheticFoodKey) || strings.Contains(html, foodTestPlaceKey) {
		t.Fatal("key echoed")
	}
	var calls []string
	p, g := food146Clients(t, "success", &calls)
	a.foodResearch = func(ctx context.Context, key string, c FoodSettings) (FoodResearch, error) {
		return researchFoodPlacesWithClients(ctx, key, c, p, g)
	}
	w := call(a, "POST", "/nearby-food/analyse", url.Values{"csrf": {"admin-csrf"}, "revision": {"2"}}, owner)
	if w.Code != 200 || len(a.state.Community) != 0 {
		t.Fatal("analysis automatically posted", w.Code, w.Body.String())
	}
	d := a.state.FoodDrafts[0]
	venue := d.Venues[0]
	place := *venue.Place
	place.Lat = 38
	venue.Place = &place
	form := url.Values{"csrf": {"admin-csrf"}, "draft": {d.ID}, "revision": {"1"}, "selected": {"0"}, "title": {"가상 소개"}, "confirm": {"1"}, "venue": {string(jsonRaw(venue))}}
	if w = call(a, "POST", "/nearby-food/publish", form, owner); w.Code != 409 {
		t.Fatal("coordinates can be forged", w.Code)
	}
	form.Set("venue", string(jsonRaw(d.Venues[0])))
	if w = call(a, "POST", "/nearby-food/publish", form, owner); w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	post := a.state.Community[0]
	page := call(a, "GET", "/community/"+a.state.Board+"/"+post.ID, nil).Body.String()
	if !strings.Contains(page, `src="https://maps.google.com/maps?`) || !strings.Contains(page, "37.0010000%2c127.0010000") && !strings.Contains(strings.ToLower(page), "37.0010000%2c127.0010000") {
		t.Fatal("published map not automatic coordinates", fmt.Sprint(post.Food))
	}
	v.Set("revision", "2")
	v.Set("remove_place_key", "1")
	call(a, "POST", "/nearby-food/settings", v, owner)
	if len(a.state.Food.PlaceKeyCipher) != 0 || len(a.state.Food.KeyCipher) == 0 {
		t.Fatal("independent key removal failed")
	}
}
