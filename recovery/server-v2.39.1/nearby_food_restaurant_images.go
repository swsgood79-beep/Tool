package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"image"
	"strings"
	"time"
)

func (a *App) selectRestaurantPhotos(parent context.Context, images []FoodRestaurantImage, previous []FoodBlogMedia) ([]FoodBlogMedia, []Photo) {
	media := make([]FoodBlogMedia, 5)
	copy(media, previous)
	ctx, cancel := context.WithTimeout(parent, 35*time.Second)
	defer cancel()
	fetch := a.foodImageFetch
	if fetch == nil {
		fetch = fetchFoodImage
	}
	seen := map[string]bool{}
	hashes := map[string]bool{}
	for _, m := range previous {
		seen[m.SourceURL] = true
		hashes[m.ImageHash] = true
	}
	var added []Photo
	position := 0
	for _, candidate := range images {
		if position >= 5 || ctx.Err() != nil {
			break
		}
		title := strings.ToLower(candidate.Title)
		bad := false
		for _, word := range []string{"로고", "배너", "광고", "쿠폰", "아이콘", "logo", "banner", "icon"} {
			if strings.Contains(title, word) {
				bad = true
			}
		}
		if bad {
			continue
		}
		for attempt, raw := range []string{candidate.URL, candidate.Thumbnail} {
			if ctx.Err() != nil {
				break
			}
			if raw == "" || !foodPublicURL(raw) || seen[raw] || attempt == 0 && candidate.Width > 0 && candidate.Width < 500 {
				continue
			}
			seen[raw] = true
			fetchCtx, stop := context.WithTimeout(ctx, 5*time.Second)
			data, _, e := fetch(fetchCtx, raw)
			stop()
			if e != nil {
				continue
			}
			cfg, _, e := image.DecodeConfig(bytes.NewReader(data))
			if e != nil || cfg.Width < 500 || cfg.Height < 150 || cfg.Width > cfg.Height*3 {
				continue
			}
			hash := fmt.Sprintf("%x", sha256.Sum256(data))
			if hashes[hash] {
				continue
			}
			hashes[hash] = true
			photo, e := a.storeFoodBlogPhoto(data, position)
			if e != nil {
				continue
			}
			if photo.Width < 500 {
				a.removeUncommittedBlogPhotos([]Photo{photo})
				continue
			}
			caption := media[position].Caption
			if len(previous) > 0 {
				caption = candidate.Title
				if caption == "" {
					caption = "식당 관련 사진"
				}
			}
			media[position] = FoodBlogMedia{Title: candidate.Title, Caption: caption, Photo: &photo, SourceURL: raw, ImageHash: hash}
			added = append(added, photo)
			position++
			break
		}
	}
	for i := range media {
		if media[i].Photo == nil {
			media[i].Title = "사진 확인 필요"
			media[i].ImageNote = "조건에 맞는 사진을 찾지 못했습니다. 사진 다시 뽑기를 사용할 수 있습니다."
		} else if i >= position {
			media[i].ImageNote = "새 사진이 부족해 기존 사진을 유지했습니다."
		}
	}
	return media, added
}
func (a *App) runRestaurantBlog(ctx context.Context, cfg FoodSettings, key, query, notes string, progress func(int)) (FoodBlogContent, FoodUsage, *FoodRestaurantEvidence, []Photo, error) {
	collect := a.foodRestaurantCollect
	if collect == nil {
		collect = collectFoodRestaurant
	}
	progress(1)
	research, e := collect(ctx, cfg, query)
	if e != nil {
		return FoodBlogContent{}, FoodUsage{}, nil, nil, e
	}
	progress(2)
	media, photos := a.selectRestaurantPhotos(ctx, research.Images, nil)
	progress(3)
	write := a.foodRestaurantWrite
	if write == nil {
		write = writeRestaurantBlog
	}
	c, usage, e := write(ctx, key, research, media, notes)
	return c, usage, &research, photos, e
}
