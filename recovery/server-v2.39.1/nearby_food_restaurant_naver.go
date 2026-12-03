package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

type FoodRestaurantInfo struct {
	Name        string `json:"name"`
	RoadAddress string `json:"road_address"`
	Address     string `json:"address"`
	Category    string `json:"category"`
	Telephone   string `json:"telephone"`
	Link        string `json:"link,omitempty"`
}
type FoodRestaurantImage struct {
	Origin    string `json:"origin,omitempty"`
	URL       string `json:"url"`
	Thumbnail string `json:"thumbnail,omitempty"`
	Title     string `json:"title"`
	Width     int    `json:"width"`
}
type FoodRestaurantEvidence struct {
	MenuPhotos      []FoodBlogMedia       `json:"menu_photos,omitempty"`
	MenuFacts       []FoodMenu            `json:"menu_facts,omitempty"`
	MenuCandidates  []FoodRestaurantImage `json:"-"`
	PhotoCandidates []FoodRestaurantImage `json:"-"`
	MenuPictures    []foodMenuPicture     `json:"-"`
	Query           string                `json:"query"`
	Venue           FoodRestaurantInfo    `json:"venue"`
	Reviews         []FoodBlog            `json:"reviews"`
	Images          []FoodRestaurantImage `json:"images"`
	Warnings        []string              `json:"warnings,omitempty"`
}

func restaurantNaverClient() *http.Client {
	return &http.Client{Timeout: 12 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}
func restaurantNaverRequest(ctx context.Context, client *http.Client, cfg FoodSettings, kind string, query url.Values, out any) error {
	id, secret, openAPI, e := foodBlogNaverKeys(cfg)
	if e != nil {
		return e
	}
	endpoint := "https://naverapihub.apigw.ntruss.com/search/v1/" + kind
	if openAPI {
		endpoint = "https://openapi.naver.com/v1/search/" + kind
		if kind != "image" {
			endpoint += ".json"
		}
	} else {
		query.Set("format", "json")
	}
	r, e := http.NewRequestWithContext(ctx, "GET", endpoint+"?"+query.Encode(), nil)
	if e != nil {
		return errors.New("네이버 검색 요청을 만들지 못했습니다")
	}
	if openAPI {
		r.Header.Set("X-Naver-Client-Id", id)
		r.Header.Set("X-Naver-Client-Secret", secret)
	} else {
		r.Header.Set("X-NCP-APIGW-API-KEY-ID", id)
		r.Header.Set("X-NCP-APIGW-API-KEY", secret)
	}
	response, e := client.Do(r)
	if e != nil {
		return fmt.Errorf("네이버 %s 검색 연결을 확인해 주세요", kind)
	}
	defer response.Body.Close()
	if response.StatusCode != 200 {
		b, _ := io.ReadAll(io.LimitReader(response.Body, 300))
		detail := strings.ReplaceAll(strings.ReplaceAll(foodNaverText(string(b)), id, "[숨김]"), secret, "[숨김]")
		return fmt.Errorf("네이버 %s 검색 실패 (HTTP %d: %s)", kind, response.StatusCode, detail)
	}
	b, e := io.ReadAll(io.LimitReader(response.Body, 2<<20+1))
	if e != nil || len(b) > 2<<20 {
		return errors.New("네이버 검색 응답 크기를 확인해 주세요")
	}
	var envelope map[string]json.RawMessage
	if json.Unmarshal(b, &envelope) != nil || len(envelope["items"]) == 0 || json.Unmarshal(b, out) != nil {
		return errors.New("네이버 검색 응답 형식을 확인해 주세요")
	}
	return nil
}
func collectFoodRestaurant(ctx context.Context, cfg FoodSettings, query string) (FoodRestaurantEvidence, error) {
	return collectFoodRestaurantWithClient(ctx, cfg, query, restaurantNaverClient())
}
func collectFoodRestaurantWithClient(ctx context.Context, cfg FoodSettings, query string, client *http.Client) (FoodRestaurantEvidence, error) {
	result := FoodRestaurantEvidence{Query: query}
	var local struct {
		Items []struct{ Title, RoadAddress, Address, Category, Telephone, Link string }
	}
	var blogs struct {
		Items []struct{ Title, Description, Link string }
	}
	var images []FoodRestaurantImage
	var errs [3]error
	var wg sync.WaitGroup
	wg.Add(3)
	go func() {
		defer wg.Done()
		errs[0] = restaurantNaverRequest(ctx, client, cfg, "local", url.Values{"query": {query}, "display": {"5"}}, &local)
	}()
	go func() {
		defer wg.Done()
		errs[1] = restaurantNaverRequest(ctx, client, cfg, "blog", url.Values{"query": {query + " 후기"}, "display": {"10"}, "sort": {"sim"}}, &blogs)
	}()
	go func() { defer wg.Done(); images, errs[2] = restaurantImagesWithClient(ctx, cfg, query, client) }()
	wg.Wait()
	if errs[0] != nil {
		return result, errs[0]
	}
	if len(local.Items) == 0 || len(local.Items) > 5 {
		return result, errors.New("해당 식당을 찾지 못했습니다. 지역과 식당명을 함께 입력해 주세요")
	}
	best := -1
	score := -1
	for i, v := range local.Items {
		if strings.TrimSpace(v.Title) == "" || (v.RoadAddress == "" && v.Address == "") {
			continue
		}
		name := foodEvidenceKey(foodNaverText(v.Title))
		n := 0
		for _, word := range strings.Fields(query) {
			q := foodEvidenceKey(word)
			if q != "" && strings.Contains(name, q) {
				n += len([]rune(q)) * 3
			} else if strings.Contains(foodEvidenceKey(v.RoadAddress+v.Address), q) {
				n += len([]rune(q))
			}
		}
		if strings.Contains(foodEvidenceKey(query), name) {
			n += 50
		}
		if foodEvidenceKey(query) == name {
			n += 100
		}
		if n > score {
			best, score = i, n
		}
	}
	if best < 0 || score <= 0 {
		return result, errors.New("입력한 이름과 일치하는 식당을 확인하지 못했습니다. 지역명을 포함해 주세요")
	}
	v := local.Items[best]
	result.Venue = FoodRestaurantInfo{Name: foodNaverText(v.Title), RoadAddress: foodNaverText(v.RoadAddress), Address: foodNaverText(v.Address), Category: foodNaverText(v.Category), Telephone: foodNaverText(v.Telephone)}
	if foodSourceURL(v.Link) {
		result.Venue.Link = v.Link
	}
	if errs[1] != nil {
		return result, errs[1]
	}
	if len(blogs.Items) > 10 {
		return result, errors.New("후기 검색 결과 개수를 확인하지 못했습니다")
	}
	for _, b := range blogs.Items {
		title, description := foodNaverText(b.Title), foodNaverText(b.Description)
		if title != "" && description != "" && foodSourceURL(b.Link) {
			result.Reviews = append(result.Reviews, FoodBlog{Title: title, Description: description, URL: b.Link})
		}
	}
	if len(result.Reviews) == 0 {
		return result, errors.New("실제 후기 요약을 찾지 못해 글을 만들지 않았습니다. 식당명과 지역을 구체적으로 입력해 주세요")
	}
	result.Images = images
	if errs[2] != nil {
		result.Warnings = append(result.Warnings, "사진 검색에 실패해 본문부터 준비합니다. 사진 다시 뽑기를 사용할 수 있습니다.")
	}
	return result, nil
}
func restaurantImages(ctx context.Context, cfg FoodSettings, query string) ([]FoodRestaurantImage, error) {
	return restaurantImagesWithClient(ctx, cfg, query, restaurantNaverClient())
}
func restaurantImagesWithClient(ctx context.Context, cfg FoodSettings, query string, client *http.Client) ([]FoodRestaurantImage, error) {
	var raw struct {
		Items []struct {
			Link, Thumbnail, Title string
			Width                  json.RawMessage `json:"sizewidth"`
		}
	}
	e := restaurantNaverRequest(ctx, client, cfg, "image", url.Values{"query": {query}, "display": {"15"}, "sort": {"sim"}, "filter": {"large"}}, &raw)
	if e != nil {
		return nil, e
	}
	if len(raw.Items) > 15 {
		return nil, errors.New("사진 검색 개수를 확인해 주세요")
	}
	var out []FoodRestaurantImage
	for _, i := range raw.Items {
		var width int
		_ = json.Unmarshal(i.Width, &width)
		if width == 0 {
			var str string
			_ = json.Unmarshal(i.Width, &str)
			fmt.Sscan(str, &width)
		}
		original, thumb := strings.TrimSpace(i.Link), strings.TrimSpace(i.Thumbnail)
		if !foodPublicURL(original) {
			original = ""
		}
		if !foodPublicURL(thumb) {
			thumb = ""
		}
		if original == "" && thumb == "" {
			continue
		}
		out = append(out, FoodRestaurantImage{URL: original, Thumbnail: thumb, Title: foodNaverText(i.Title), Width: width})
	}
	return out, nil
}
