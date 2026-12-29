package main

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"
)

const favoritePath = "/parts-counter/favorites"
const favoritePartJSON = `{"name":"  M8 볼트  ","part":{"shape":"bolt","d1":13,"d2":8,"d3":40,"d4":5.5,"color":"#94a3b8"}}`
const favoriteBinJSON = `{"name":"파란 부품함","bin":{"wb":210,"lb":350,"wt":245,"lt":385,"H":180,"isTapered":true}}`

func favoriteForm(raw string) url.Values {
	return url.Values{"csrf": {"admin-csrf"}, "favorite": {raw}}
}

func TestPartsCounterFavoritesAccess(t *testing.T) {
	a := fixture(t)
	owner := adminCookie(a)
	worker := "/parts-counter/" + a.state.Board + "/favorites"
	if w := call(a, "GET", favoritePath, nil); w.Code != 303 {
		t.Fatal(w.Code)
	}
	if w := call(a, "GET", worker, nil); w.Code != 200 || strings.TrimSpace(w.Body.String()) != `{"favorites":[]}` {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := call(a, "GET", "/parts-counter/wrong/favorites", nil, owner); w.Code != 404 {
		t.Fatal(w.Code)
	}
	if w := call(a, "POST", worker, favoriteForm(favoritePartJSON), owner); w.Code != 405 {
		t.Fatal(w.Code)
	}
	if w := call(a, "POST", favoritePath, favoriteForm(favoritePartJSON)); w.Code != 401 {
		t.Fatal(w.Code)
	}
	bad := favoriteForm(favoritePartJSON)
	bad.Set("csrf", a.state.Board)
	if w := call(a, "POST", favoritePath, bad, owner); w.Code != 403 {
		t.Fatal(w.Code)
	}
	a.state.AdminAccounts = append(a.state.AdminAccounts, AdminAccount{ID: "limited", Enabled: true, Role: "admin", Revision: 1, Menus: &AdminMenus{}})
	limited := memberInspectorCookie(a, "limited")
	bad.Set("csrf", a.sessions[hashToken(limited.Value)].CSRF)
	if w := call(a, "POST", favoritePath, bad, limited); w.Code != 403 {
		t.Fatal(w.Code)
	}
	if len(a.state.PartsCounterFavorites) != 0 {
		t.Fatal("unauthorized write")
	}
}

func TestPartsCounterFavoritesInput(t *testing.T) {
	a := fixture(t)
	owner := adminCookie(a)
	for _, raw := range []string{
		`{}`, favoritePartJSON + `{}`,
		strings.Replace(favoritePartJSON, "  M8 볼트  ", "  ", 1),
		strings.Replace(favoritePartJSON, "M8 볼트", strings.Repeat("부", 81), 1),
		strings.Replace(favoritePartJSON, "bolt", "other", 1),
		strings.Replace(favoritePartJSON, "#94a3b8", "bad", 1),
		strings.Replace(favoritePartJSON, "5.5", "0", 1),
		strings.Replace(favoritePartJSON, `"d2":8`, `"d2":14`, 1),
		strings.Replace(favoritePartJSON, `"part":`, `"count":500,"part":`, 1),
		strings.Replace(favoriteBinJSON, `"H":180`, `"H":180,"fillH":60`, 1),
		strings.Replace(favoriteBinJSON, "245", "0", 1),
		strings.Replace(favoriteBinJSON, "210", "-1", 1),
		strings.Replace(favoriteBinJSON, "180", "10001", 1),
		favoritePartJSON[:len(favoritePartJSON)-1] + "," + favoriteBinJSON[strings.Index(favoriteBinJSON, `"bin"`):],
	} {
		if w := call(a, "POST", favoritePath, favoriteForm(raw), owner); w.Code != 400 {
			t.Fatalf("accepted invalid record %s (%d)", raw, w.Code)
		}
	}
	if len(a.state.PartsCounterFavorites) != 0 {
		t.Fatal("invalid data persisted")
	}
}

func TestPartsCounterFavoritesLifecycle(t *testing.T) {
	a := fixture(t)
	owner := adminCookie(a)
	post := func(raw string, code int) counterFavoritesReply {
		t.Helper()
		w := call(a, "POST", favoritePath, favoriteForm(raw), owner)
		if w.Code != code {
			t.Fatal(w.Code, w.Body.String())
		}
		var got counterFavoritesReply
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		return got
	}
	before := snapshotHash(a.state)
	first := post(favoritePartJSON, 200)
	if len(first.Favorites) != 1 || first.SavedID == "" || first.Favorites[0].ID != first.SavedID || first.Favorites[0].Name != "M8 볼트" || first.Favorites[0].Revision != 1 || before == snapshotHash(a.state) {
		t.Fatal(first)
	}
	post(strings.Replace(favoritePartJSON, "M8", "m8", 1), 409)
	second := post(favoriteBinJSON, 200)
	if len(second.Favorites) != 2 || second.SavedID == first.SavedID || second.Favorites[1].Bin.H != 180 {
		t.Fatal(second)
	}
	wrong := second.Favorites[1]
	wrong.ID = first.SavedID
	post(string(jsonRaw(wrong)), 409)
	edit := first.Favorites[0]
	edit.Name = "M8 × 50"
	edit.Part.D3 = 50
	updated := post(string(jsonRaw(edit)), 200)
	if updated.SavedID != edit.ID || updated.Favorites[0].Revision != 2 || updated.Favorites[0].Part.D3 != 50 {
		t.Fatal(updated)
	}
	edit.Part.D3 = 60
	post(string(jsonRaw(edit)), 409)
	reopened, err := newApp(a.dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range []*httptest.ResponseRecorder{
		call(reopened, "GET", favoritePath, nil, adminCookie(reopened)),
		call(reopened, "GET", "/parts-counter/"+reopened.state.Board+"/favorites", nil),
	} {
		want := counterFavoritesReply{Favorites: updated.Favorites}
		if w.Code != 200 || strings.TrimSpace(w.Body.String()) != string(jsonRaw(want)) {
			t.Fatal(w.Code, w.Body.String())
		}
	}
}

func TestPartsCounterFavoritesBackup(t *testing.T) {
	a, err := newApp(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	cookie := adminCookie(a)
	if w := call(a, "POST", favoritePath, favoriteForm(favoriteBinJSON), cookie); w.Code != 200 || backupEmpty(a.state) {
		t.Fatal(w.Code)
	}
	if w := call(a, "POST", "/backup/key", url.Values{"csrf": {"admin-csrf"}}, cookie); w.Code >= 400 {
		t.Fatal(w.Code)
	}
	dir := t.TempDir()
	ctx := context.Background()
	path, err := buildPortableFile(ctx, a.dir, dir, a.state, nil)
	if err != nil {
		t.Fatal(err)
	}
	v, err := verifyPortableFile(ctx, path, dir, a.state.Integration.Backup.Key, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	fresh, err := newApp(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err = fresh.applyVerifiedPortable(v); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(a.state.PartsCounterFavorites, fresh.state.PartsCounterFavorites) {
		t.Fatal("favorites lost during backup")
	}
	if err = fresh.applyVerifiedPortable(v); err == nil {
		t.Fatal("restored over a nonempty favorites list")
	}
}

func TestPartsCounterFavoritesConcurrentUpdate(t *testing.T) {
	a := fixture(t)
	owner := adminCookie(a)
	if w := call(a, "POST", favoritePath, favoriteForm(favoriteBinJSON), owner); w.Code != 200 {
		t.Fatal(w.Code)
	}
	current := a.state.PartsCounterFavorites[0]
	codes := make(chan int, 2)
	for _, name := range []string{"A", "B"} {
		go func(record partsCounterFavorite, newName string) {
			record.Name = newName
			codes <- call(a, "POST", favoritePath, favoriteForm(string(jsonRaw(record))), owner).Code
		}(current, name)
	}
	first, second := <-codes, <-codes
	if min(first, second) != 200 || max(first, second) != 409 || a.state.PartsCounterFavorites[0].Revision != 2 {
		t.Fatal("expected one accepted update and one stale update", first, second)
	}
}

func TestPartsCounterFavoritesPartShapes(t *testing.T) {
	for _, p := range []counterPart{
		{"cylinder", 35, 0, 18.5, 0, "#d96b1f"},
		{"cylinder", 35, 19, 18.5, 0, "#d96b1f"},
		{"box", 25, 20, 15, 0, "#3b82f6"},
		{"box", 25, 20, 15, 1.5, "#3b82f6"},
		{"nut", 17, 10, 8, 0, "#64748b"},
		{"bolt", 13, 8, 40, 5.5, "#94a3b8"},
	} {
		if !p.valid() {
			t.Fatal("invalidated supported part", p)
		}
		switch p.Shape {
		case "box":
			p.D4 = p.D2 / 2
		case "bolt":
			p.D2 = p.D1 + 1
		default:
			p.D2 = p.D1
		}
		if p.valid() {
			t.Fatal("allowed impossible dimensions", p)
		}
	}
}

func TestPartsCounterFavoritesCommitFailure(t *testing.T) {
	a := fixture(t)
	a.state.LegacyHashes["projects-v2.dat"] = "conflicting source"
	w := call(a, "POST", favoritePath, favoriteForm(favoritePartJSON), adminCookie(a))
	if w.Code != 500 || len(a.state.PartsCounterFavorites) != 0 || strings.Contains(w.Body.String(), a.dir) {
		t.Fatal("failed write affected state or exposed details", w.Code, w.Body.String())
	}
}
