package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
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
