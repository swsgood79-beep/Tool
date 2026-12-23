package main

import (
	"net/http"
	"strings"
)

// A worker may only stage photos for an active order awaiting inspection.
// Completed split lots have their own independent shipment upload pages.
func (p Project) CanStageShippingPhotos() bool {
	if p.Hidden || p.LegacyCompleted || p.Shipping.Completed != nil || p.DeliveryClosedAt != nil {
		return false
	}
	if len(p.DeliveryLots) == 0 {
		return true
	}
	for _, lot := range p.DeliveryLots {
		if lot.Inspection.Completed == nil {
			return true
		}
	}
	return false
}

func uploadPhotoTarget(s *State, p Project, worker bool) ([]Photo, []string, string) {
	if !worker {
		return earlyShippingPhotos(s, p)
	}
	// Never append to an earlier approved lot still awaiting final archiving.
	if d := earlyShippingDraft(s, p.ID); d != nil {
		return d.Photos, d.UploadKeys, ""
	}
	return nil, nil, ""
}
func uploadPhotoRevision(s *State, p Project, worker bool) string {
	if !worker {
		return earlyShippingRevision(s, p)
	}
	photos, _, _ := uploadPhotoTarget(s, p, true)
	return digest(jsonRaw([]any{"worker-draft", p.ID, p.Generation, p.Number, p.DeliveryGroup, p.DeliveryLots, photos}))
}
func (a *App) workerEarlyPhotosHTTP(w http.ResponseWriter, r *http.Request) bool {
	if !strings.HasPrefix(r.URL.Path, "/work/") {
		return false
	}
	path := strings.Split(strings.TrimPrefix(r.URL.Path, "/work/"), "/")
	if len(path) < 2 || path[1] != "shipping-early" {
		return false
	}
	board := a.state.Board
	if board == "" || !equal(path[0], board) || len(path) < 3 || len(path) > 5 {
		http.NotFound(w, r)
		return true
	}
	p := a.state.project(number(path[2]))
	if p == nil || p.ID <= 0 || path[2] != fmtID(p.ID) || p.Hidden {
		http.NotFound(w, r)
		return true
	}
	if !p.CanStageShippingPhotos() {
		if r.Method == "GET" && len(path) == 3 {
			http.Redirect(w, r, "/shipping-records/"+board+"?pending=1", 303)
		} else {
			http.Error(w, "검사 상태가 바뀌었습니다. 출하기록을 확인해 주세요.", 400)
		}
		return true
	}
	base := "/work/" + board + "/shipping-early/" + path[2]
	if r.Method == "POST" && len(path) == 4 && path[3] == "save" {
		if !equal(r.PostFormValue("csrf"), board) {
			http.Error(w, "작업자 화면을 다시 열어 주세요.", 403)
			return true
		}
		if err := a.saveEarlyShippingPhotos(*p, r, true); err != nil {
			http.Error(w, err.Error(), 400)
			return true
		}
		if strings.Contains(r.Header.Get("Accept"), "application/json") {
			jsonReply(w, map[string]any{"ok": true, "next": base + "?saved=1"})
		} else {
			http.Redirect(w, r, base+"?saved=1", 303)
		}
		return true
	}
	photos, _, _ := uploadPhotoTarget(&a.state, *p, true)
	if r.Method == "GET" && len(path) == 5 && path[3] == "photo" {
		a.photo(w, r, photos, path[4])
		return true
	}
	if r.Method != "GET" || len(path) != 3 {
		http.NotFound(w, r)
		return true
	}
	a.render(w, "shipping-early.html", map[string]any{
		"WorkerEarly": true, "Board": board, "WorkerURL": "/work/" + board, "CSRF": board,
		"Project": *p, "Base": base, "Photos": photos, "CanAdd": len(photos) < shippingPhotoLimit,
		"Revision": uploadPhotoRevision(&a.state, *p, true), "UploadKey": token(), "Saved": r.URL.Query().Get("saved") == "1",
	})
	return true
}
