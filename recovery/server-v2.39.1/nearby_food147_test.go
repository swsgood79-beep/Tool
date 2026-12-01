package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func food147FixtureResponse(metadataKey, metadata string, second bool) string {
	text := "가상 식당 웹 검색 결과"
	extra := `,"` + metadataKey + `":` + metadata
	if second {
		text = string(jsonRaw(map[string]any{"venues": foodTestResearch().Venues}))
		extra = ""
	}
	return `{"candidates":[{"finishReason":"STOP","content":{"parts":[{"text":` + string(jsonRaw(text)) + `}]}` + extra + `}]}`
}
func TestFood147RequestSeparationAliasesAndRawDiagnostics(t *testing.T) {
	for _, tc := range []struct {
		name, key, meta string
		calls           int
		success         bool
	}{
		{"camel", "groundingMetadata", `{"webSearchQueries":["가상 검색"],"groundingChunks":[{"web":{"uri":"https://example.com/food","title":"가상 원문"},"extra":"preserve"}]}`, 2, true},
		{"snake", "grounding_metadata", `{"web_search_queries":["가상 검색"],"grounding_chunks":[{"web":{"uri":"https://example.com/food","title":"가상 원문"}}],"search_entry_point":{"rendered_content":"가상 검색 안내"}}`, 2, true},
		{"mixed", "groundingMetadata", `{"webSearchQueries":[],"web_search_queries":["가상 검색"],"grounding_chunks":[{"web":{"uri":"https://example.com/food","title":"가상 원문"}}]}`, 2, true},
		{"sources-only", "grounding_metadata", `{"grounding_chunks":[{"web":{"uri":"https://example.com/food","title":"가상 원문"}}]}`, 2, true},
		{"queries-only", "grounding_metadata", `{"web_search_queries":["가상 검색"],"grounding_chunks":[]}`, 2, false},
		{"none", "groundingMetadata", `{"webSearchQueries":[],"groundingChunks":[]}`, 1, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var logs bytes.Buffer
			old := log.Writer()
			log.SetOutput(&logs)
			defer log.SetOutput(old)
			var bodies []map[string]any
			client := &http.Client{Transport: foodRoundTrip(func(r *http.Request) (*http.Response, error) {
				var body map[string]any
				json.NewDecoder(r.Body).Decode(&body)
				bodies = append(bodies, body)
				if r.URL.String() != foodGeminiEndpoint || r.Header.Get("x-goog-api-key") != syntheticFoodKey {
					return &http.Response{StatusCode: 403, Body: io.NopCloser(strings.NewReader(`{}`)), Request: r}, nil
				}
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(food147FixtureResponse(tc.key, tc.meta, len(bodies) > 1))), Request: r}, nil
			})}
			result, e := researchFoodWithClient(context.Background(), syntheticFoodKey, FoodSettings{Address: "가상 테스트 주소", RadiusKM: 1.5, Candidates: 5}, client)
			if len(bodies) != tc.calls || (e == nil) != tc.success {
				t.Fatal("wrong search interpretation", len(bodies), e)
			}
			first := bodies[0]
			config := first["generationConfig"].(map[string]any)
			if config["responseMimeType"] != nil || config["responseSchema"] != nil || string(jsonRaw(first["tools"])) != `[{"google_search":{}}]` || strings.Contains(string(jsonRaw(first)), "googleSearchRetrieval") {
				t.Fatal("search payload invalid", first)
			}
			if !strings.Contains(string(jsonRaw(first)), "반드시 Google 검색을 실행해서") || !strings.Contains(string(jsonRaw(first)), "식당 5곳") {
				t.Fatal("explicit search prompt missing")
			}
			if len(bodies) > 1 {
				second := bodies[1]
				cfg := second["generationConfig"].(map[string]any)
				if second["tools"] != nil || cfg["responseMimeType"] != "application/json" || cfg["responseSchema"] == nil {
					t.Fatal("JSON request not separated")
				}
				if !strings.Contains(string(jsonRaw(second)), "groundingChunks") {
					t.Fatal("actual grounding chunks not passed to conversion")
				}
			}
			if tc.success && result.Model != "gemini-4-hydrogen" {
				t.Fatal("model label wrong")
			}
			if tc.name == "sources-only" || tc.name == "queries-only" || tc.name == "none" {
				if !strings.Contains(logs.String(), "model=gemini-4-hydrogen") || !strings.Contains(logs.String(), `tools=[{"google_search":{}}]`) || !strings.Contains(logs.String(), "groundingMetadata="+tc.meta) || strings.Contains(logs.String(), syntheticFoodKey) {
					t.Fatal("raw diagnostic missing or key leaked", logs.String())
				}
			}
			if tc.name == "queries-only" && !strings.Contains(e.Error(), "Google 검색은 확인됐지만") {
				t.Fatal("query-only misclassified as no search", e)
			}
		})
	}
}
func TestFood147ProductionRouteNeedsOnlyExistingGeminiKey(t *testing.T) {
	a := fixture(t)
	owner := adminCookie(a)
	if w := call(a, "POST", "/nearby-food/settings", foodTestSettings(a, "0"), owner); w.Code != 200 {
		t.Fatal(w.Code)
	}
	var requests int
	old := http.DefaultTransport
	http.DefaultTransport = foodRoundTrip(func(r *http.Request) (*http.Response, error) {
		requests++
		if r.URL.Host != "generativelanguage.googleapis.com" {
			return &http.Response{StatusCode: 403, Body: io.NopCloser(strings.NewReader(`{}`)), Request: r}, nil
		}
		meta := `{"web_search_queries":["가상 검색"],"grounding_chunks":[{"web":{"uri":"https://example.com/food","title":"가상 원문"}}]}`
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(food147FixtureResponse("grounding_metadata", meta, requests > 1))), Request: r}, nil
	})
	defer func() { http.DefaultTransport = old }()
	w := call(a, "POST", "/nearby-food/analyse", url.Values{"csrf": {"admin-csrf"}, "revision": {"1"}}, owner)
	if w.Code != 200 || requests != 2 || len(a.state.FoodDrafts) != 1 || len(a.state.Community) != 0 || len(a.state.Food.PlaceKeyCipher) != 0 || a.state.FoodDrafts[0].Model != "gemini-4-hydrogen" {
		t.Fatal("production still uses Kakao or auto-publishes", w.Code, w.Body.String(), requests)
	}
	page := call(a, "GET", "/nearby-food", nil, owner).Body.String()
	if strings.Contains(page, `id="food-place-key"`) || strings.Contains(page, "카카오 REST API 키") || !strings.Contains(page, "gemini-4-hydrogen") {
		t.Fatal("Kakao requirement remains in UI")
	}
}
