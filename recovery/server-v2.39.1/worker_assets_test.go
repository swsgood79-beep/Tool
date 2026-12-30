package main

import (
	"html"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"
)

func TestWorkerAssetReuse(t *testing.T) {
	a := fixture(t)
	a.state.Integration.Connection.PublicURL = fixedOrigin
	get := func(path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		a.ServeHTTP(w, httptest.NewRequest("GET", fixedOrigin+path, nil))
		return w
	}
	page := get("/work/" + a.state.Board)
	if page.Code != 200 || page.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("dynamic", page.Code)
	}
	paths := regexp.MustCompile(`(?:src|href)="(/[^"]+alphaPC=[^"]+)"`).FindAllStringSubmatch(page.Body.String(), -1)
	if len(paths) < 10 {
		t.Fatal(len(paths))
	}
	total, prior := 0, 0
	for _, m := range paths {
		path := html.UnescapeString(m[1])
		if strings.Count(path, "alphaPC=") != 1 || !strings.HasSuffix(path, "alphaPC="+releaseVersion) {
			t.Fatal("version")
		}
		w := get(path)
		if w.Code != 200 || !strings.Contains(w.Header().Get("Cache-Control"), "immutable") {
			t.Fatal(path, w.Code)
		}
		old := get(strings.Split(path, "?")[0])
		if old.Header().Get("Cache-Control") == "no-store" {
			prior++
		}
		total += w.Body.Len()
	}
	t.Log("cacheable assets", len(paths), "bytes", total, "previously no-store", prior)
}

func TestWorkerAssetStatusParity(t *testing.T) {
	a := fixture(t)
	now := time.Now()
	before := now.AddDate(0, 0, -1)
	for i := 1; i <= 600; i++ {
		p := Project{ID: int64(1000 + i), Revision: int64(i), Hidden: i%13 == 0, LegacyCompleted: i%7 == 0}
		switch i % 5 {
		case 0:
			p.Shipping.Completed = &now
		case 1:
			p.Shipping.Completed = &before
		case 2:
			p.Setting.Pending = true
		case 3:
			p.Shipping.Pending = true
		}
		a.state.Projects = append(a.state.Projects, p)
	}
	w := httptest.NewRecorder()
	start := time.Now()
	active := []int64{}
	stages := []any{}
	completed := []any{}
	shipments := []any{}
	for _, p := range a.state.Projects {
		if p.Hidden {
			continue
		}
		v := a.projectView(p)
		pending := []string{}
		if p.Setting.Pending {
			pending = append(pending, "setting")
		}
		if p.Shipping.Pending {
			pending = append(pending, "shipping")
		}
		item := map[string]any{"id": p.ID, "revision": p.Revision, "generation": p.Generation, "pending": pending}
		if v.Completed {
			completed = append(completed, item)
		} else {
			active = append(active, p.ID)
			stages = append(stages, item)
		}
		if v.CompletedToday {
			url := ""
			if v.HasSpecialInstructions {
				url = "/project-info/" + a.state.Board + "/" + fmtID(p.ID)
			}
			shipments = append(shipments, map[string]any{"project_id": p.ID, "number": p.Number, "name": p.Name, "info_url": url, "photo_count": len(v.Photos), "setting_worker": p.Setting.Worker, "shipping_worker": p.Shipping.Worker, "supplied_materials": v.SuppliedMaterials, "supplied_materials_color": v.SuppliedMaterialsColor})
		}
	}
	jsonReply(w, map[string]any{"active": active, "stages": stages, "completed_due": completed, "shipments": shipments, "date": day(time.Now()), "schedule": "복구 서버 · 수동 납기일 기준"})

	elapsed := time.Since(start)
	got := httptest.NewRecorder()
	req := httptest.NewRequest("GET", fixedOrigin+"/status/"+a.state.Board, nil)
	start = time.Now()
	a.worker(got, req)
	t.Log("601 projects, original", elapsed, "optimized", time.Since(start))
	if got.Body.String() != w.Body.String() {
		t.Fatal("status changed")
	}
}
