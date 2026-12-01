package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"sync/atomic"
	"testing"
)

func TestNearbyFood145Browser(t *testing.T) {
	if os.Getenv("ALPHA145_BROWSER") != "1" {
		t.Skip("optional Chromium synthetic food workflow")
	}
	a := fixture(t)
	a.state.OwnerName = "가상 대표관리자"
	owner := adminCookie(a)
	member := talkMember139(a)
	var calls atomic.Int32
	a.foodResearch = func(context.Context, string, FoodSettings) (FoodResearch, error) {
		if calls.Add(1) == 1 {
			return researchFoodWithClient(context.Background(), syntheticFoodKey, FoodSettings{Candidates: 5}, &http.Client{Transport: foodRoundTrip(func(r *http.Request) (*http.Response, error) {
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"candidates":[{"finishReason":"STOP","content":{"parts":[{"text":"가상 검색 응답"}]},"groundingMetadata":{"webSearchQueries":["가상 검색"]}}]}`)), Request: r}, nil
			})})
		}
		result := foodTestResearch()
		result.Venues = append(result.Venues, FoodVenue{Name: "가상 식당 두 번째", Address: "가상시 식당로200", Summary: "가상 후보입니다. 위치를 확인하세요.", Hours: "확인 필요", Distance: "범위 확인 필요", Menus: []FoodMenu{{Name: "가상 정식", Price: "가격 확인 필요"}}, SourceIndices: []int{0}})
		result.SearchEntry = `<p>가상 Google 검색 참고</p><script>parent.document.body.dataset.foodUnsafe='yes'</script>`
		return result, nil
	}
	a.foodImageFetch = func(context.Context, string) ([]byte, string, error) { return noticePNG(t), "image/png", nil }
	beforeP, beforeA, beforeE := string(jsonRaw(a.state.Projects)), string(jsonRaw(a.state.AdminAccounts)), string(jsonRaw(a.state.Events))
	server := httptest.NewServer(a)
	defer server.Close()
	info := map[string]any{"owner": map[string]string{"name": owner.Name, "value": owner.Value}, "member": map[string]string{"name": member.Name, "value": member.Value}, "board": a.state.Board, "key": syntheticFoodKey}
	command := exec.Command("node", "audit/browser-food-v1.4.145.cjs", server.URL, string(jsonRaw(info)))
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
	if e := command.Run(); e != nil {
		t.Fatal(e)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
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
