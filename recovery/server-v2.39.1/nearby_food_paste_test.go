package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

func foodPasteFixture(t *testing.T) (*App, *http.Cookie, url.Values) {
	a := fixture(t)
	owner := adminCookie(a)
	form := foodTestSettings(a, "0")
	form.Set("monthly_limit", "10")
	call(a, "POST", "/nearby-food/settings", form, owner)
	if e := a.commitAnnouncement(func(s *State) error {
		s.FoodDrafts = append(s.FoodDrafts, FoodDraft{ID: "paste-draft", Revision: 1, Venues: foodTestResearch().Venues, Sources: foodTestResearch().Sources})
		return nil
	}); e != nil {
		t.Fatal(e)
	}
	return a, owner, url.Values{"csrf": {"admin-csrf"}, "revision": {"1"}, "draft": {"paste-draft"}, "draft_revision": {"1"}, "selected": {"0"}, "text": {"영업시간 10:00~21:00 가상 정식 7,000원"}}
}
func foodPasteMultipart(t *testing.T, a *App, cookie *http.Cookie, form url.Values, b []byte) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	for k, values := range form {
		for _, v := range values {
			writer.WriteField(k, v)
		}
	}
	file, _ := writer.CreateFormFile("image", "menu.png")
	file.Write(b)
	writer.Close()
	r := httptest.NewRequest("POST", "http://127.0.0.1:18791/nearby-food/parse-paste", &buf)
	r.Header.Set("Content-Type", writer.FormDataContentType())
	if cookie != nil {
		r.AddCookie(cookie)
	}
	w := httptest.NewRecorder()
	a.ServeHTTP(w, r)
	return w
}
func TestFoodPasteJSONTextAndImagePayload(t *testing.T) {
	for _, withImage := range []bool{false, true} {
		t.Run(map[bool]string{false: "text", true: "image"}[withImage], func(t *testing.T) {
			image := []byte(nil)
			if withImage {
				image = noticePNG(t)
			}
			var calls int
			client := &http.Client{Transport: foodRoundTrip(func(r *http.Request) (*http.Response, error) {
				calls++
				var body map[string]any
				json.NewDecoder(r.Body).Decode(&body)
				cfg := body["generationConfig"].(map[string]any)
				thinking := cfg["thinkingConfig"].(map[string]any)
				if r.Header.Get("x-goog-api-key") != syntheticFoodKey || body["tools"] != nil || cfg["responseMimeType"] != "application/json" || thinking["thinkingLevel"] != "LOW" {
					t.Fatal("wrong paste request")
				}
				contents := body["contents"].([]any)
				parts := contents[0].(map[string]any)["parts"].([]any)
				if withImage {
					inline := parts[1].(map[string]any)["inlineData"].(map[string]any)
					decoded, e := base64.StdEncoding.DecodeString(inline["data"].(string))
					if e != nil || !bytes.Equal(decoded, image) || inline["mimeType"] != "image/png" {
						t.Fatal("image not sent inline")
					}
				} else if len(parts) != 1 {
					t.Fatal("unexpected image")
				}
				result := FoodPasteResult{Hours: "10:00~21:00", Summary: "가상 자료에서 읽은 안내", Menus: []FoodMenu{{Name: "가상 정식", Price: "7,000원"}, {Name: "가상 정식", Price: "99,000원"}, {Name: "없는 메뉴", Price: "1,000원"}}}
				raw := map[string]any{"candidates": []any{map[string]any{"finishReason": "STOP", "content": map[string]any{"parts": []any{map[string]string{"text": string(jsonRaw(result))}}}}}}
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(string(jsonRaw(raw)))), Request: r}, nil
			})}
			result, e := parseFoodPasteWithClient(context.Background(), syntheticFoodKey, "영업시간 10:00~21:00 가상 정식 7,000원", image, "image/png", client)
			if e != nil || calls != 1 || result.Hours != "10:00~21:00" || result.Menus[0].Price != "7,000원" {
				t.Fatal(e, result)
			}
			if !withImage && (len(result.Menus) != 2 || result.Menus[1].Price != "가격 확인 필요") {
				t.Fatal("invented text-only menu/price accepted")
			}
		})
	}
}
func TestFoodPastePermissionImageValidationAndNoAutoSave(t *testing.T) {
	a, owner, form := foodPasteFixture(t)
	member := talkMember139(a)
	var calls atomic.Int32
	a.foodPaste = func(ctx context.Context, key, text string, b []byte, mime string) (FoodPasteResult, error) {
		calls.Add(1)
		if len(b) > 0 && mime != "image/png" {
			t.Error("MIME not detected")
		}
		return FoodPasteResult{Hours: "10:00~21:00", Summary: "가상 안내", Menus: []FoodMenu{{Name: "가상 정식", Price: "7,000원"}}}, nil
	}
	before := string(jsonRaw([]any{a.state.Projects, a.state.AdminAccounts, a.state.Events, a.state.FoodDrafts, a.state.Community}))
	if w := call(a, "POST", "/nearby-food/parse-paste", form); w.Code != 401 {
		t.Fatal(w.Code)
	}
	if w := call(a, "POST", "/nearby-food/parse-paste", form, member); w.Code != 403 {
		t.Fatal(w.Code)
	}
	form.Set("csrf", "wrong")
	if w := call(a, "POST", "/nearby-food/parse-paste", form, owner); w.Code != 403 {
		t.Fatal(w.Code)
	}
	form.Set("csrf", "admin-csrf")
	if w := foodPasteMultipart(t, a, owner, form, []byte("not an image")); w.Code != 400 {
		t.Fatal(w.Code)
	}
	if w := foodPasteMultipart(t, a, owner, form, make([]byte, (8<<20)+1)); w.Code != 400 {
		t.Fatal(w.Code)
	}
	if calls.Load() != 0 {
		t.Fatal("invalid input called AI")
	}
	if w := call(a, "POST", "/nearby-food/parse-paste", form, owner); w.Code != 200 || !strings.Contains(w.Body.String(), "7,000원") {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := foodPasteMultipart(t, a, owner, form, noticePNG(t)); w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	if calls.Load() != 2 || a.state.Food.Analyses != 2 {
		t.Fatal("incorrect explicit-call count")
	}
	if after := string(jsonRaw([]any{a.state.Projects, a.state.AdminAccounts, a.state.Events, a.state.FoodDrafts, a.state.Community})); after != before {
		t.Fatal("paste auto-saved or changed business data")
	}
	a.foodPaste = func(context.Context, string, string, []byte, string) (FoodPasteResult, error) {
		return FoodPasteResult{}, errors.New("synthetic failure " + syntheticFoodKey)
	}
	if w := call(a, "POST", "/nearby-food/parse-paste", form, owner); w.Code != 502 || strings.Contains(w.Body.String(), syntheticFoodKey) {
		t.Fatal("failure/key masking")
	}
}
func TestFoodPasteRejectsConcurrentChangesAndDuplicateCall(t *testing.T) {
	a, owner, form := foodPasteFixture(t)
	started, release := make(chan struct{}), make(chan struct{})
	a.foodPaste = func(context.Context, string, string, []byte, string) (FoodPasteResult, error) {
		close(started)
		<-release
		return FoodPasteResult{Hours: "10:00~21:00"}, nil
	}
	done := make(chan int, 1)
	go func() { done <- call(a, "POST", "/nearby-food/parse-paste", form, owner).Code }()
	<-started
	if w := call(a, "POST", "/nearby-food/parse-paste", form, owner); w.Code != 409 {
		t.Fatal("duplicate AI allowed")
	}
	settings := foodTestSettings(a, "1")
	if w := call(a, "POST", "/nearby-food/settings", settings, owner); w.Code != 200 {
		t.Fatal(w.Code)
	}
	close(release)
	if code := <-done; code != 409 || a.foodBusy {
		t.Fatal("stale paste result accepted", code)
	}
}
func TestFoodPasteStoreFailurePreventsPaidCall(t *testing.T) {
	a, owner, form := foodPasteFixture(t)
	var calls int
	a.foodPaste = func(context.Context, string, string, []byte, string) (FoodPasteResult, error) {
		calls++
		return FoodPasteResult{}, nil
	}
	a.dir = filepath.Join(t.TempDir(), "blocked")
	os.WriteFile(a.dir, []byte("synthetic file"), 0600)
	w := call(a, "POST", "/nearby-food/parse-paste", form, owner)
	if w.Code != 500 || calls != 0 || a.state.Food.Analyses != 0 {
		t.Fatal("paid call without saved quota", w.Code, calls)
	}
}
