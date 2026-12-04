package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

func TestRestaurant163Browser(t *testing.T) {
	if os.Getenv("RESTAURANT163_BROWSER") != "1" {
		t.Skip("optional restaurant pipeline and clipboard browser")
	}
	t.Setenv("NAVER_CLIENT_ID", "synthetic-id")
	t.Setenv("NAVER_CLIENT_SECRET", "synthetic-secret")
	a := fixture(t)
	a.state.OwnerName = "가상 관리자"
	owner := adminCookie(a)
	member := talkMember139(a)
	call(a, "POST", "/nearby-food/settings", foodTestSettings(a, "0"), owner)
	a.state.FoodBlogDrafts = append(a.state.FoodBlogDrafts, FoodBlogDraft{ID: "legacy-blog", Revision: 1, Topic: "기존 가상 글", Content: syntheticBlogContent()})
	collectGate, photoGate, writeGate := make(chan struct{}), make(chan struct{}), make(chan struct{})
	var photoOnce sync.Once
	var calls, generation, collectCalls atomic.Int32
	a.foodRestaurantCollect = func(ctx context.Context, cfg FoodSettings, query string) (FoodRestaurantEvidence, error) {
		collectCalls.Add(1)
		select {
		case <-collectGate:
		case <-ctx.Done():
			return FoodRestaurantEvidence{}, ctx.Err()
		}
		return collectFoodRestaurantWithClient(ctx, cfg, query, restaurantFakeNaver(t, nil, nil))
	}
	a.foodPlacePhotoCollect = func(context.Context, FoodRestaurantInfo) (FoodPlacePhotoResult, error) {
		e := restaurantSyntheticEvidence()
		images := append([]FoodRestaurantImage(nil), e.Images...)
		for i := range images {
			images[i].Origin = "place-visitor"
		}
		return FoodPlacePhotoResult{PlaceID: "123", Images: images, MenuPhotos: images[5:7]}, nil
	}
	a.foodBlogPhotoCollect = func(context.Context, FoodRestaurantEvidence) ([]FoodRestaurantImage, error) {
		return nil, fmt.Errorf("unexpected fallback")
	}
	a.foodMenuAnalyze = func(context.Context, string, []foodMenuPicture, bool) (foodMenuAnalysis, FoodUsage, error) {
		return foodMenuAnalysis{Indices: []int{0, 1}, Menus: []FoodMenu{{Name: "가상국밥", Price: "7,000원"}}}, FoodUsage{Input: 10}, nil
	}
	restaurantImageFixture(t, a, &generation)
	fetch := a.foodImageFetch
	a.foodImageFetch = func(ctx context.Context, raw string) ([]byte, string, error) {
		photoOnce.Do(func() {
			select {
			case <-photoGate:
			case <-ctx.Done():
			}
		})
		return fetch(ctx, raw)
	}
	a.foodRestaurantWrite = func(ctx context.Context, key string, e FoodRestaurantEvidence, m []FoodBlogMedia, notes string) (FoodBlogContent, FoodUsage, error) {
		select {
		case <-writeGate:
		case <-ctx.Done():
			return FoodBlogContent{}, FoodUsage{}, ctx.Err()
		}
		return writeRestaurantBlogWithClient(ctx, key, e, m, notes, restaurantFakeGemini(t, &calls, "normal"))
	}
	a.foodRestaurantImages = func(context.Context, FoodSettings, string) ([]FoodRestaurantImage, error) {
		return restaurantSyntheticEvidence().Images, nil
	}
	business := string(jsonRaw([]any{a.state.Projects, a.state.Events, a.state.AdminAccounts, a.state.ShippingRecords}))
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/__fixture/") && r.Method == "POST" {
			switch strings.TrimPrefix(r.URL.Path, "/__fixture/") {
			case "collect":
				close(collectGate)
			case "photos":
				close(photoGate)
			case "write":
				close(writeGate)
			case "next":
				generation.Add(1)
			default:
				http.NotFound(w, r)
				return
			}
			w.WriteHeader(204)
			return
		}
		a.ServeHTTP(w, r)
	}))
	defer server.Close()
	cfg := map[string]any{"owner": map[string]string{"name": owner.Name, "value": owner.Value}, "member": map[string]string{"name": member.Name, "value": member.Value}, "board": a.state.Board}
	cmd := exec.Command("node", "audit/browser-restaurant-v1.4.163.cjs", server.URL, string(jsonRaw(cfg)))
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if e := cmd.Run(); e != nil {
		t.Fatal(e)
	}
	if calls.Load() != 1 || collectCalls.Load() != 1 || a.state.Food.Analyses != 1 || len(a.state.FoodBlogDrafts) != 2 || len(a.state.Community) != 1 || len(a.state.Community[0].Photos) != 7 {
		t.Fatal("wrong pipeline counts", calls.Load(), collectCalls.Load())
	}
	if business != string(jsonRaw([]any{a.state.Projects, a.state.Events, a.state.AdminAccounts, a.state.ShippingRecords})) {
		t.Fatal("restaurant feature changed business data")
	}
	if d := a.state.FoodBlogDrafts[1]; d.Research == nil || len(d.Research.Reviews) != 10 || len(d.Content.Media) != 5 {
		t.Fatal(fmt.Sprint("missing stored evidence"))
	}
}
