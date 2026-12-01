package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"testing"
	"time"
)

type food148CountingBody struct {
	Reader    io.Reader
	ReadBytes int
	Closed    bool
}

func (b *food148CountingBody) Read(p []byte) (int, error) {
	n, e := b.Reader.Read(p)
	b.ReadBytes += n
	return n, e
}
func (b *food148CountingBody) Close() error { b.Closed = true; return nil }
func TestFood148TransportCauseAndHTTPErrorDetails(t *testing.T) {
	var logs bytes.Buffer
	old := log.Writer()
	log.SetOutput(&logs)
	defer log.SetOutput(old)
	client := &http.Client{Transport: foodRoundTrip(func(r *http.Request) (*http.Response, error) {
		return nil, fmt.Errorf("synthetic TLS handshake timeout %s", syntheticFoodKey)
	})}
	_, e := foodGeminiCall(context.Background(), syntheticFoodKey, map[string]any{}, client)
	if e == nil || !strings.Contains(e.Error(), "(원인:") || !strings.Contains(e.Error(), "TLS handshake timeout") || !strings.Contains(logs.String(), "[food-gemini] request error:") || strings.Contains(logs.String(), syntheticFoodKey) || strings.Contains(e.Error(), syntheticFoodKey) {
		t.Fatal("cause discarded or secret leaked", e, logs.String())
	}
	for _, status := range []int{400, 401, 403, 404, 429, 500, 302} {
		t.Run(fmt.Sprint(status), func(t *testing.T) {
			logs.Reset()
			body := &food148CountingBody{Reader: strings.NewReader(`{"error":{"message":"synthetic unsupported model ` + syntheticFoodKey + `"}}`)}
			client := &http.Client{Transport: foodRoundTrip(func(r *http.Request) (*http.Response, error) {
				return &http.Response{StatusCode: status, Body: body, Request: r}, nil
			})}
			_, e := foodGeminiCall(context.Background(), syntheticFoodKey, map[string]any{}, client)
			if e == nil || !body.Closed || body.ReadBytes > 500 || !strings.Contains(logs.String(), fmt.Sprintf("HTTP %d response:", status)) || strings.Contains(logs.String(), syntheticFoodKey) || strings.Contains(e.Error(), syntheticFoodKey) {
				t.Fatal("error response logging failed", status, e, logs.String())
			}
			if status == 400 || status == 404 {
				if !strings.Contains(e.Error(), "synthetic unsupported model") || !strings.Contains(e.Error(), fmt.Sprintf("HTTP %d", status)) {
					t.Fatal("Google error hidden from user", e)
				}
			}
		})
	}
	logs.Reset()
	body := &food148CountingBody{Reader: strings.NewReader(strings.Repeat("x", 1500))}
	client = &http.Client{Transport: foodRoundTrip(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 400, Body: body, Request: r}, nil
	})}
	_, e = foodGeminiCall(context.Background(), syntheticFoodKey, map[string]any{}, client)
	if body.ReadBytes != 500 || !body.Closed || strings.Contains(logs.String(), strings.Repeat("x", 501)) || strings.Contains(e.Error(), strings.Repeat("x", 501)) {
		t.Fatal("error body exceeds 500 byte read budget", body.ReadBytes)
	}
}
func TestFood148TimeoutBudgetsWithoutWaiting(t *testing.T) {
	for _, test := range []struct {
		name string
		run  func(context.Context, string, FoodSettings) (FoodResearch, error)
		want time.Duration
	}{
		{"production-client", researchNearbyFood, 120 * time.Second},
		{"overall-context", func(ctx context.Context, key string, c FoodSettings) (FoodResearch, error) {
			return researchFoodWithClient(ctx, key, c, &http.Client{})
		}, 180 * time.Second},
	} {
		t.Run(test.name, func(t *testing.T) {
			old := http.DefaultTransport
			defer func() { http.DefaultTransport = old }()
			var seen []time.Duration
			http.DefaultTransport = foodRoundTrip(func(r *http.Request) (*http.Response, error) {
				deadline, ok := r.Context().Deadline()
				if !ok {
					return nil, fmt.Errorf("missing deadline")
				}
				seen = append(seen, time.Until(deadline))
				var body map[string]any
				json.NewDecoder(r.Body).Decode(&body)
				meta := `{"webSearchQueries":["synthetic"],"groundingChunks":[{"web":{"uri":"https://example.com/food","title":"synthetic"}}]}`
				raw := food147FixtureResponse("groundingMetadata", meta, body["tools"] == nil)
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(raw)), Request: r}, nil
			})
			_, e := test.run(context.Background(), syntheticFoodKey, FoodSettings{Address: "가상 주소", RadiusKM: 1, Candidates: 5})
			if e != nil || len(seen) != 2 {
				t.Fatal("two-stage call failed", seen, e)
			}
			for _, remaining := range seen {
				if remaining > test.want || remaining < test.want-3*time.Second {
					t.Fatal("wrong timeout budget", remaining, test.want)
				}
			}
		})
	}
}
