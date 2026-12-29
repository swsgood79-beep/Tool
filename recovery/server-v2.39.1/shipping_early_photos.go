package main

import (
	"bytes"
	"errors"
	"image"
	"net/http"
	"strings"
	"time"
)

// Photos and files staged against an existing order, with no uploader/actor fields.
// Approval moves these references into its normal shipment snapshot atomically.
type ShippingPhotoDraft struct {
	ProjectID   int64
	Photos      []Photo
	UploadKeys  []string
	Attachments []ShippingAttachment `json:",omitempty"`
}

func earlyShippingDraft(s *State, id int64) *ShippingPhotoDraft {
	for i := range s.ShippingPhotoDrafts {
		if s.ShippingPhotoDrafts[i].ProjectID == id {
			return &s.ShippingPhotoDrafts[i]
		}
	}
	return nil
}
func ensureShippingDraft(s *State, id int64) *ShippingPhotoDraft {
	if d := earlyShippingDraft(s, id); d != nil {
		return d
	}
	s.ShippingPhotoDrafts = append(s.ShippingPhotoDrafts, ShippingPhotoDraft{ProjectID: id})
	return &s.ShippingPhotoDrafts[len(s.ShippingPhotoDrafts)-1]
}
func (d ShippingPhotoDraft) assets() []Photo {
	return shippingStoredAssets(ShippingRecord{Photos: d.Photos, Attachments: d.Attachments})
}
func takeEarlyShippingPhotos(s *State, record *ShippingRecord) {
	for i, d := range s.ShippingPhotoDrafts {
		if d.ProjectID == record.Project.ID {
			record.Photos = append(record.Photos, d.Photos...)
			record.Attachments = append(record.Attachments, d.Attachments...)
			record.PhotoUploadKeys = append(record.PhotoUploadKeys, d.UploadKeys...)
			s.ShippingPhotoDrafts = append(s.ShippingPhotoDrafts[:i], s.ShippingPhotoDrafts[i+1:]...)
			return
		}
	}
}

// A completed inspection and a readable shipping photo on this exact snapshot
// are both required. Project notes and file/video attachments do not count.
func (a *App) archiveStagedShipment(s *State, r *ShippingRecord, at time.Time) {
	if r.ArchivedAt != nil || r.Project.Shipping.Completed == nil || at.IsZero() {
		return
	}
	for _, ph := range r.Photos {
		data, err := shippingExportPhoto(a.dir, ph)
		if err != nil {
			continue
		}
		if _, _, err := image.DecodeConfig(bytes.NewReader(data)); err != nil {
			continue
		}
		completeShippingArchive(s, r, at, true)
		return
	}
}

// Run during startup and backup import, inside the original durable state write.
// Historical photos were present at inspection. Do not move them to today's month.
func (a *App) repairStagedShipments(s *State) {
	for i := range s.ShippingRecords {
		r := &s.ShippingRecords[i]
		if r.ArchivedAt == nil && len(r.Photos) > 0 && !shippingInspectionCancelled(s, *r) {
			a.archiveStagedShipment(s, r, r.InspectedAt)
		}
	}
}

func restoreEarlyShippingPhotos(s *State, record ShippingRecord) {
	var staged []ShippingAttachment
	for _, f := range record.Attachments {
		if f.Early {
			staged = append(staged, f)
		}
	}
	if len(record.Photos) == 0 && len(staged) == 0 {
		return
	}
	d := ensureShippingDraft(s, record.Project.ID)
	d.Attachments = append(d.Attachments, staged...)
	seen := map[string]bool{}
	for _, p := range d.Photos {
		seen[p.ID] = true
	}
	for _, p := range record.Photos {
		if !seen[p.ID] {
			d.Photos = append(d.Photos, p)
			seen[p.ID] = true
		}
	}
	d.UploadKeys = append(d.UploadKeys, record.PhotoUploadKeys...)
}

// Completed snapshots stay separate across existing split deliveries and later
// inspection cycles. Prefer a pending shipment; otherwise stage for next approval.
func earlyShippingTarget(s *State, p Project) *ShippingRecord {
	for i := len(s.ShippingRecords) - 1; i >= 0; i-- {
		r := &s.ShippingRecords[i]
		if r.Project.ID == p.ID && r.ArchivedAt == nil {
			return r
		}
	}
	if p.Shipping.Completed != nil {
		for i := len(s.ShippingRecords) - 1; i >= 0; i-- {
			r := &s.ShippingRecords[i]
			if r.Project.ID == p.ID && r.Project.Shipping.EventID == p.Shipping.EventID {
				return r
			}
		}
	}
	return nil
}
func earlyShippingPhotos(s *State, p Project) ([]Photo, []string, string) {
	if r := earlyShippingTarget(s, p); r != nil {
		return r.Photos, r.PhotoUploadKeys, r.ID
	}
	if d := earlyShippingDraft(s, p.ID); d != nil {
		return d.Photos, d.UploadKeys, ""
	}
	return nil, nil, ""
}
func earlyShippingRevision(s *State, p Project) string {
	photos, _, target := earlyShippingPhotos(s, p)
	return digest(jsonRaw([]any{target, photos}))
}
func (a *App) saveEarlyShippingPhotos(p Project, r *http.Request, worker bool) error {
	current, keys, target := uploadPhotoTarget(&a.state, p, worker)
	key := r.FormValue("upload_key")
	if !validPhotoID.MatchString(key) {
		return errors.New("사진 추가 화면을 다시 열어 주세요")
	}
	for _, k := range keys {
		if equal(k, key) {
			return nil
		}
	}
	if !equal(r.FormValue("photo_revision"), uploadPhotoRevision(&a.state, p, worker)) {
		return errors.New("검사 상태나 사진이 변경되었습니다. 새로고침 후 다시 선택해 주세요")
	}
	count := 0
	if r.MultipartForm != nil {
		count = len(r.MultipartForm.File["photos"])
	}
	if count < 1 || count+len(current) > shippingPhotoLimit {
		return errors.New("기존 사진을 포함해 최대 50장까지 추가할 수 있습니다")
	}
	photos, e := a.uploadReducedPhotos(r, shippingPhotoLimit-len(current))
	if e != nil {
		return e
	}
	e = a.commitAnnouncement(func(s *State) error {
		project := s.project(p.ID)
		if project == nil || (worker && !project.CanStageShippingPhotos()) || !equal(r.FormValue("photo_revision"), uploadPhotoRevision(s, *project, worker)) {
			return errors.New("수주나 검사 상태가 바뀌었습니다. 다시 열어 주세요")
		}
		if target != "" {
			record := shippingRecord(s, target)
			record.Photos = append(record.Photos, photos...)
			record.PhotoUploadKeys = append(record.PhotoUploadKeys, key)
			if record.ArchivedAt != nil {
				// Explicit additions to a finished record make it historical.
				record.EarlyPhotoArchive = false
			} else {
				a.archiveStagedShipment(s, record, time.Now())
			}
		} else {
			d := ensureShippingDraft(s, p.ID)
			d.Photos = append(d.Photos, photos...)
			d.UploadKeys = append(d.UploadKeys, key)
		}
		return nil
	})
	if e != nil {
		a.pruneCommunityPhotos(photos)
	}
	return e
}
func (a *App) shippingEarlyPhotosHTTP(w http.ResponseWriter, r *http.Request) bool {
	const prefix = "/shipping-photo-admin/"
	if !strings.HasPrefix(r.URL.Path, prefix) {
		return false
	}
	session, ok := a.admin(w, r)
	if !ok {
		return true
	}
	if !adminMenus(&a.state, session).Production {
		http.Error(w, "수주 관리 권한이 필요합니다", 403)
		return true
	}
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, prefix), "/")
	if len(parts) < 1 || len(parts) > 3 {
		http.NotFound(w, r)
		return true
	}
	p := a.state.project(number(parts[0]))
	if p == nil {
		http.NotFound(w, r)
		return true
	}
	base := prefix + parts[0]
	if r.Method == "POST" && len(parts) == 2 && parts[1] == "save" {
		if !equal(r.FormValue("csrf"), session.CSRF) {
			http.Error(w, "인증 정보가 올바르지 않습니다", 403)
			return true
		}
		if e := a.saveEarlyShippingPhotos(*p, r, false); e != nil {
			http.Error(w, e.Error(), 400)
			return true
		}
		if strings.Contains(r.Header.Get("Accept"), "application/json") {
			jsonReply(w, map[string]any{"ok": true, "next": base + "?saved=1"})
		} else {
			http.Redirect(w, r, base+"?saved=1", 303)
		}
		return true
	}
	photos, _, target := earlyShippingPhotos(&a.state, *p)
	if r.Method == "GET" && len(parts) == 3 && parts[1] == "photo" {
		a.photo(w, r, photos, parts[2])
		return true
	}
	if r.Method != "GET" || len(parts) != 1 {
		http.NotFound(w, r)
		return true
	}
	w.Header().Set("Content-Security-Policy", strings.Replace(w.Header().Get("Content-Security-Policy"), "img-src 'self' data:", "img-src 'self' data: blob:", 1))
	dest := shipmentFileTarget{ProjectID: p.ID, Record: target}
	files := dest.attachments(&a.state, false)
	var visible []ShippingAttachment
	for _, f := range *files {
		if f.Kind == "file" {
			visible = append(visible, f)
		}
	}
	route := target
	if route == "" {
		route = "draft"
	}
	a.render(w, "shipping-early.html", map[string]any{
		"Attachments": visible, "FileBase": base + "/attachment/" + route, "CanDeleteShipmentAttachments": session.AccountID == "", "Project": *p, "Photos": photos, "Target": target, "CSRF": session.CSRF, "Base": base, "Revision": earlyShippingRevision(&a.state, *p), "UploadKey": token(), "Saved": r.URL.Query().Get("saved") == "1", "CanAdd": len(photos) < shippingPhotoLimit, "WorkerURL": "/work/" + a.state.Board})
	return true
}
