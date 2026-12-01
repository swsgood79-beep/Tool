package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"sync/atomic"
	"testing"
)

func TestNearbyFood149Browser(t *testing.T) {
	if os.Getenv("ALPHA149_BROWSER") != "1" {
		t.Skip("optional Chromium synthetic food workflow")
	}
	a := fixture(t)
	a.state.OwnerName = "가상 대표관리자"
	owner := adminCookie(a)
	member := talkMember139(a)
	var calls atomic.Int32
	var httpCalls atomic.Int32
	a.foodResearch = func(ctx context.Context, key string, c FoodSettings) (FoodResearch, error) {
		attempt := calls.Add(1)
		client := &http.Client{Transport: foodRoundTrip(func(r *http.Request) (*http.Response, error) {
			httpCalls.Add(1)

			var body map[string]any
			json.NewDecoder(r.Body).Decode(&body)
			raw := food147FixtureResponse("grounding_metadata", `{"web_search_queries":[],"grounding_chunks":[]}`, false)
			if attempt == 1 {
				raw = `{"candidates":[{"finishReason":"MAX_TOKENS"}],"usageMetadata":{"thoughtsTokenCount":16384,"candidatesTokenCount":0}}`
			}
			if attempt > 1 {
				raw = food147FixtureResponse("grounding_metadata", `{"web_search_queries":[],"grounding_chunks":[{"web":{"uri":"https://example.com/food","title":"가상 식당 원문"}}]}`, false)
				if body["tools"] == nil {
					result := foodTestResearch()
					result.Venues = append(result.Venues, FoodVenue{Name: "가상 식당 두 번째", Address: "가상시 식당로200", Summary: "가상 후보입니다. 실제 위치를 확인하세요.", Hours: "확인 필요", Distance: "범위 확인 필요", Menus: []FoodMenu{{Name: "가상 메뉴", Price: "가격 확인 필요"}}, SourceIndices: []int{0}})
					raw = string(jsonRaw(map[string]any{"candidates": []any{map[string]any{"finishReason": "STOP", "content": map[string]any{"parts": []any{map[string]string{"text": string(jsonRaw(map[string]any{"venues": result.Venues}))}}}}}}))
				}
			}
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(raw)), Request: r}, nil
		})}
		return researchFoodWithClient(ctx, key, c, client)
	}
	a.foodImageFetch = func(context.Context, string) ([]byte, string, error) { return noticePNG(t), "image/png", nil }
	beforeP, beforeA, beforeE := string(jsonRaw(a.state.Projects)), string(jsonRaw(a.state.AdminAccounts)), string(jsonRaw(a.state.Events))
	server := httptest.NewServer(a)
	defer server.Close()
	info := map[string]any{"owner": map[string]string{"name": owner.Name, "value": owner.Value}, "member": map[string]string{"name": member.Name, "value": member.Value}, "board": a.state.Board, "key": syntheticFoodKey}
	command := exec.Command("node", "audit/browser-food-v1.4.149.cjs", server.URL, string(jsonRaw(info)))
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
	if e := command.Run(); e != nil {
		t.Fatal(e)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if httpCalls.Load() != 3 {
		t.Fatal("automatic retry/extra provider call", httpCalls.Load())
	}
	if calls.Load() != 2 || a.state.Food.Analyses != 2 {
		t.Fatal("extra paid calls from settings/clone/publish", calls.Load())
	}
	if beforeP != string(jsonRaw(a.state.Projects)) || beforeA != string(jsonRaw(a.state.AdminAccounts)) || beforeE != string(jsonRaw(a.state.Events)) {
		t.Fatal("food tool changed operating projects/accounts/events")
	}
	if len(a.state.Community) != 2 || len(a.state.Community[0].Likes) != 1 || a.state.Community[0].Food == nil {
		t.Fatal("article/likes not preserved")
	}
}
