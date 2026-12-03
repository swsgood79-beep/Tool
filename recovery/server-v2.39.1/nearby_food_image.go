package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"html"
	"image"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"regexp"
	"strings"
	"time"
)

func foodPublicIP(ip netip.Addr) bool {
	ip = ip.Unmap()
	for _, raw := range []string{"192.0.0.0/24", "192.0.2.0/24", "198.51.100.0/24", "203.0.113.0/24", "198.18.0.0/15", "192.88.99.0/24", "2001:db8::/32", "2001::/32", "2002::/16"} {
		if netip.MustParsePrefix(raw).Contains(ip) {
			return false
		}
	}
	if ip.Is6() && !netip.MustParsePrefix("2000::/3").Contains(ip) {
		return false
	}
	return ip.IsGlobalUnicast() && !ip.IsPrivate() && !ip.IsLoopback() && !ip.IsLinkLocalUnicast() && !ip.IsLinkLocalMulticast() && !ip.IsUnspecified() && !(ip.Is4() && (ip.As4()[0] == 0 || ip.As4()[0] >= 224 || ip.As4()[0] == 100 && ip.As4()[1] >= 64 && ip.As4()[1] <= 127))
}
func foodImageClient() *http.Client {
	transport := &http.Transport{Proxy: nil, DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(address)
		if err != nil {
			return nil, err
		}
		ips, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
		if err != nil || len(ips) == 0 {
			return nil, errors.New("사진 주소 확인 실패")
		}
		for _, ip := range ips {
			if !foodPublicIP(ip) {
				return nil, errors.New("내부 주소는 사용할 수 없습니다")
			}
		}
		dialer := net.Dialer{Timeout: 8 * time.Second}
		return dialer.DialContext(ctx, network, net.JoinHostPort(ips[0].String(), port))
	}}
	return &http.Client{Transport: transport, Timeout: 18 * time.Second, CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if len(via) >= 3 || !foodPublicURL(r.URL.String()) {
			return errors.New("사진 주소 이동을 확인하지 못했습니다")
		}
		return nil
	}}
}

var foodMetaTag = regexp.MustCompile(`(?is)<meta\s+[^>]*>`)
var foodMetaAttr = regexp.MustCompile(`(?i)([a-z_:]+)\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s>]+))`)

func foodOGImage(body []byte, base *url.URL) string {
	for _, tag := range foodMetaTag.FindAll(body, -1) {
		attrs := map[string]string{}
		for _, m := range foodMetaAttr.FindAllStringSubmatch(string(tag), -1) {
			v := m[2]
			if v == "" {
				v = m[3]
			}
			if v == "" {
				v = m[4]
			}
			attrs[strings.ToLower(m[1])] = html.UnescapeString(v)
		}
		key := strings.ToLower(attrs["property"])
		if key == "" {
			key = strings.ToLower(attrs["name"])
		}
		if key != "og:image" && key != "twitter:image" {
			continue
		}
		u, err := url.Parse(attrs["content"])
		if err == nil {
			target := base.ResolveReference(u).String()
			if foodPublicURL(target) {
				return target
			}
		}
	}
	return ""
}
func fetchFoodImage(parent context.Context, raw string) ([]byte, string, error) {
	ctx, cancel := context.WithTimeout(parent, 20*time.Second)
	defer cancel()
	client := foodImageClient()
	defer client.CloseIdleConnections()
	return fetchFoodImageWithClient(ctx, raw, client, 0)
}
func fetchFoodImageWithClient(ctx context.Context, raw string, client *http.Client, depth int) ([]byte, string, error) {
	if !foodPublicURL(raw) {
		return nil, "", errors.New("공개 HTTPS 주소가 필요합니다")
	}
	request, err := http.NewRequestWithContext(ctx, "GET", raw, nil)
	if err != nil {
		return nil, "", err
	}
	request.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
	request.Header.Set("Referer", "https://search.naver.com/")
	if foodPlacePhotoHost(raw) {
		request.Header.Set("Referer", "https://m.place.naver.com/")
	} else if foodBlogHighPhoto(raw) != "" {
		request.Header.Set("Referer", "https://m.blog.naver.com/")
	}
	response, err := client.Do(request)
	if err != nil {
		return nil, "", err
	}
	defer response.Body.Close()
	if response.StatusCode != 200 {
		return nil, "", fmt.Errorf("photo HTTP %d", response.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, 10*1024*1024+1))
	if err != nil || len(data) > 10*1024*1024 {
		return nil, "", errors.New("사진 크기 초과")
	}
	if strings.Contains(strings.ToLower(response.Header.Get("Content-Type")), "text/html") || strings.Contains(http.DetectContentType(data), "text/html") {
		if depth > 0 || len(data) > 1024*1024 {
			return nil, "", errors.New("원문 사진을 확인하지 못했습니다")
		}
		base := response.Request.URL
		target := foodOGImage(data, base)
		if target == "" {
			return nil, "", errors.New("공개 대표 사진이 없습니다")
		}
		return fetchFoodImageWithClient(ctx, target, client, depth+1)
	}
	config, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || config.Width < 1 || config.Height < 1 || int64(config.Width)*int64(config.Height) > 40_000_000 {
		return nil, "", errors.New("사진 형식을 확인하세요")
	}
	mime := map[string]string{"jpeg": "image/jpeg", "png": "image/png", "gif": "image/gif", "webp": "image/webp"}[format]
	if mime == "" {
		return nil, "", errors.New("지원하지 않는 사진 형식")
	}
	return data, mime, nil
}

// Each fetch gets its own child timeout in fetchFoodImage, so an original
// timeout does not consume the fallback's timeout while the parent is alive.
func fetchFoodImageWithFallback(ctx context.Context, primary, thumbnail string, fetch func(context.Context, string) ([]byte, string, error)) ([]byte, string, string, error) {
	data, mime, err := fetch(ctx, primary)
	if err == nil {
		return data, mime, primary, nil
	}
	if ctx.Err() != nil || thumbnail == "" || thumbnail == primary || !foodPublicURL(thumbnail) {
		return nil, "", primary, err
	}
	data, mime, err = fetch(ctx, thumbnail)
	return data, mime, thumbnail, err
}
