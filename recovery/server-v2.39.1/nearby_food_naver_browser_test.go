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

func TestFood153Browser(t *testing.T) {
	if os.Getenv("ALPHA153_BROWSER") != "1" {
		t.Skip("optional synthetic Naver browser workflow")
	}
	a := fixture(t)
	a.state.OwnerName = "가상 대표관리자"
	owner := adminCookie(a)
	member := talkMember139(a)
	var research, naver, gemini, photoCalls atomic.Int32
	var lastQuery string
	a.foodResearch = func(ctx context.Context, key string, c FoodSettings) (FoodResearch, error) {
		research.Add(1)
		var calls []string
		var queries []url.Values
		n, g := foodNaverFakeClients("browser", &calls, &queries)
		result, e := researchNaverFoodWithClients(ctx, key, c, n, g)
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
	cmd := exec.Command("node", "audit/browser-food-v1.4.153.cjs", server.URL, string(jsonRaw(info)))
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if e := cmd.Run(); e != nil {
		t.Fatal(e)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if research.Load() != 2 || gemini.Load() != 4 || a.state.Food.Analyses != 2 || len(a.state.Community) != 2 {
		t.Fatal("incorrect explicit research/post counts", research.Load(), gemini.Load(), len(a.state.Community))
	}
	if naver.Load() != 11 || !strings.HasSuffix(lastQuery, "가상 반점") {
		t.Fatal("per-run target query not applied", naver.Load(), lastQuery)
	}
	if len(a.state.Community[0].Likes) != 1 || len(a.state.Community[0].Photos) != 1 {
		t.Fatal("likes/photos not retained")
	}
	if beforeP != string(jsonRaw(a.state.Projects)) || beforeA != string(jsonRaw(a.state.AdminAccounts)) || beforeE != string(jsonRaw(a.state.Events)) {
		t.Fatal("operating data changed")
	}
}
