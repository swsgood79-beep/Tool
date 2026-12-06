package main

import (
	"bytes"
	"errors"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func unfinishedSplit166(t *testing.T) *App {
	a := fixture(t)
	a.state.OwnerName = "가상 관리자"
	applySplitSchedule(t, a, "2026-12-01", "2026-12-03", "2026-12-07")
	splitSetting(t, a)
	r := finishSplitLot(t, a, 0)
	if w := shippingUpload(t, a, r.ID, 2, false); w.Code != 303 {
		t.Fatal(w.Code)
	}
	finishSplitLot(t, a, 2)
	owner := adminCookie(a)
	p := a.state.Projects[0]
	if w := earlyPhotoUpload(t, a, p.ID, earlyShippingRevision(&a.state, p), token(), "admin-csrf", 1, owner); w.Code != 303 {
		t.Fatal(w.Code, w.Body.String())
	}
	return a
}
func TestSplitClose166PreserveEvidenceAndRestart(t *testing.T) {
	a := unfinishedSplit166(t)
	first := a.state.ShippingRecords[0]
	third := a.state.ShippingRecords[1]
	lots := jsonRaw(a.state.Projects[0].DeliveryLots)
	events := jsonRaw(a.state.Events)
	audits := jsonRaw(a.state.InspectionAudits)
	owner := adminCookie(a)
	f := url.Values{"csrf": {"admin-csrf"}, "confirm": {"1"}, "close_revision": {splitCloseRevision(&a.state, first)}}
	w := call(a, "POST", "/shipping-archive-admin/"+first.ID+"/complete-split", f, owner)
	if w.Code != 303 {
		t.Fatal(w.Code, w.Body.String())
	}
	if len(a.state.ShippingRecords) != 2 || len(a.state.SplitShipmentClosures) != 1 || !splitArchiveDone(&a.state, first.DeliveryGroup) || len(splitUnfinishedRecords(&a.state)) != 0 || len(splitListRecords(&a.state, false)) != 1 {
		t.Fatal("not closed once")
	}
	if !bytes.Equal(lots, jsonRaw(a.state.Projects[0].DeliveryLots)) || !bytes.Equal(events, jsonRaw(a.state.Events)) || !bytes.Equal(audits, jsonRaw(a.state.InspectionAudits)) {
		t.Fatal("invented/changed inspection evidence")
	}
	if !bytes.Equal(jsonRaw(first), jsonRaw(a.state.ShippingRecords[0])) || !bytes.Equal(jsonRaw(third.Photos), jsonRaw(a.state.ShippingRecords[1].Photos)) {
		t.Fatal("changed old photos or completed record")
	}
	if a.state.Projects[0].Shipping.Completed == nil || !a.state.Projects[0].Shipping.Completed.Equal(*third.Project.Shipping.Completed) {
		t.Fatal("actual inspection timestamp overwritten")
	}
	fresh, e := newApp(a.dir)
	if e != nil || len(fresh.state.SplitShipmentClosures) != 1 || !splitArchiveDone(&fresh.state, first.DeliveryGroup) || fresh.state.Projects[0].Shipping.Completed == nil {
		t.Fatal("restart lost closure", e)
	}
	applySplitSchedule(t, fresh, "2026-12-01", "2026-12-03", "2026-12-07", "2026-12-09")
	if len(fresh.state.Projects[0].DeliveryLots) != 3 || fresh.state.Projects[0].Shipping.Completed == nil {
		t.Fatal("Excel refresh reopened manually closed shipment")
	}
	before := jsonRaw(a.state)
	if w = call(a, "POST", "/shipping-archive-admin/"+first.ID+"/complete-split", f, owner); w.Code != 303 || !bytes.Equal(before, jsonRaw(a.state)) {
		t.Fatal("retry duplicated closure")
	}
	body := call(a, "GET", "/shipping-archive-admin/"+first.ID, nil, owner).Body.String()
	if !strings.Contains(body, "통합 출하사진 · 3장") || !strings.Contains(body, "검사 기록 없음") {
		t.Fatal("missing truthful consolidated view")
	}
	if len(shippingSplitPhotos(a.state.ShippingRecords)) != 3 {
		t.Fatal("lost photos")
	}
}
func TestSplitClose166GuardsAndRollback(t *testing.T) {
	for _, mode := range []string{"worker", "permission", "csrf", "confirm", "stale", "pending", "save-failure"} {
		t.Run(mode, func(t *testing.T) {
			a := unfinishedSplit166(t)
			r := a.state.ShippingRecords[0]
			owner := adminCookie(a)
			path := "/shipping-archive-admin/" + r.ID + "/complete-split"
			f := url.Values{"csrf": {"admin-csrf"}, "confirm": {"1"}, "close_revision": {splitCloseRevision(&a.state, r)}}
			switch mode {
			case "worker":
				path = "/shipping-records/" + a.state.Board + "/" + r.ID + "/complete-split"
				f.Set("csrf", a.state.Board)
			case "permission":
				teamManager(t, a, "no-close-production", &AdminMenus{Machining: true})
				owner = memberInspectorCookie(a, "no-close-production")
				f.Set("csrf", "member-inspector-csrf")
			case "csrf":
				f.Set("csrf", "wrong")
			case "confirm":
				f.Del("confirm")
			case "stale":
				a.state.Projects[0].Name += " changed"
			case "pending":
				a.state.Projects[0].DeliveryLots[1].Inspection.Pending = true
				f.Set("close_revision", splitCloseRevision(&a.state, r))
			case "save-failure":
				a.directHook = func(phase, path string) error {
					if phase == "written" {
						return errors.New("synthetic disk failure")
					}
					return nil
				}
			}
			before := jsonRaw(a.state)
			w := call(a, "POST", path, f, owner)
			if w.Code == 303 || !bytes.Equal(before, jsonRaw(a.state)) {
				t.Fatal("guard failed", mode, w.Code, w.Body.String())
			}
		})
	}
}
func TestSplitClose167Browser(t *testing.T) {
	if os.Getenv("SPLIT167_BROWSER") != "1" {
		t.Skip("optional Chromium manual completion and combined gallery")
	}
	a := unfinishedSplit166(t)
	owner := adminCookie(a)
	srv := httptest.NewServer(a)
	defer srv.Close()
	cfg := map[string]any{"cookie": map[string]string{"name": owner.Name, "value": owner.Value}, "board": a.state.Board, "id": a.state.ShippingRecords[0].ID}
	cmd := exec.Command("node", "audit/browser-split-close-v1.4.167.cjs", srv.URL, string(jsonRaw(cfg)))
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if e := cmd.Run(); e != nil {
		t.Fatal(e)
	}
}

func TestSplitClose166MissingPhotosNoFabricationAndNewCycle(t *testing.T) {
	a := unfinishedSplit166(t)
	owner := adminCookie(a)
	a.state.ShippingRecords[1].Photos = nil
	r := a.state.ShippingRecords[0]
	if e := a.closeSplitShipment(r.ID, splitCloseRevision(&a.state, r), "", "가상 관리자"); e != nil {
		t.Fatal(e)
	}
	if len(a.state.ShippingRecords) != 2 || len(a.state.ShippingRecords[1].Photos) != 0 || a.state.ShippingRecords[1].ArchivedAt == nil {
		t.Fatal("missing photo invented or pending record not closed")
	}
	statuses := string(jsonRaw(splitSiblings(&a.state, r)))
	if !strings.Contains(statuses, "사진 없음") || !strings.Contains(statuses, "검사 기록 없음") {
		t.Fatal(statuses)
	}
	records := append([]ShippingRecord{}, a.state.ShippingRecords...)
	records[1].Photos = append([]Photo{}, records[0].Photos...)
	if len(shippingSplitPhotos(records)) != 2 || shippingSplitPhotoCount(records) != 2 {
		t.Fatal("duplicate photo IDs shown twice")
	}
	cal := ProjectView{Project: a.state.Projects[0], LotViews: a.deliveryViews(a.state.Projects[0])}
	if !strings.Contains(cal.DeliveryCalendarJSON(), "검사 기록 없음") {
		t.Fatal("calendar mislabels manual closure")
	}
	oldGroup := r.DeliveryGroup
	w := call(a, "POST", "/archive", url.Values{"csrf": {"admin-csrf"}, "id": {fmtID(r.Project.ID)}}, owner)
	if w.Code != 303 {
		t.Fatal(w.Code, w.Body.String())
	}
	p := a.state.Projects[0]
	if p.DeliveryGroup == oldGroup || p.DeliveryClosedAt != nil || p.Shipping.Completed != nil || !splitArchiveDone(&a.state, oldGroup) {
		t.Fatal("new cycle inherited old closure")
	}
}

func TestSplitClose166PendingPhotoResetKeepsValidOverviewLink(t *testing.T) {
	a := unfinishedSplit166(t)
	r := a.state.ShippingRecords[0]
	if e := a.closeSplitShipment(r.ID, splitCloseRevision(&a.state, r), "", "가상 관리자"); e != nil {
		t.Fatal(e)
	}
	for i := range a.state.ShippingRecords {
		a.state.ShippingRecords[i].ArchivedAt = nil
	}
	rows := splitListRecords(&a.state, false)
	if len(rows) != 1 || rows[0].ID == "" || rows[0].ArchivedAt == nil {
		t.Fatal("missing closure overview link")
	}
	for _, r := range a.state.ShippingRecords {
		if r.ArchivedAt != nil {
			t.Fatal("view rewrote pending source")
		}
	}
}
