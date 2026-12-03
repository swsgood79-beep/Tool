package main

import (
	"context"
	"errors"
	"net/http"
	"time"
)

// A configured outbound proxy is supported only for this exact Naver image
// allowlist. Arbitrary image URLs keep the existing DNS/private-IP protection.
type foodNaverPhotoTransport struct{ base *http.Transport }

func (t foodNaverPhotoTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	if !foodPlacePhotoHost(r.URL.String()) && foodBlogHighPhoto(r.URL.String()) == "" {
		return nil, errors.New("허용된 네이버 사진 주소가 아닙니다")
	}
	return t.base.RoundTrip(r)
}
func fetchFoodRestaurantImage(parent context.Context, raw string) ([]byte, string, error) {
	if !foodPlacePhotoHost(raw) && foodBlogHighPhoto(raw) == "" {
		return fetchFoodImage(parent, raw)
	}
	probe, _ := http.NewRequest("GET", raw, nil)
	proxy, e := http.ProxyFromEnvironment(probe)
	if e != nil || proxy == nil {
		return fetchFoodImage(parent, raw)
	}
	ctx, cancel := context.WithTimeout(parent, 18*time.Second)
	defer cancel()
	transport := &http.Transport{Proxy: http.ProxyFromEnvironment}
	defer transport.CloseIdleConnections()
	client := &http.Client{Transport: foodNaverPhotoTransport{transport}, Timeout: 18 * time.Second, CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if len(via) >= 3 || !foodPlacePhotoHost(r.URL.String()) && foodBlogHighPhoto(r.URL.String()) == "" {
			return errors.New("네이버 사진 주소 이동을 확인하지 못했습니다")
		}
		return nil
	}}
	return fetchFoodImageWithClient(ctx, raw, client, 0)
}
