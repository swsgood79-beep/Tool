package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"image"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

type foodBlogImageCandidate struct {
	URL, Thumbnail string
	Width          int
}

func foodBlogNaverKeys(cfg FoodSettings) (id, secret string, legacy bool, err error) {
	// Explicit existing OpenAPI environment settings take precedence for this tool.
	if a, b := strings.TrimSpace(os.Getenv("NAVER_CLIENT_ID")), strings.TrimSpace(os.Getenv("NAVER_CLIENT_SECRET")); a != "" && b != "" {
		return a, b, true, nil
	}
	a, e := unprotect(cfg.NaverClientIDCipher)
	if e != nil {
		return "", "", false, errors.New("네이버 키를 읽지 못했습니다")
	}
	b, e := unprotect(cfg.NaverClientSecretCipher)
	if e != nil {
		return "", "", false, errors.New("네이버 키를 읽지 못했습니다")
	}
	if len(a) == 0 || len(b) == 0 {
		return "", "", false, errors.New("네이버 이미지 검색 키가 없습니다")
	}
	return string(a), string(b), false, nil
}
func searchFoodBlogImages(ctx context.Context, cfg FoodSettings, query string) ([]foodBlogImageCandidate, error) {
	id, secret, legacy, e := foodBlogNaverKeys(cfg)
	if e != nil {
		return nil, e
	}
	client := &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	return searchFoodBlogImagesWithClient(ctx, id, secret, legacy, query, client)
}
func searchFoodBlogImagesWithClient(ctx context.Context, id, secret string, legacy bool, query string, client *http.Client) ([]foodBlogImageCandidate, error) {
	q := url.Values{"query": {query}, "display": {"6"}, "sort": {"sim"}, "filter": {"large"}}
	endpoint := "https://naverapihub.apigw.ntruss.com/search/v1/image"
	if legacy {
		endpoint = "https://openapi.naver.com/v1/search/image"
	} else {
		q.Set("format", "json")
	}
	req, e := http.NewRequestWithContext(ctx, "GET", endpoint+"?"+q.Encode(), nil)
	if e != nil {
		return nil, e
	}
	if legacy {
		req.Header.Set("X-Naver-Client-Id", id)
		req.Header.Set("X-Naver-Client-Secret", secret)
	} else {
		req.Header.Set("X-NCP-APIGW-API-KEY-ID", id)
		req.Header.Set("X-NCP-APIGW-API-KEY", secret)
	}
	response, e := client.Do(req)
	if e != nil {
		return nil, errors.New("사진 검색 연결 실패")
	}
	defer response.Body.Close()
	if response.StatusCode != 200 {
		return nil, fmt.Errorf("사진 검색 HTTP %d", response.StatusCode)
	}
	raw, e := io.ReadAll(io.LimitReader(response.Body, 2*1024*1024+1))
	if e != nil || len(raw) > 2*1024*1024 {
		return nil, errors.New("사진 검색 응답 크기 오류")
	}
	var result struct {
		Items []struct {
			Link, Thumbnail string
			Width           json.RawMessage `json:"sizewidth"`
		}
	}
	var envelope map[string]json.RawMessage
	if json.Unmarshal(raw, &envelope) != nil || len(envelope["items"]) == 0 || json.Unmarshal(raw, &result) != nil || len(result.Items) > 6 {
		return nil, errors.New("사진 검색 결과 확인 실패")
	}
	out := []foodBlogImageCandidate{}
	for _, item := range result.Items {
		width, _ := strconv.Atoi(strings.Trim(string(item.Width), `"`))
		original, thumb := html.UnescapeString(item.Link), html.UnescapeString(item.Thumbnail)
		if !foodPublicURL(original) {
			original = ""
		}
		if !foodPublicURL(thumb) {
			thumb = ""
		}
		if original == "" {
			original = thumb
		}
		if original != "" {
			out = append(out, foodBlogImageCandidate{URL: original, Thumbnail: thumb, Width: width})
		}
	}
	return out, nil
}
func (a *App) storeFoodBlogPhoto(data []byte, position int) (Photo, error) {
	if len(data) > 8<<20 {
		return Photo{}, errors.New("사진8MB 초과")
	}
	config, _, e := image.DecodeConfig(bytes.NewReader(data))
	if e != nil || config.Width < 400 || config.Height < 1 || int64(config.Width)*int64(config.Height) > 16000000 {
		return Photo{}, errors.New("가로400px 이상의 적절한 사진이 아닙니다")
	}
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	file, e := writer.CreateFormFile("photos", fmt.Sprintf("블로그-사진%d.jpg", position+1))
	if e != nil {
		return Photo{}, e
	}
	file.Write(data)
	writer.Close()
	form, e := multipart.NewReader(&body, writer.Boundary()).ReadForm(9 << 20)
	if e != nil {
		return Photo{}, e
	}
	defer form.RemoveAll()
	photos, e := a.uploadReducedPhotos(&http.Request{MultipartForm: form}, 1)
	if e != nil || len(photos) != 1 {
		return Photo{}, errors.New("사진 저장 실패")
	}
	if photos[0].Width < 400 {
		a.removeUncommittedBlogPhotos(photos)
		return Photo{}, errors.New("사진이 축소 후400px 미만입니다")
	}
	return photos[0], nil
}
func (a *App) removeUncommittedBlogPhotos(photos []Photo) {
	for _, photo := range photos {
		if validPhotoID.MatchString(photo.ID) {
			_ = os.Remove(a.dir + string(os.PathSeparator) + "photos" + string(os.PathSeparator) + photo.ID)
		}
	}
}
func (a *App) populateFoodBlogImages(parent context.Context, cfg FoodSettings, original FoodBlogContent) (FoodBlogContent, []Photo) {
	var content FoodBlogContent
	_ = json.Unmarshal(jsonRaw(original), &content)
	ctx, cancel := context.WithTimeout(parent, 45*time.Second)
	defer cancel()
	search := a.foodBlogImageSearch
	if search == nil {
		search = searchFoodBlogImages
	}
	fetch := a.foodImageFetch
	if fetch == nil {
		fetch = fetchFoodImage
	}
	var mu sync.Mutex
	seen := map[string]bool{}
	hashes := map[string]bool{}
	newPhotos := []Photo{}
	for _, section := range content.Sections {
		if section.ImageHash != "" {
			hashes[section.ImageHash] = true
		}
		if section.SourceURL != "" {
			seen[section.SourceURL] = true
		}
	}
	var workers sync.WaitGroup
	for index := range content.Sections {
		workers.Add(1)
		go func(index int) {
			defer workers.Done()
			section := &content.Sections[index]
			hadPhoto := section.Photo != nil
			for _, keyword := range section.ImageKeywords {
				if ctx.Err() != nil {
					break
				}
				candidates, e := search(ctx, cfg, keyword)
				if e != nil {
					continue
				}
				for _, candidate := range candidates {
					for attempt, raw := range []string{candidate.URL, candidate.Thumbnail} {
						if raw == "" || !foodPublicURL(raw) || attempt == 0 && candidate.Width > 0 && candidate.Width < 400 {
							continue
						}
						mu.Lock()
						duplicate := seen[raw]
						if !duplicate {
							seen[raw] = true
						}
						mu.Unlock()
						if duplicate {
							continue
						}
						fetchCtx, stop := context.WithTimeout(ctx, 6*time.Second)
						data, _, e := fetch(fetchCtx, raw)
						stop()
						if e != nil {
							continue
						}
						config, _, e := image.DecodeConfig(bytes.NewReader(data))
						if e != nil || config.Width < 400 {
							continue
						}
						digest := fmt.Sprintf("%x", sha256.Sum256(data))
						mu.Lock()
						duplicate = hashes[digest]
						if !duplicate {
							hashes[digest] = true
						}
						mu.Unlock()
						if duplicate {
							continue
						}
						photo, e := a.storeFoodBlogPhoto(data, index)
						if e != nil {
							continue
						}
						section.Photo = &photo
						section.SourceURL = raw
						section.ImageHash = digest
						section.ImageNote = ""
						mu.Lock()
						newPhotos = append(newPhotos, photo)
						mu.Unlock()
						return
					}
				}
			}
			if hadPhoto {
				section.ImageNote = "새 사진을 찾지 못해 기존 사진을 유지했어요."
			} else {
				section.ImageNote = "관련 사진을 찾지 못했어요. 사진만 다시 찾기를 누르거나 원문 사진을 확인해 주세요."
			}
		}(index)
	}
	workers.Wait()
	return content, newPhotos
}
