package main

import (
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"testing"
	"time"
)

func TestViewIndexEquivalent(t *testing.T) {
	a := fixture(t)
	for _, n := range []int{200, 2000} {
		a.state.Projects = nil
		a.state.ShippingRecords = nil
		a.state.Events = nil
		a.state.ClientNotes = []ClientNote{{ID: "customer", Text: "A"}, {ID: "customer", Text: "B"}}
		a.state.Designers = []Designer{{ID: "staff", Name: "a"}, {ID: "staff", Name: "b"}}
		now := time.Now().AddDate(0, 0, -1)
		for i := int64(1); i <= int64(n); i++ {
			p := Project{ID: i, Name: "job", ClientID: "customer", DesignerID: "staff", DeliveryGroup: "g", DeliveryLots: []DeliveryLot{{ID: "l", Inspection: Stage{EventID: i}}}}
			p.Shipping.EventID = i
			if i%3 != 0 {
				p.Shipping.Completed = &now
				p.Setting.Completed = &now
			}
			a.state.Projects = append(a.state.Projects, p)
			if i%5 != 0 {
				a.state.ShippingRecords = append(a.state.ShippingRecords, ShippingRecord{Project: p, DeliveryGroup: "g", DeliveryID: "l", ID: "match"})
			}
			for j := 0; j < 6; j++ {
				a.state.Events = append(a.state.Events, Event{ProjectID: i, ID: i*6 + int64(j), Pending: j == 1})
			}
		}
		start := time.Now()
		original := a.legacyViewForTiming("test")
		elapsed := time.Since(start)
		start = time.Now()
		updated := a.view("test")
		t.Log(n, "orders", len(a.state.Events), "events", elapsed, "=>", time.Since(start))
		if !reflect.DeepEqual(original, updated) {
			t.Fatal("snapshot mismatch")
		}
	}
}
func (a *App) legacyViewForTiming(csrf string) map[string]any {
	projects := []ProjectView{}
	shipments := []ShipmentSummary{}
	requests := []Event{}
	events := []Event{}
	unread := 0
	var through int64
	for _, p := range a.state.Projects {
		v := a.projectView(p)
		projects = append(projects, v)
		if v.CompletedToday {
			infoURL := ""
			if v.HasSpecialInstructions {
				infoURL = "/project-info/" + a.state.Board + "/" + fmtID(v.ID)
			}
			shipments = append(shipments, ShipmentSummary{ProjectID: v.ID, Number: v.Number, Name: v.Name, InfoURL: infoURL, PhotoCount: len(v.Photos), SettingWorker: v.Setting.Worker, ShippingWorker: v.Shipping.Worker, SuppliedMaterials: v.SuppliedMaterials, SuppliedMaterialsColor: v.SuppliedMaterialsColor})
		}
	}
	sort.SliceStable(projects, func(i, j int) bool {
		a, b := projects[i], projects[j]
		if a.ShippingDueDate != b.ShippingDueDate {
			if a.ShippingDueDate == "" {
				return false
			}
			if b.ShippingDueDate == "" {
				return true
			}
			return a.ShippingDueDate < b.ShippingDueDate
		}
		return a.Number < b.Number
	})
	for i := len(a.state.Events) - 1; i >= 0; i-- {
		e := a.state.Events[i]
		if !notifyEvent(e) {
			e.Unread = false
		}
		if e.Rejected {
			e.InspectionName = eventInspectionLabel(e) + " 반려"
		}
		if p := a.state.project(e.ProjectID); p != nil {
			e.Order = p.Number
			e.Project = p.Name
			e.Active = !p.Hidden && p.Shipping.Completed == nil
		}
		if e.Unread {
			unread++
			if e.ID > through {
				through = e.ID
			}
		}
		if !e.Rejected && len(events) < 100 {
			events = append(events, e)
		}
		if e.Pending && (e.BatchID == 0 || e.BatchID == e.ID) {
			requests = append(requests, e)
		}
	}
	sort.Slice(requests, func(i, j int) bool { return requests[i].ID < requests[j].ID })
	reportPath := filepath.Join(a.dir, "검사완료기록-복구서버.xlsx")
	lastSync := ""
	if st, err := os.Stat(reportPath); err == nil {
		lastSync = st.ModTime().In(kst).Format("2006-01-02 15:04:05")
	}
	c := a.state.Integration.Connection
	return map[string]any{"Report": map[string]any{"Path": reportPath, "LastSync": lastSync, "Error": a.reportError}, "CSRF": csrf, "BusinessDate": day(time.Now()), "ScheduleHint": "복구 서버 · 수동 납기일 기준", "Projects": projects, "TodayShipments": shipments, "Requests": requests, "Events": events, "UnreadCount": unread, "UnreadThrough": through, "Designers": a.state.Designers, "ClientNotes": a.state.ClientNotes, "WorkerURL": "/work/" + a.state.Board, "MobileAdminEnabled": a.state.Integration.MobileEnabled, "PublicURL": c.PublicURL, "ConnectionOnline": c.PublicURL != "", "PagesMode": c.Provider == "pages", "EntryGate": false, "SelectedDesigner": "", "SelectedClient": ""}
}
