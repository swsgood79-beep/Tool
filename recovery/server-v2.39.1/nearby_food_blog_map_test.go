package main

import (
	"bytes"
	"net/url"
	"strings"
	"testing"
)

func TestBlogMap163SavedAddressAndEscaping(t *testing.T) {
	for _, v := range []*FoodRestaurantInfo{nil, {}, {Name: "식당만"}, {Address: "주소만"}} {
		if foodBlogLocation(v) != nil {
			t.Fatal("guessed missing location")
		}
	}
	v := &FoodRestaurantInfo{Name: `가상 & 식당 <test>`, RoadAddress: "가상시 도로로 10", Address: "다른시 지번동1"}
	m := foodBlogLocation(v)
	embed, e := url.Parse(m["Embed"])
	if e != nil || embed.Host != "maps.google.com" || embed.Query().Get("q") != v.Name+" "+v.RoadAddress || embed.Query().Get("output") != "embed" {
		t.Fatal(m)
	}
	var b bytes.Buffer
	if e := templates.ExecuteTemplate(&b, "food-blog-map", v); e != nil {
		t.Fatal(e)
	}
	html := b.String()
	if strings.Contains(html, "<test>") || strings.Contains(html, "hidden") || !strings.Contains(html, `loading="eager"`) || strings.Contains(html, "다른시") || strings.Contains(html, "ZgotmplZ") {
		t.Fatal("bad or hidden map", html)
	}
	v.RoadAddress = ""
	if !strings.Contains(foodBlogLocation(v)["Query"], v.Address) {
		t.Fatal("jibun fallback missing")
	}
}
func TestBlogMap163ExistingPostNoGenerationOrDataChange(t *testing.T) {
	a := fixture(t)
	owner := adminCookie(a)
	e := restaurantSyntheticEvidence()
	c := restaurantSyntheticContent(e, make([]FoodBlogMedia, 5))
	a.state.Community = append(a.state.Community, CommunityPost{ID: "map-existing", Title: c.Title, Category: "daily", Food: &FoodArticle{Blog: &c}})
	before := jsonRaw(a.state)
	for _, path := range []string{"/community-admin/map-existing", "/community/" + a.state.Board + "/map-existing"} {
		w := call(a, "GET", path, nil, owner)
		body := w.Body.String()
		if w.Code != 200 || strings.Count(body, `class="food-map"`) != 1 || !strings.Contains(body, "가상시") || !strings.Contains(body, `src="https://maps.google.com/maps?`) || !strings.Contains(body, "Google 지도에서 열기") {
			t.Fatal(w.Code, body)
		}
		if !strings.Contains(w.Header().Get("Content-Security-Policy"), "frame-src 'self' https://maps.google.com") {
			t.Fatal("CSP blocks maps")
		}
	}
	if !bytes.Equal(before, jsonRaw(a.state)) {
		t.Fatal("view changed stored post")
	}
}
