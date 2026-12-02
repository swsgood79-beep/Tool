package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

type FoodBlog struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	URL         string `json:"url"`
}
type FoodImage struct {
	URL       string `json:"url"`
	Thumbnail string `json:"thumbnail"`
	Title     string `json:"title"`
}

var foodHTMLTags = regexp.MustCompile(`(?s)<[^>]*>`)

func foodNaverText(s string) string {
	s = html.UnescapeString(s)
	s = foodHTMLTags.ReplaceAllString(s, "")
	return strings.Join(strings.Fields(html.UnescapeString(s)), " ")
}
func foodRegion(address string) string {
	var region []string
	short := map[string]bool{"서울": true, "부산": true, "대구": true, "인천": true, "광주": true, "대전": true, "울산": true, "세종": true, "경기": true, "강원": true, "충북": true, "충남": true, "전북": true, "전남": true, "경북": true, "경남": true, "제주": true}
	for _, part := range strings.Fields(address) {
		if part == "대한민국" {
			continue
		}
		ok := short[part]
		for _, suffix := range []string{"시", "군", "구", "읍", "면", "동", "가", "도"} {
			if strings.HasSuffix(part, suffix) {
				ok = true
			}
		}
		if !ok {
			break
		}
		region = append(region, part)
	}
	return strings.Join(region, " ")
}

// Search scope expands administrative names; it is not a kilometre distance filter.
func foodSearchRegion(address string, radius float64) string {
	parts := strings.Fields(foodRegion(address))
	if len(parts) == 0 {
		return ""
	}
	var parents, neighborhoods []string
	for i, part := range parts {
		local := strings.HasSuffix(part, "동") || strings.HasSuffix(part, "읍") || strings.HasSuffix(part, "면") || strings.HasSuffix(part, "가")
		if local {
			neighborhoods = append(neighborhoods, part)
			continue
		}
		province := i == 0 && (strings.HasSuffix(part, "도") || strings.HasSuffix(part, "광역시") || strings.HasSuffix(part, "특별시") || strings.HasSuffix(part, "특별자치시") || len([]rune(part)) == 2)
		if !province {
			parents = append(parents, part)
		}
	}
	if radius > 10 {
		var upper []string
		for _, part := range parts {
			if strings.HasSuffix(part, "동") || strings.HasSuffix(part, "읍") || strings.HasSuffix(part, "면") || strings.HasSuffix(part, "가") {
				break
			}
			upper = append(upper, part)
		}
		return strings.Join(upper, " ")
	}
	if len(parents) == 0 {
		parents = parts[:1]
	}
	if radius <= 3 {
		parents = append(parents, neighborhoods...)
	}
	return strings.Join(parents, " ")
}

var foodExplicitLocality = regexp.MustCompile(`[가-힣]{2,}(?:특별자치시|광역시|특별시|읍|면|동|구|군|시|도|역)(?:에서|의|근처|주변|맛집|\s|$)`)

func foodCriteriaHasLocation(criteria, address string) bool {
	if strings.TrimSpace(criteria) == "" {
		return false
	}
	// Common suffixless locality names; other places can be written with 동/읍/면/구.
	for _, name := range []string{"정관", "일광", "해운대"} {
		if strings.Contains(criteria, name) {
			return true
		}
	}
	if foodExplicitLocality.MatchString(criteria) {
		return true
	}
	for _, part := range strings.Fields(foodRegion(address)) {
		name := strings.TrimRight(part, "동읍면구군시도")
		if len([]rune(name)) >= 2 && strings.Contains(criteria, name) {
			return true
		}
	}
	return false
}
func foodTargetNames(raw string) ([]string, error) {
	var result []string
	seen := map[string]bool{}
	for _, v := range strings.FieldsFunc(raw, func(r rune) bool { return r == ',' || r == '，' || r == '\n' }) {
		v = strings.TrimSpace(v)
		if v == "" || seen[v] {
			continue
		}
		if !foodPlain(v, 100) {
			return nil, errors.New("식당명은100자이내로입력해주세요")
		}
		seen[v] = true
		result = append(result, v)
	}
	if len(result) > 5 {
		return nil, errors.New("직접 지정 식당은 최대5곳입니다")
	}
	return result, nil
}
func foodNameKey(s string) string {
	return strings.ToLower(strings.Join(strings.Fields(foodNaverText(s)), ""))
}
func foodNaverRequest(ctx context.Context, client *http.Client, id, secret, path string, q url.Values, out any) error {
	params := make(url.Values, len(q)+1)
	for key, values := range q {
		params[key] = append([]string(nil), values...)
	}
	q = params
	q.Set("format", "json")
	req, e := http.NewRequestWithContext(ctx, "GET", "https://naverapihub.apigw.ntruss.com/search/v1/"+path+"?"+q.Encode(), nil)
	if e != nil {
		return errors.New("네이버 검색 요청을 구성하지 못했습니다")
	}
	req.Header.Set("X-NCP-APIGW-API-KEY-ID", id)
	req.Header.Set("X-NCP-APIGW-API-KEY", secret)
	resp, e := client.Do(req)
	if e != nil {
		return errors.New("네이버 검색 연결에 실패했습니다. 인터넷 연결을 확인해 주세요")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		snippet, _ := io.ReadAll(io.LimitReader(resp.Body, 300))
		detail := strings.ToValidUTF8(string(snippet), "�")
		for _, credential := range []string{id, secret} {
			if credential != "" {
				detail = strings.ReplaceAll(detail, credential, "[API 키 숨김]")
			}
		}
		detail = strings.TrimSpace(detail)
		if detail == "" {
			detail = "응답 본문 없음"
		}
		message := fmt.Sprintf("네이버 %s 조회에 실패했습니다", path)
		switch resp.StatusCode {
		case 401, 403:
			message = "네이버 API HUB Client ID·Secret 및 지역·블로그·이미지 검색 API 사용 설정을 확인해 주세요"
		case 429:
			message = "네이버 검색 API 사용 한도에 도달했습니다"
		}
		return fmt.Errorf("%s (HTTP %d: %s)", message, resp.StatusCode, detail)
	}
	data, e := io.ReadAll(io.LimitReader(resp.Body, 2*1024*1024+1))
	if e != nil || len(data) > 2*1024*1024 {
		return errors.New("네이버 검색 응답이 중단되거나 너무 큽니다")
	}
	var envelope map[string]json.RawMessage
	if json.Unmarshal(data, &envelope) != nil || len(envelope["items"]) == 0 || envelope["errorCode"] != nil {
		return errors.New("네이버 검색 응답의 결과 목록을 확인하지 못했습니다")
	}
	if json.Unmarshal(data, out) != nil {
		return errors.New("네이버 검색 응답 형식이 올바르지 않습니다")
	}
	return nil
}
func collectNaverFood(ctx context.Context, cfg FoodSettings, client *http.Client) (FoodResearch, error) {
	var out FoodResearch
	id, e := unprotect(cfg.NaverClientIDCipher)
	if e != nil || len(id) == 0 {
		return out, errors.New("네이버 Client ID를 설정에 저장해 주세요")
	}
	secret, e := unprotect(cfg.NaverClientSecretCipher)
	if e != nil || len(secret) == 0 {
		return out, errors.New("네이버 Client Secret을 설정에 저장해 주세요")
	}
	region := foodSearchRegion(cfg.Address, cfg.RadiusKM)
	if region == "" {
		return out, errors.New("기준 주소에 시·군·구 및 읍·면·동을 입력해 주세요")
	}
	keywords := strings.TrimSpace(cfg.Criteria)
	if keywords == "" {
		keywords = cfg.Keywords
	}
	if keywords == "" {
		keywords = "점심 맛집"
	}
	targets, e := foodTargetNames(cfg.TargetNames)
	if e != nil {
		return out, e
	}
	query := region + " " + keywords
	if foodCriteriaHasLocation(cfg.Criteria, cfg.Address) {
		query = strings.TrimSpace(cfg.Criteria)
	}
	queries := []string{query}
	if len(targets) > 0 {
		queries = nil
		for _, name := range targets {
			targetRegion := region
			if foodCriteriaHasLocation(cfg.Criteria, cfg.Address) {
				targetRegion = strings.TrimSpace(cfg.Criteria)
			}
			queries = append(queries, targetRegion+" "+name)
		}
	}
	seen := map[string]bool{}
	missing := 0
	for qi, query := range queries {
		display := "5"
		if len(targets) > 0 {
			display = "1"
		}
		var result struct {
			Items []struct{ Title, Link, Category, Address, RoadAddress string }
		}
		if e := foodNaverRequest(ctx, client, string(id), string(secret), "local", url.Values{"query": {query}, "display": {display}, "sort": {"comment"}}, &result); e != nil {
			return out, e
		}
		maxItems := 5
		if len(targets) > 0 {
			maxItems = 1
		}
		if len(result.Items) > maxItems {
			return out, errors.New("네이버 지역 검색 결과 수가 예상 범위를 초과했습니다")
		}
		before := len(out.Venues)
		for _, item := range result.Items {
			name, address, category := foodNaverText(item.Title), foodNaverText(item.RoadAddress), foodNaverText(item.Category)
			if address == "" {
				address = foodNaverText(item.Address)
			}
			if name == "" || address == "" || !foodPlain(name, 120) || !foodPlain(address, 250) || !foodPlain(category, 250) {
				continue
			}
			if len(targets) > 0 && !strings.Contains(foodNameKey(name), foodNameKey(targets[qi])) {
				continue
			}
			identity := name + "\x00" + address
			if seen[identity] {
				continue
			}
			seen[identity] = true
			link := strings.TrimSpace(html.UnescapeString(item.Link))
			title := "네이버 지역검색 · " + name
			if !foodSourceURL(link) {
				link = "https://map.naver.com/p/search/" + url.PathEscape(name+" "+address)
				title = "네이버 지도 검색 · " + name
			}
			index := len(out.Sources)
			out.Sources = append(out.Sources, FoodSource{Title: title, URL: link})
			out.Venues = append(out.Venues, FoodVenue{Name: name, Address: address, Category: category, NaverLink: link, SourceIndices: []int{index}, Hours: "방문 전 확인", Distance: "네이버 지역 검색 결과 · 실제 위치 확인"})
			if len(out.Venues) >= cfg.Candidates {
				break
			}
		}
		if len(out.Venues) == before {
			missing++
		}
		if len(out.Venues) >= cfg.Candidates {
			break
		}
	}
	if len(out.Venues) == 0 {
		return out, errors.New("네이버에서 조건에 맞는 식당을 확인하지 못했습니다. Gemini는 호출하지 않았습니다")
	}
	for i := range out.Venues {
		v := &out.Venues[i]
		for _, search := range []struct {
			suffix, count string
			max           int
		}{{" 메뉴 가격", "15", 15}, {" 영업시간", "5", 5}} {
			var blogs struct {
				Items []struct{ Title, Description, Link string }
			}
			query := `"` + strings.ReplaceAll(v.Name, `"`, "") + `"` + search.suffix
			if e := foodNaverRequest(ctx, client, string(id), string(secret), "blog", url.Values{"query": {query}, "display": {search.count}, "sort": {"sim"}}, &blogs); e != nil {
				return out, e
			}
			if len(blogs.Items) > search.max {
				return out, errors.New("네이버 블로그 결과 수를 확인하지 못했습니다")
			}
			for _, b := range blogs.Items {
				link := html.UnescapeString(b.Link)
				title, desc := foodNaverText(b.Title), foodNaverText(b.Description)
				if !foodSourceURL(link) || !foodPlain(title, 250) || !foodPlain(desc, 3000) {
					continue
				}
				duplicate := false
				for _, old := range v.Blogs {
					if old.URL == link && old.Description == desc {
						duplicate = true
						break
					}
				}
				if duplicate {
					continue
				}
				v.Blogs = append(v.Blogs, FoodBlog{Title: title, Description: desc, URL: link})
				v.SourceIndices = append(v.SourceIndices, len(out.Sources))
				out.Sources = append(out.Sources, FoodSource{Title: title, URL: link})
			}
		}
		var images struct {
			Items []struct{ Title, Link, Thumbnail string }
		}
		if e := foodNaverRequest(ctx, client, string(id), string(secret), "image", url.Values{"query": {v.Name + " 음식"}, "display": {"3"}, "sort": {"sim"}, "filter": {"large"}}, &images); e != nil {
			return out, e
		}
		if len(images.Items) > 3 {
			return out, errors.New("네이버 이미지 결과 수를 확인하지 못했습니다")
		}
		for _, im := range images.Items {
			link, thumb := html.UnescapeString(im.Link), html.UnescapeString(im.Thumbnail)
			if !foodPublicURL(thumb) {
				thumb = ""
			}
			if !foodPublicURL(link) {
				link = thumb
			}
			if link == "" {
				continue
			}
			title := foodNaverText(im.Title)
			if !foodPlain(title, 250) {
				title = "사진 후보"
			}
			v.PhotoCandidates = append(v.PhotoCandidates, FoodImage{URL: link, Thumbnail: thumb, Title: title})
		}
		if len(v.PhotoCandidates) > 0 {
			v.PhotoURL = v.PhotoCandidates[0].URL
			v.PhotoThumbnail = v.PhotoCandidates[0].Thumbnail
		}
	}
	out.DataNote = fmt.Sprintf("네이버 지역·블로그·이미지 검색 · %s · 조건: %s · %d곳. 검색 결과이며 실제 거리·영업·가격·사진은 원문과 미리보기에서 확인하세요.", strings.Join(queries, " / "), keywords, len(out.Venues))
	if len(targets) > 0 {
		out.DataNote += fmt.Sprintf(" 직접 지정 식당만 조회 · 미확인 %d곳.", missing)
	}
	return out, nil
}
func researchNearbyFood(ctx context.Context, key string, cfg FoodSettings) (FoodResearch, error) {
	ctx, cancel := context.WithTimeout(ctx, 240*time.Second)
	defer cancel()
	naver := &http.Client{Timeout: 20 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	gemini := &http.Client{Timeout: 120 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	return researchNaverFoodWithScrape(ctx, key, cfg, naver, gemini, scrapeNaverPlace, 2200*time.Millisecond)
}
