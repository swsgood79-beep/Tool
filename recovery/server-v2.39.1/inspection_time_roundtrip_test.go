package main

import (
	"bytes"
	"testing"
	"time"

	"github.com/xuri/excelize/v2"
)

// Synthetic only: delay request evidence by two hours, then exercise the real
// approval HTTP route, on-disk restart, photo archive, and monthly workbook.
func TestInspectionCompletionTimeFullRoundTrip(t *testing.T) {
	for _, mode := range []string{"combined", "separate"} {
		t.Run(mode, func(t *testing.T) {
			a := fixture(t)
			p := a.state.Projects[0]
			if err := a.requestInspection(p.ID, "combined", "가상 시간 검증", p.SettingForm, p.CombinedForm); err != nil {
				t.Fatal(err)
			}
			requested := time.Now().Add(-2 * time.Hour).Truncate(time.Second)
			if err := a.commitAnnouncement(func(s *State) error {
				s.Projects[0].Setting.Requested = &requested
				s.Projects[0].Shipping.Requested = &requested
				for i := range s.Events {
					s.Events[i].RequestedAt = &requested
					s.Events[i].Completed = &requested
				}
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			var err error
			a, err = newApp(a.dir)
			if err != nil {
				t.Fatal(err)
			}
			cookie := adminCookie(a)
			before := time.Now()
			if mode == "combined" {
				approveThroughHTTP(t, a, cookie, "combined")
			} else {
				approveThroughHTTP(t, a, cookie, "setting")
				approveThroughHTTP(t, a, cookie, "shipping")
			}
			after := time.Now()
			completedSetting, completedShipping := *a.state.Projects[0].Setting.Completed, *a.state.Projects[0].Shipping.Completed
			assertTimes := func(app *App) {
				t.Helper()
				for _, stage := range []Stage{app.state.Projects[0].Setting, app.state.Projects[0].Shipping, app.state.ShippingRecords[0].Project.Setting, app.state.ShippingRecords[0].Project.Shipping} {
					if stage.Requested == nil || !stage.Requested.Equal(requested) || stage.Completed == nil || stage.Completed.Before(before) || stage.Completed.After(after) || stage.Inspector == nil || !stage.Inspector.RecordedAt.Equal(*stage.Completed) {
						t.Fatalf("request/approval evidence mixed: %+v", stage)
					}
				}
				if !app.state.ShippingRecords[0].InspectedAt.Equal(completedShipping) {
					t.Fatal("archive inspection time changed")
				}
			}
			assertTimes(a)
			a, err = newApp(a.dir)
			if err != nil {
				t.Fatal(err)
			}
			assertTimes(a)
			id := a.state.ShippingRecords[0].ID
			if w := shippingUpload(t, a, id, 1, false); w.Code != 303 {
				t.Fatal(w.Code, w.Body.String())
			}
			assertTimes(a)
			if !a.state.ShippingRecords[0].Project.Setting.Completed.Equal(completedSetting) || !a.state.ShippingRecords[0].ArchivedAt.After(completedShipping) {
				t.Fatal("photo archive replaced original approval times")
			}
			a, err = newApp(a.dir)
			if err != nil {
				t.Fatal(err)
			}
			assertTimes(a)
			data, err := workbook(a.state)
			if err != nil {
				t.Fatal(err)
			}
			book, err := excelize.OpenReader(bytes.NewReader(data))
			if err != nil {
				t.Fatal(err)
			}
			defer book.Close()
			events := completedEvents(a.state)
			for _, event := range events {
				if event.Completed.Before(before) || event.Completed.After(after) || !event.RequestedAt.Equal(requested) {
					t.Fatal("event time mixed")
				}
			}
			rows, err := book.GetRows(completedShipping.In(kst).Format("2006-01"))
			if err != nil {
				t.Fatal(err)
			}
			for _, event := range events {
				found := false
				for _, row := range rows {
					for _, cell := range row {
						if cell == event.Completed.In(kst).Format("15:04:05") {
							found = true
						}
					}
				}
				if !found {
					t.Fatal("approval time missing from monthly workbook")
				}
			}
		})
	}
}
