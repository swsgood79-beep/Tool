package main

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func TestFood145SourceLinksAndNoSourceDiagnostics(t *testing.T) {
	long := "https://vertexaisearch.cloud.google.com/grounding-api-redirect/" + strings.Repeat("a", 4000)
	if !foodSourceURL(long) || !foodSourceURL("http://example.com/menu") || foodPublicURL(long) || foodPublicURL("http://example.com/menu") {
		t.Fatal("source and photo rules conflated")
	}
	for _, bad := range []string{"javascript:alert(1)", "http://localhost/a", "https://127.0.0.1/a", "https://10.1.2.3/a", "https://user:pass@example.com/a", "https://example.com:22/a", "https://example.com/" + strings.Repeat("a", 16384)} {
		if foodSourceURL(bad) {
			t.Fatal("unsafe source", bad)
		}
	}
	for _, tc := range []struct {
		name, metadata, want string
		success              bool
	}{
		{"long-redirect", `{"groundingChunks":[{"web":{"uri":` + string(jsonRaw(long)) + `,"title":"가상 출처"}}],"webSearchQueries":["가상 검색"]}`, "", true},
		{"public-http", `{"groundingChunks":[{"web":{"uri":"http://example.com/menu","title":"가상 출처"}}]}`, "", true},
		{"missing", `{}`, "SEARCH_NOT_USED", false},
		{"query-only", `{"webSearchQueries":["가상 검색"]}`, "SEARCH_SOURCES_MISSING", false},
		{"rejected", `{"groundingChunks":[{"web":{"uri":"http://localhost/private","title":"가상 출처"}}]}`, "SEARCH_SOURCES_REJECTED", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			client := &http.Client{Transport: foodRoundTrip(func(r *http.Request) (*http.Response, error) {
				calls++
				text := string(jsonRaw("가상 자료"))
				extra := `,"groundingMetadata":` + tc.metadata
				if calls == 2 {
					text = string(jsonRaw(string(jsonRaw(map[string]any{"venues": foodTestResearch().Venues}))))
					extra = ""
				}
				raw := `{"candidates":[{"finishReason":"STOP","content":{"parts":[{"text":` + text + `}]}` + extra + `}]}`
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(raw)), Request: r}, nil
			})}
			got, e := researchFoodWithClient(context.Background(), syntheticFoodKey, FoodSettings{Address: "가상 주소", RadiusKM: 1, Candidates: 5}, client)
			if tc.success {
				if e != nil || calls != 2 || len(got.Sources) != 1 {
					t.Fatal("valid source lost", calls, e)
				}
			} else {
				if e == nil || !strings.Contains(e.Error(), tc.want) || (calls != 1 && tc.want == "SEARCH_NOT_USED" || calls != 2 && tc.want != "SEARCH_NOT_USED") || strings.Contains(e.Error(), syntheticFoodKey) {
					t.Fatal("missing bounded private diagnostic", calls, e)
				}
			}
		})
	}
}

func TestFood145FailedAnalysisReturnsReservedCount(t *testing.T) {
	a := fixture(t)
	owner := adminCookie(a)
	call(a, "POST", "/nearby-food/settings", foodTestSettings(a, "0"), owner)
	a.foodResearch = func(ctx context.Context, key string, c FoodSettings) (FoodResearch, error) {
		return researchFoodWithClient(ctx, key, c, &http.Client{Transport: foodRoundTrip(func(r *http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"candidates":[{"finishReason":"STOP","content":{"parts":[{"text":"가상 응답"}]}}]}`)), Request: r}, nil
		})})
	}
	w := call(a, "POST", "/nearby-food/analyse", url.Values{"csrf": {"admin-csrf"}, "revision": {"1"}}, owner)
	if w.Code != 502 || !strings.Contains(w.Body.String(), `"used":1`) || !strings.Contains(w.Body.String(), "SEARCH_NOT_USED") || a.state.Food.Analyses != 1 || len(a.state.FoodDrafts) != 0 || len(a.state.Community) != 0 {
		t.Fatal("failed call hidden or auto-published", w.Code, w.Body.String())
	}
}
