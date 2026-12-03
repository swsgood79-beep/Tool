package main

import (
	"context"
	"fmt"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestFood155Browser(t *testing.T) {
	if os.Getenv("ALPHA155_BROWSER") != "1" {
		t.Skip("optional synthetic Naver browser workflow")
	}
	a := fixture(t)
	a.state.OwnerName = "가상 대표관리자"
	owner := adminCookie(a)
	member := talkMember139(a)
	var research, naver, gemini, photoCalls, pasteCalls, scrapeCalls atomic.Int32
	var lastQuery string
	a.foodResearch = func(ctx context.Context, key string, c FoodSettings) (FoodResearch, error) {
		research.Add(1)
		var calls []string
		var queries []url.Values
		n, g := foodNaverFakeClients("browser", &calls, &queries)
		scrape := func(ctx context.Context, name, address string) (string, []string, string, error) {
			scrapeCalls.Add(1)
			if name == "가상 반점" {
				return "", nil, "", fmt.Errorf("synthetic CAPTCHA")
			}
			return name + " " + address + " 영업시간 11:00~20:00 국수 8,000원", []string{"https://search.pstatic.net/synthetic-place.png"}, "https://m.place.naver.com/restaurant/10001/home", nil
		}
		result, e := researchNaverFoodWithScrape(ctx, key, c, n, g, scrape, 0)
		for _, call := range calls {
			if call == "gemini" {
				gemini.Add(1)
			} else {
				naver.Add(1)
			}
		}
		if len(queries) > 0 {
			lastQuery = queries[0].Get("query")
		}
		return result, e
	}
	a.foodPaste = func(ctx context.Context, key, text string, b []byte, mime string) (FoodPasteResult, error) {
		pasteCalls.Add(1)
		select {
		case <-time.After(200 * time.Millisecond):
		case <-ctx.Done():
			return FoodPasteResult{}, ctx.Err()
		}
		if text == "오류 확인" {
			return FoodPasteResult{}, fmt.Errorf("가상 분석 오류 · 기존 입력 유지")
		}
		name, price, summary := "가상 정식", "7,000원", "붙여넣은 가상 텍스트 안내"
		if len(b) > 0 {
			if mime != "image/png" {
				return FoodPasteResult{}, fmt.Errorf("unexpected pasted MIME")
			}
			name, price, summary = "가상 캡처정식", "9,000원", "가상 캡처에서 읽은 안내"
		}
		return FoodPasteResult{Hours: "10:00~21:00", Summary: summary, Menus: []FoodMenu{{Name: name, Price: price}}}, nil
	}
	png := noticePNG(t)
	a.foodImageFetch = func(ctx context.Context, u string) ([]byte, string, error) {
		photoCalls.Add(1)
		if strings.Contains(u, "original.jpg") {
			select {
			case <-time.After(350 * time.Millisecond):
				return nil, "", fmt.Errorf("synthetic original403")
			case <-ctx.Done():
				return nil, "", ctx.Err()
			}
		}
		return png, "image/png", nil
	}
	beforeP, beforeA, beforeE := string(jsonRaw(a.state.Projects)), string(jsonRaw(a.state.AdminAccounts)), string(jsonRaw(a.state.Events))
	server := httptest.NewServer(a)
	defer server.Close()
	info := map[string]any{"owner": map[string]string{"name": owner.Name, "value": owner.Value}, "member": map[string]string{"name": member.Name, "value": member.Value}, "board": a.state.Board, "key": syntheticFoodKey, "naver_id": syntheticNaverID, "naver_secret": syntheticNaverSecret, "photo": png}
	cmd := exec.Command("node", "audit/browser-food-v1.4.155.cjs", server.URL, string(jsonRaw(info)))
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if e := cmd.Run(); e != nil {
		t.Fatal(e)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if research.Load() != 2 || gemini.Load() != 4 || a.state.Food.Analyses != 6 || len(a.state.Community) != 2 {
		t.Fatal("incorrect explicit research/post counts", research.Load(), gemini.Load(), len(a.state.Community))
	}
	if pasteCalls.Load() != 4 || scrapeCalls.Load() != 3 {
		t.Fatal("paste/scrape explicit invocation counts", pasteCalls.Load(), scrapeCalls.Load())
	}
	if naver.Load() != 11 || !strings.HasSuffix(lastQuery, "가상 반점") {
		t.Fatal("per-run target query not applied", naver.Load(), lastQuery)
	}
	if len(a.state.Community[0].Food.Sources) == 0 || len(a.state.Community[0].Food.PhotoSources) == 0 {
		t.Fatal("hidden source data deleted")
	}
	if len(a.state.Community[0].Likes) != 1 || len(a.state.Community[0].Photos) != 2 {
		t.Fatal("likes/photos not retained")
	}
	if beforeP != string(jsonRaw(a.state.Projects)) || beforeA != string(jsonRaw(a.state.AdminAccounts)) || beforeE != string(jsonRaw(a.state.Events)) {
		t.Fatal("operating data changed")
	}
}
