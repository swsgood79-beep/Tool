package main

import (
	"context"
	"net/http/httptest"
	"os"
	"os/exec"
	"sync/atomic"
	"testing"
)

func TestNearbyFood146Browser(t *testing.T) {
	if os.Getenv("ALPHA146_BROWSER") != "1" {
		t.Skip("optional Chromium synthetic food workflow")
	}
	a := fixture(t)
	a.state.OwnerName = "가상 대표관리자"
	owner := adminCookie(a)
	member := talkMember139(a)
	var calls atomic.Int32
	var providerCalls []string
	places, gemini := food146Clients(t, "browser", &providerCalls)
	a.foodResearch = func(ctx context.Context, key string, c FoodSettings) (FoodResearch, error) {
		calls.Add(1)
		return researchFoodPlacesWithClients(ctx, key, c, places, gemini)
	}
	a.foodImageFetch = func(context.Context, string) ([]byte, string, error) { return noticePNG(t), "image/png", nil }
	beforeP, beforeA, beforeE := string(jsonRaw(a.state.Projects)), string(jsonRaw(a.state.AdminAccounts)), string(jsonRaw(a.state.Events))
	server := httptest.NewServer(a)
	defer server.Close()
	info := map[string]any{"owner": map[string]string{"name": owner.Name, "value": owner.Value}, "member": map[string]string{"name": member.Name, "value": member.Value}, "board": a.state.Board, "key": syntheticFoodKey, "place_key": foodTestPlaceKey}
	command := exec.Command("node", "audit/browser-food-v1.4.146.cjs", server.URL, string(jsonRaw(info)))
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
	if e := command.Run(); e != nil {
		t.Fatal(e)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if len(providerCalls) != 3 {
		t.Fatal("unexpected provider calls", providerCalls)
	}
	if calls.Load() != 1 || a.state.Food.Analyses != 1 {
		t.Fatal("extra paid calls from settings/clone/publish", calls.Load())
	}
	if beforeP != string(jsonRaw(a.state.Projects)) || beforeA != string(jsonRaw(a.state.AdminAccounts)) || beforeE != string(jsonRaw(a.state.Events)) {
		t.Fatal("food tool changed operating projects/accounts/events")
	}
	if len(a.state.Community) != 2 || len(a.state.Community[0].Likes) != 1 || a.state.Community[0].Food == nil {
		t.Fatal("article/likes not preserved")
	}
}
