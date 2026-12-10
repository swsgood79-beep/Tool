package main

import (
	"fmt"
	"net/http"
	"strings"
)

func validMachiningReportPhotoKind(s *State, kind string) bool {
	switch kind {
	case "black", "plain", "cutting":
		return true
	}
	phase, id, ok := strings.Cut(kind, ":")
	if !ok || (phase != "milling1" && phase != "milling2") || id == "" {
		return false
	}
	account := adminAccount(s, id)
	return account != nil && account.Role == "machining"
}

func (a *App) machiningReportHTTP(w http.ResponseWriter, r *http.Request, s Session) bool {
	path := r.URL.Path
	if path != "/machining-admin/report.xlsx" && path != "/machining-admin/report-photos" && path != "/machining-admin/report-photo" {
		return false
	}
	if !validAccountSession(&a.state, s) || !adminMenus(&a.state, s).Machining {
		http.Error(w, "가공 관리 권한이 필요합니다", 403)
		return true
	}
	if path == "/machining-admin/report.xlsx" {
		if r.Method != "GET" {
			http.Error(w, "조회 요청만 가능합니다", 405)
			return true
		}
		j := machiningFind(&a.state, r.URL.Query().Get("id"))
		if j == nil || j.Test && s.AccountID != "" {
			http.NotFound(w, r)
			return true
		}
		kind := machiningReportKind(j.Part)
		ph, ok := a.state.MachiningReportPhotos[kind]
		if !ok {
			http.Error(w, "대표 참고사진이 아직 등록되지 않았습니다. 대표 관리자가 ERP 연동 설정 → 가공 보고서 참고사진에서 흑색/일반 사진을 한 번 등록해 주세요.", 409)
			return true
		}
		photo, err := shippingExportPhoto(a.dir, ph)
		if err != nil {
			http.Error(w, "참고사진을 읽지 못했습니다. 참고사진 설정을 확인해 주세요", 409)
			return true
		}
		data, err := buildMachiningReport(*j, photo, func(key string) []byte {
			if ref, ok := a.state.MachiningReportPhotos[key]; ok {
				data, _ := shippingExportPhoto(a.dir, ref)
				return data
			}
			return nil
		})
		if err != nil {
			http.Error(w, err.Error(), 409)
			return true
		}
		w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="machining-completion-%s.xlsx"`, j.ID[:min(12, len(j.ID))]))
		w.Write(data)
		return true
	}
	kind := r.FormValue("kind")
	if path == "/machining-admin/report-photo" {
		if r.Method != "GET" || !validMachiningReportPhotoKind(&a.state, kind) {
			http.NotFound(w, r)
			return true
		}
		ph, ok := a.state.MachiningReportPhotos[kind]
		if !ok {
			http.NotFound(w, r)
			return true
		}
		data, err := shippingExportPhoto(a.dir, ph)
		if err != nil {
			http.NotFound(w, r)
			return true
		}
		w.Header().Set("Content-Type", "image/jpeg")
		w.Write(data)
		return true
	}
	if s.AccountID != "" {
		http.Error(w, "대표 관리자만 참고사진을 등록할 수 있습니다", 403)
		return true
	}
	message := ""
	if r.Method == "POST" {
		if !equal(r.FormValue("csrf"), s.CSRF) {
			http.Error(w, "요청 확인 실패", 403)
			return true
		}
		if !validMachiningReportPhotoKind(&a.state, kind) {
			http.Error(w, "사진 구분을 확인해 주세요", 400)
			return true
		}
		if r.MultipartForm == nil {
			http.Error(w, "사진 파일을 선택해 주세요", 400)
			return true
		}
		if len(r.MultipartForm.File["photos"]) != 1 {
			http.Error(w, "사진을 한 장 선택해 주세요", 400)
			return true
		}
		photos, err := a.uploadReducedPhotos(r, 1)
		if err != nil {
			message = err.Error()
			w.WriteHeader(400)
		} else {
			old := a.state.MachiningReportPhotos[kind]
			err = a.commitAnnouncement(func(st *State) error {
				if st.MachiningReportPhotos == nil {
					st.MachiningReportPhotos = map[string]Photo{}
				}
				st.MachiningReportPhotos[kind] = photos[0]
				return nil
			})
			if err != nil {
				a.pruneCommunityPhotos(photos)
				message = "사진 저장 실패"
				w.WriteHeader(500)
			} else {
				a.pruneCommunityPhotos([]Photo{old})
				http.Redirect(w, r, "/machining-admin/report-photos?saved=1", 303)
				return true
			}
		}
	} else if r.Method != "GET" {
		http.Error(w, "지원하지 않는 요청입니다", 405)
		return true
	}
	type slot struct {
		Kind, Label, CSRF string
		Registered        bool
	}
	newSlot := func(kind, label string) slot {
		_, registered := a.state.MachiningReportPhotos[kind]
		return slot{kind, label, s.CSRF, registered}
	}
	type worker struct {
		Name, Username string
		Slots          []slot
	}
	workers := []worker{}
	for _, account := range a.state.AdminAccounts {
		if account.Role == "machining" {
			workers = append(workers, worker{account.Name, account.Username, []slot{
				newSlot("milling1:"+account.ID, "가공 1차"),
				newSlot("milling2:"+account.ID, "가공 2차"),
			}})
		}
	}
	a.renderTemplate(w, templates, "machining-report-photos.html", map[string]any{
		"Message": message,
		"Saved":   r.URL.Query().Get("saved") == "1", "Workers": workers,
		"Common": []slot{newSlot("black", "흑색 베이스"), newSlot("plain", "일반 베이스"), newSlot("cutting", "절단 공통 설비")},
	})
	return true
}
