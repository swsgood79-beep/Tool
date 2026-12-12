package main

import (
	"embed"
	"mime"
	"net/http"
	"strings"
	"unicode"
)

//go:embed embedded/machining-report-process/*.jpg
var machiningReportDefaultPhotos embed.FS

func machiningReportFilename(part string) string {
	name := strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || strings.ContainsRune(`<>:"/\|?*`, r) {
			return '_'
		}
		return r
	}, strings.TrimSpace(part))
	for i := range name {
		if i >= 240 {
			name = name[:i]
			break
		}
	}
	name = strings.TrimRight(name, " .")
	if name == "" {
		name = "machining-completion"
	}
	stem, _, _ := strings.Cut(name, ".")
	switch strings.ToUpper(strings.TrimRight(stem, " ")) {
	case "CON", "PRN", "AUX", "NUL", "CONIN$", "CONOUT$",
		"COM1", "COM2", "COM3", "COM4", "COM5", "COM6", "COM7", "COM8", "COM9", "COM¹", "COM²", "COM³",
		"LPT1", "LPT2", "LPT3", "LPT4", "LPT5", "LPT6", "LPT7", "LPT8", "LPT9", "LPT¹", "LPT²", "LPT³":
		name = "_" + name
	}
	return name + ".xlsx"
}

func (a *App) machiningReportPhoto(kind string) ([]byte, error) {
	if photo, ok := a.state.MachiningReportPhotos[kind]; ok {
		return shippingExportPhoto(a.dir, photo)
	}
	return machiningReportDefaultPhotos.ReadFile("embedded/machining-report-process/" + kind + ".jpg")
}

func validMachiningReportPhotoKind(kind string) bool {
	if kind == "black" || kind == "plain" {
		return true
	}
	for _, process := range machiningReportProcesses {
		if process.key == kind {
			return true
		}
	}
	return false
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
			data, _ := a.machiningReportPhoto(key)
			return data
		})
		if err != nil {
			http.Error(w, err.Error(), 409)
			return true
		}
		w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
		w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": machiningReportFilename(j.Part)}))
		w.Write(data)
		return true
	}
	kind := r.FormValue("kind")
	if path == "/machining-admin/report-photo" {
		if r.Method != "GET" || !validMachiningReportPhotoKind(kind) {
			http.NotFound(w, r)
			return true
		}
		data, err := a.machiningReportPhoto(kind)
		if err != nil {
			http.NotFound(w, r)
			return true
		}
		w.Header().Set("Cache-Control", "private, no-store")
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
		if !validMachiningReportPhotoKind(kind) {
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
		Kind, Label, CSRF   string
		Registered, Default bool
	}
	newSlot := func(kind, label string) slot {
		_, registered := a.state.MachiningReportPhotos[kind]
		return slot{kind, label, s.CSRF, registered, !registered && kind != "black" && kind != "plain"}
	}
	processes := make([]slot, 0, len(machiningReportProcesses))
	for _, process := range machiningReportProcesses {
		processes = append(processes, newSlot(process.key, process.label))
	}
	a.renderTemplate(w, templates, "machining-report-photos.html", map[string]any{
		"Message":    message,
		"Saved":      r.URL.Query().Get("saved") == "1",
		"BasePhotos": []slot{newSlot("black", "흑색 베이스"), newSlot("plain", "일반 베이스")},
		"Processes":  processes,
	})
	return true
}
