package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func TestFoodGoogleSupplementRequiresIdentityAndGroundedCitation(t *testing.T) {
	for _, mode := range []string{"valid", "snake", "wrong-address", "no-citation", "bad-index", "duplicate-id", "unknown-id", "api-failure"} {
		t.Run(mode, func(t *testing.T) {
			data := FoodResearch{Venues: []FoodVenue{{Name: "가상국수", Address: "가상시 예시동 100", SourceIndices: []int{0}}}, Sources: []FoodSource{{Title: "지역검색", URL: "https://map.naver.com/test"}}}
			client := &http.Client{Transport: foodRoundTrip(func(r *http.Request) (*http.Response, error) {
				var body map[string]any
				json.NewDecoder(r.Body).Decode(&body)
				cfg := body["generationConfig"].(map[string]any)
				if cfg["responseMimeType"] != nil || cfg["responseSchema"] != nil || string(jsonRaw(body["tools"])) != `[{"google_search":{}}]` {
					t.Fatal("search must use text+tools")
				}
				if mode == "api-failure" {
					return nil, errors.New("synthetic search failure")
				}
				snippet := "국수 9,000원 영업시간 10:00~19:00"
				text := "[식당ID=0]\n가상국수 가상시 예시동 100\n" + snippet
				if mode == "wrong-address" {
					text = strings.ReplaceAll(text, "예시동 100", "다른동 999")
				}
				if mode == "unknown-id" {
					text = strings.ReplaceAll(text, "ID=0", "ID=9")
				}
				if mode == "duplicate-id" {
					text += "\n[식당ID=0] 가상국수 가상시 예시동 100"
				}
				indices := []int{0}
				if mode == "bad-index" {
					indices = []int{99}
				}
				metadata := map[string]any{"groundingChunks": []any{map[string]any{"web": map[string]string{"uri": "https://example.com/actual-menu", "title": "가상 원문"}}}, "groundingSupports": []any{map[string]any{"segment": map[string]any{"text": snippet}, "groundingChunkIndices": indices}}}
				if mode == "no-citation" {
					delete(metadata, "groundingSupports")
				}
				candidate := map[string]any{"finishReason": "STOP", "content": map[string]any{"parts": []any{map[string]string{"text": text}}}, "groundingMetadata": metadata}
				if mode == "snake" {
					delete(candidate, "groundingMetadata")
					candidate["grounding_metadata"] = map[string]any{"grounding_chunks": metadata["groundingChunks"], "grounding_supports": []any{map[string]any{"segment": map[string]any{"text": snippet}, "grounding_chunk_indices": indices}}}
				}
				raw := map[string]any{"candidates": []any{candidate}, "usageMetadata": map[string]int{"promptTokenCount": 20, "candidatesTokenCount": 30, "thoughtsTokenCount": 5}}
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(string(jsonRaw(raw)))), Request: r}, nil
			})}
			supplementFoodGoogle(context.Background(), syntheticFoodKey, &data, client)
			want := mode == "valid" || mode == "snake"
			if (len(data.Venues[0].Blogs) == 1) != want {
				t.Fatalf("untrusted search evidence accepted or valid evidence lost: %+v", data)
			}
			if len(data.Venues) != 1 || data.Venues[0].Address != "가상시 예시동 100" {
				t.Fatal("fixed venue modified")
			}
			if want && !foodMenuEvidence(data.Venues[0], "국수", "9,000원", "국수 9,000원") {
				t.Fatal("grounded supplement not usable as price evidence")
			}
		})
	}
}
func TestFoodPhotoTimeoutFallsBackToStoredThumbnail(t *testing.T) {
	calls := []string{}
	fetch := func(ctx context.Context, u string) ([]byte, string, error) {
		calls = append(calls, u)
		if strings.Contains(u, "original") {
			return nil, "", context.DeadlineExceeded
		}
		return []byte("synthetic-image"), "image/png", nil
	}
	b, m, u, e := fetchFoodImageWithFallback(context.Background(), "https://example.com/original.jpg", "https://search.pstatic.net/thumb.png", fetch)
	if e != nil || len(b) == 0 || m != "image/png" || u != "https://search.pstatic.net/thumb.png" || len(calls) != 2 {
		t.Fatal("timeout fallback failed")
	}
	calls = nil
	_, _, _, e = fetchFoodImageWithFallback(context.Background(), "https://example.com/original.jpg", "http://127.0.0.1/private", fetch)
	if e == nil || len(calls) != 1 {
		t.Fatal("unsafe fallback fetched")
	}
}

func TestFoodGoogleSupplementFeedsJSONAndKeepsDefaultPhoto(t *testing.T) {
	a := fixture(t)
	owner := adminCookie(a)
	call(a, "POST", "/nearby-food/settings", foodTestSettings(a, "0"), owner)
	cfg := foodSettings(&a.state)
	cfg.Candidates = 1
	var calls []string
	var queries []url.Values
	n, _ := foodNaverFakeClients("normal", &calls, &queries)
	phase := 0
	g := &http.Client{Transport: foodRoundTrip(func(r *http.Request) (*http.Response, error) {
		phase++
		var body map[string]any
		json.NewDecoder(r.Body).Decode(&body)
		var raw map[string]any
		if phase == 1 {
			snippet := "제육덮밥 12,000원 영업시간 09:00~18:00"
			raw = map[string]any{"candidates": []any{map[string]any{"finishReason": "STOP", "content": map[string]any{"parts": []any{map[string]string{"text": "[식당ID=0]\n가상 국수집 & 식당 가상시 테스트동 식당로 100\n" + snippet}}}, "groundingMetadata": map[string]any{"groundingChunks": []any{map[string]any{"web": map[string]string{"uri": "https://example.com/venue-menu", "title": "가상 메뉴 원문"}}}, "groundingSupports": []any{map[string]any{"segment": map[string]string{"text": snippet}, "groundingChunkIndices": []int{0}}}}}}}
		} else {
			if body["tools"] != nil || !strings.Contains(string(jsonRaw(body)), "제육덮밥") {
				t.Fatal("supplement not passed into no-tools JSON")
			}
			answer := map[string]any{"venues": []any{map[string]any{"id": 0, "summary": "가상 소개", "hours": "09:00~18:00", "photo_url": "", "menus": []any{map[string]string{"name": "제육덮밥", "price": "12,000원", "evidence": "제육덮밥 12,000원"}}}}}
			raw = map[string]any{"candidates": []any{map[string]any{"finishReason": "STOP", "content": map[string]any{"parts": []any{map[string]string{"text": string(jsonRaw(answer))}}}}}}
		}
		raw["usageMetadata"] = map[string]int{"promptTokenCount": 10, "candidatesTokenCount": 20, "thoughtsTokenCount": 5}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(string(jsonRaw(raw)))), Request: r}, nil
	})}
	result, err := researchNaverFoodWithClients(context.Background(), syntheticFoodKey, cfg, n, g)
	if err != nil {
		t.Fatal(err)
	}
	v := result.Venues[0]
	if phase != 2 || len(result.Venues) != 1 || len(v.Menus) != 1 || v.Menus[0].Price != "12,000원" || v.Hours != "09:00~18:00" || v.PhotoURL != "https://example.com/original.jpg" || v.PhotoThumbnail != "https://search.pstatic.net/synthetic-thumb.png" || result.Usage.Input != 20 || result.Usage.Output != 40 {
		t.Fatalf("supplement/empty photo/usage lost: %+v", result)
	}
}
