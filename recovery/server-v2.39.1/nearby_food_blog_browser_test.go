package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"sync/atomic"
	"testing"
)

func TestFoodBlog156Browser(t *testing.T) {
	if os.Getenv("ALPHA156_BLOG_BROWSER") != "1" {
		t.Skip("optional synthetic illustrated blog and rich clipboard flow")
	}
	a := fixture(t)
	a.state.OwnerName = "가상 대표관리자"
	owner := adminCookie(a)
	member := talkMember139(a)
	settings := foodTestSettings(a, "0")
	settings.Set("monthly_limit", "10")
	call(a, "POST", "/nearby-food/settings", settings, owner)
	var modelCalls, generation atomic.Int32
	var missing, contextSeen atomic.Bool
	a.foodBlogGenerate = func(ctx context.Context, key, topic, notes string) (FoodBlogContent, FoodUsage, error) {
		if strings.Contains(notes, "선택한 식당 확인 자료") && strings.Contains(notes, "가상 국수집") {
			contextSeen.Store(true)
		}
		return generateFoodBlogWithClient(ctx, key, topic, notes, blogFakeGemini(t, "normal", &modelCalls))
	}
	blogMockImages(t, a, &generation)
	search := a.foodBlogImageSearch
	a.foodBlogImageSearch = func(ctx context.Context, cfg FoodSettings, query string) ([]foodBlogImageCandidate, error) {
		if missing.Load() {
			return nil, fmt.Errorf("synthetic missing provider")
		}
		return search(ctx, cfg, query)
	}
	if e := a.commitAnnouncement(func(s *State) error {
		s.FoodDrafts = append(s.FoodDrafts, FoodDraft{ID: "restaurant-context", Revision: 1, Venues: foodTestResearch().Venues, Sources: foodTestResearch().Sources})
		return nil
	}); e != nil {
		t.Fatal(e)
	}
	before := string(jsonRaw([]any{a.state.Projects, a.state.AdminAccounts, a.state.Events}))
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/__fixture/photos-next":
			generation.Add(1)
			w.WriteHeader(204)
			return
		case "/__fixture/images-missing":
			missing.Store(true)
			w.WriteHeader(204)
			return
		}
		a.ServeHTTP(w, r)
	}))
	defer server.Close()
	info := map[string]any{"owner": map[string]string{"name": owner.Name, "value": owner.Value}, "member": map[string]string{"name": member.Name, "value": member.Value}, "board": a.state.Board}
	cmd := exec.Command("node", "audit/browser-blog-v1.4.156.cjs", server.URL, string(jsonRaw(info)))
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if e := cmd.Run(); e != nil {
		t.Fatal(e)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if modelCalls.Load() != 4 || a.state.Food.Analyses != 2 || len(a.state.FoodBlogDrafts) != 2 || len(a.state.Community) != 1 || !contextSeen.Load() {
		t.Fatal("wrong generation/selection/post counts", modelCalls.Load(), a.state.Food.Analyses, len(a.state.FoodBlogDrafts), len(a.state.Community), contextSeen.Load())
	}
	if len(a.state.Community[0].Photos) != 4 || a.state.Community[0].Food.Blog == nil {
		t.Fatal("published inline photos missing")
	}
	if before != string(jsonRaw([]any{a.state.Projects, a.state.AdminAccounts, a.state.Events})) {
		t.Fatal("business data changed")
	}
}
