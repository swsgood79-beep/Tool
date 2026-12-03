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
		fetch = fetchFoodRestaurantImage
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
			media[position] = FoodBlogMedia{Origin: candidate.Origin, Title: candidate.Title, Caption: caption, Photo: &photo, SourceURL: raw, ImageHash: hash}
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
	media, photos := a.restaurantPreferredPhotosWithMenu(ctx, cfg, &research, nil)
	menuPhotos, menuUsage, menuNote := a.prepareRestaurantMenu(ctx, key, &research)
	if len(menuPhotos) > 0 {
		excluded := map[string]bool{}
		for _, m := range research.MenuPhotos {
			excluded[m.SourceURL] = true
		}
		duplicate := false
		for _, m := range media {
			if excluded[m.SourceURL] {
				duplicate = true
			}
		}
		if duplicate {
			filtered := []FoodRestaurantImage{}
			for _, im := range research.PhotoCandidates {
				if !excluded[im.URL] && !excluded[im.Thumbnail] {
					filtered = append(filtered, im)
				}
			}
			a.removeUncommittedBlogPhotos(photos)
			media, photos = a.selectRestaurantPhotos(ctx, filtered, nil)
		}
	}
	photos = append(photos, menuPhotos...)
	progress(3)
	write := a.foodRestaurantWrite
	if write == nil {
		write = writeRestaurantBlog
	}
	c, usage, e := write(ctx, key, research, media, notes)
	usage.Input += menuUsage.Input
	usage.Output += menuUsage.Output
	usage.Thoughts += menuUsage.Thoughts
	if e == nil {
		c.MenuPhotos = research.MenuPhotos
		c.MenuNote = menuNote
		c.MenuSection = foodMenuSection(c.Sections)
		if len(c.MenuPhotos) > 0 && len(c.Sections) > c.MenuSection {
			c.Sections[c.MenuSection].Heading = "메뉴 및 가격"
		}
	}
	research.MenuPictures = nil
	return c, usage, &research, photos, e
}

// Keep the existing five-photo post format. Collect up to ten Place candidates,
// prefer visitor photos, and fall back without making browser failures fatal.
func (a *App) restaurantPreferredPhotos(parent context.Context, cfg FoodSettings, evidence FoodRestaurantEvidence, previous []FoodBlogMedia) ([]FoodBlogMedia, []Photo) {
	return a.restaurantPreferredPhotosWithMenu(parent, cfg, &evidence, previous)
}
func (a *App) restaurantPreferredPhotosWithMenu(parent context.Context, cfg FoodSettings, evidence *FoodRestaurantEvidence, previous []FoodBlogMedia) ([]FoodBlogMedia, []Photo) {
	if a.testMode && a.foodPlacePhotoCollect == nil {
		return a.selectRestaurantPhotos(parent, evidence.Images, previous)
	}
	ctx, cancel := context.WithTimeout(parent, 60*time.Second)
	defer cancel()
	collect := a.foodPlacePhotoCollect
	if collect == nil {
		collect = collectNaverPlacePhotos
	}
	result, _ := collect(ctx, evidence.Venue)
	blogCollect := a.foodBlogPhotoCollect
	if blogCollect == nil {
		blogCollect = collectRestaurantBlogPhotos
	}
	evidence.MenuCandidates = result.MenuPhotos
	candidates := append([]FoodRestaurantImage(nil), result.Images...)
	blogTried := false
	if len(result.Images) < 3 {
		extra, _ := blogCollect(ctx, *evidence)
		candidates = append(candidates, extra...)
		blogTried = true
	}
	candidates = append(candidates, evidence.Images...)
	media, photos := a.selectRestaurantPhotos(ctx, candidates, previous)
	placeCount := 0
	for _, m := range media {
		if m.Photo != nil && strings.HasPrefix(m.Origin, "place-") {
			placeCount++
		}
	}
	// Some DOM URLs can still fail during download. Retry the blog-body fallback
	// in the remaining phase budget, keeping the original saved draft untouched.
	if placeCount < 3 && !blogTried && ctx.Err() == nil {
		extra, _ := blogCollect(ctx, *evidence)
		if len(extra) > 0 {
			candidates = append(append(append([]FoodRestaurantImage{}, result.Images...), extra...), evidence.Images...)
			replacement, newPhotos := a.selectRestaurantPhotos(ctx, candidates, previous)
			good, blogGood := 0, 0
			for _, m := range replacement {
				if m.Photo != nil {
					good++
					if m.Origin == "blog-body" {
						blogGood++
					}
				}
			}
			oldGood := 0
			for _, m := range media {
				if m.Photo != nil {
					oldGood++
				}
			}
			if good >= oldGood || good >= 3 && blogGood > 0 {
				a.removeUncommittedBlogPhotos(photos)
				media, photos = replacement, newPhotos
			} else {
				a.removeUncommittedBlogPhotos(newPhotos)
			}
		}
	}
	for i, old := range previous {
		if i < len(media) && old.Photo != nil && strings.HasPrefix(old.Origin, "place-") && !strings.HasPrefix(media[i].Origin, "place-") {
			media[i] = old
			media[i].ImageNote = "새 플레이스 사진을 찾지 못해 기존 사진을 유지했습니다."
		}
	}
	used := map[string]bool{}
	for _, m := range media {
		if m.Photo != nil {
			used[m.Photo.ID] = true
		}
	}
	kept := []Photo{}
	for _, p := range photos {
		if used[p.ID] {
			kept = append(kept, p)
		} else {
			a.removeUncommittedBlogPhotos([]Photo{p})
		}
	}
	evidence.PhotoCandidates = append([]FoodRestaurantImage(nil), candidates...)
	return media, kept
}
