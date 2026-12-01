package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func TestFood149BothCallsUseLowThinkingAnd16384(t *testing.T) {
	var bodies []map[string]any
	client := &http.Client{Transport: foodRoundTrip(func(r *http.Request) (*http.Response, error) {
		var body map[string]any
		json.NewDecoder(r.Body).Decode(&body)
		bodies = append(bodies, body)
		meta := `{"webSearchQueries":["가상 검색"],"groundingChunks":[{"web":{"uri":"https://example.com/food","title":"가상 원문"}}]}`
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(food147FixtureResponse("groundingMetadata", meta, len(bodies) == 2))), Request: r}, nil
	})}
	_, e := researchFoodWithClient(context.Background(), syntheticFoodKey, FoodSettings{Address: "가상 주소", Candidates: 5}, client)
	if e != nil || len(bodies) != 2 {
		t.Fatal(e, len(bodies))
	}
	for _, body := range bodies {
		cfg := body["generationConfig"].(map[string]any)
		thinking := cfg["thinkingConfig"].(map[string]any)
		if cfg["maxOutputTokens"] != float64(16384) || thinking["thinkingLevel"] != "LOW" || strings.Contains(string(jsonRaw(body)), "thinkingBudget") {
			t.Fatal("incorrect output/thinking config", cfg)
		}
	}
	if bodies[0]["tools"] == nil || bodies[1]["tools"] != nil {
		t.Fatal("search and JSON requests not separated")
	}
}
func TestFood149FinishReasonUsageAndEmptyCandidates(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		want       []string
	}{
		{"max-tokens", `{"candidates":[{"finishReason":"MAX_TOKENS"}],"usageMetadata":{"thoughtsTokenCount":6000,"candidatesTokenCount":0}}`, []string{"MAX_TOKENS", "추론토큰: 6000", "출력토큰: 0"}},
		{"safety", `{"candidates":[{"finishReason":"SAFETY"}],"usageMetadata":{"thoughtsTokenCount":10,"candidatesTokenCount":5}}`, []string{"SAFETY", "추론토큰: 10", "출력토큰: 5"}},
		{"empty-feedback", `{"candidates":[],"promptFeedback":{"blockReason":"SAFETY"}}`, []string{"후보가 0개", "promptFeedback: 있음"}},
		{"empty-no-feedback", `{"candidates":[]}`, []string{"후보가 0개", "promptFeedback: 없음"}},
		{"empty-null-feedback", `{"candidates":[],"promptFeedback":null}`, []string{"후보가 0개", "promptFeedback: 없음"}},
		{"two", `{"candidates":[{"finishReason":"STOP"},{"finishReason":"STOP"}]}`, []string{"후보 수: 2"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := &http.Client{Transport: foodRoundTrip(func(r *http.Request) (*http.Response, error) {
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(tc.body)), Request: r}, nil
			})}
			_, e := foodGeminiCall(context.Background(), syntheticFoodKey, map[string]any{}, client)
			if e == nil {
				t.Fatal("incomplete response accepted")
			}
			for _, want := range tc.want {
				if !strings.Contains(e.Error(), want) {
					t.Fatal("diagnostic missing", want, e)
				}
			}
		})
	}
}
func TestFood149TruncationDoesNotRetryOrSave(t *testing.T) {
	a := fixture(t)
	owner := adminCookie(a)
	call(a, "POST", "/nearby-food/settings", foodTestSettings(a, "0"), owner)
	calls := 0
	a.foodResearch = func(ctx context.Context, key string, c FoodSettings) (FoodResearch, error) {
		return researchFoodWithClient(ctx, key, c, &http.Client{Transport: foodRoundTrip(func(r *http.Request) (*http.Response, error) {
			calls++
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"candidates":[{"finishReason":"MAX_TOKENS"}],"usageMetadata":{"thoughtsTokenCount":16384,"candidatesTokenCount":0}}`)), Request: r}, nil
		})})
	}
	w := call(a, "POST", "/nearby-food/analyse", url.Values{"csrf": {"admin-csrf"}, "revision": {"1"}}, owner)
	if w.Code != 502 || calls != 1 || len(a.state.Community) != 0 || len(a.state.FoodDrafts) != 0 || !strings.Contains(w.Body.String(), "1차 검색 실패") || !strings.Contains(w.Body.String(), "16384") {
		t.Fatal("truncated draft saved/retried or stage hidden", w.Code, w.Body.String(), calls)
	}
}
