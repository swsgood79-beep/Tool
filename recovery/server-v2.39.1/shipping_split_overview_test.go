package main

import (
	"bytes"
	"fmt"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func completedSplitOverviewFixture(t *testing.T) *App {
	a := splitFixture(t)
	a.state.OwnerName = "가상 관리자"
	splitSetting(t, a)
	first := finishSplitLot(t, a, 0)
	if w := shippingUpload(t, a, first.ID, 2, false); w.Code != 303 {
		t.Fatal(w.Code, w.Body.String())
	}
	second := finishSplitLot(t, a, 1)
	if w := shippingUpload(t, a, second.ID, 3, false); w.Code != 303 {
		t.Fatal(w.Code, w.Body.String())
	}
	for i := range a.state.ShippingRecords {
		r := &a.state.ShippingRecords[i]
		r.Project.Name = "분할 출하 종합 보기 · 가상 수주"
		r.Project.Shipping.Worker = fmt.Sprintf("%d차 가상 작업자", r.DeliveryNumber)
		r.Project.Shipping.Inspector.Name = fmt.Sprintf("%d차 가상 검사자", r.DeliveryNumber)
	}
	return a
}
func TestSplitOverview162AllLotsIsolationAndNoWrites(t *testing.T) {
	a := completedSplitOverviewFixture(t)
	owner := adminCookie(a)
	first, second := a.state.ShippingRecords[0], a.state.ShippingRecords[1]
	alien := first
	alien.ID = token()
	alien.DeliveryGroup = token()
	alien.Project.Shipping.Inspector = &InspectionInspector{Name: "다른 검사주기 검사자"}
	a.state.ShippingRecords = append(a.state.ShippingRecords, alien)
	foreign := first
	foreign.ID = token()
	foreign.Project.ID = 999
	foreign.Project.Shipping.Inspector = &InspectionInspector{Name: "다른 수주 검사자"}
	a.state.ShippingRecords = append(a.state.ShippingRecords, foreign)
	before := jsonRaw(a.state)
	records := shippingSplitOverview(&a.state, first)
	if len(records) != 2 || records[0].ID != first.ID || records[1].ID != second.ID || shippingSplitPhotoCount(records) != 5 {
		t.Fatal("bad grouping", records)
	}
	for _, base := range []string{"/shipping-archive-admin", "/shipping-records/" + a.state.Board} {
		for _, id := range []string{first.ID, second.ID} {
			w := call(a, "GET", base+"/"+id, nil, owner)
			body := w.Body.String()
			if w.Code != 200 || !strings.Contains(body, "data-split-overview") || !strings.Contains(body, "1차 가상 검사자") || !strings.Contains(body, "2차 가상 검사자") || strings.Contains(body, "다른 검사주기 검사자") || strings.Contains(body, "다른 수주 검사자") {
				t.Fatal(w.Code, "missing or leaked lot evidence")
			}
			for _, r := range records {
				for _, p := range r.Photos {
					path := base + "/" + r.ID + "/photo/" + p.ID
					if !strings.Contains(body, path) || call(a, "GET", path, nil, owner).Code != 200 {
						t.Fatal("photo missing", path)
					}
				}
			}
			lot := call(a, "GET", base+"/"+id+"?lot=1", nil, owner)
			if lot.Code != 200 || strings.Contains(lot.Body.String(), "data-split-overview") || !strings.Contains(lot.Body.String(), "전체 차수 함께 보기") {
				t.Fatal("individual detail not preserved")
			}
		}
	}
	if !bytes.Equal(before, jsonRaw(a.state)) {
		t.Fatal("GET changed saved records")
	}
	// Frozen lot evidence remains available if the live Excel order disappears.
	a.state.Projects = nil
	if w := call(a, "GET", "/shipping-archive-admin/"+first.ID, nil, owner); w.Code != 200 || !strings.Contains(w.Body.String(), "2차 가상 검사자") {
		t.Fatal("missing after live order removed")
	}
}
func TestSplitOverview162ListCountAndIncompleteKeepsWorkflow(t *testing.T) {
	a := completedSplitOverviewFixture(t)
	owner := adminCookie(a)
	list := splitListRecords(&a.state, false)
	if len(list) != 1 || list[0].OverviewPhotoCount != 5 || len(list[0].Photos) != 3 {
		t.Fatal("list count must not merge saved photos", list)
	}
	w := call(a, "GET", "/shipping-archive-admin", nil, owner)
	if !strings.Contains(w.Body.String(), "사진 5장") {
		t.Fatal("wrong overview count")
	}
	a.state.ShippingRecords[1].ArchivedAt = nil
	first := a.state.ShippingRecords[0]
	w = call(a, "GET", "/shipping-archive-admin/"+first.ID, nil, owner)
	if w.Code != 200 || strings.Contains(w.Body.String(), "data-split-overview") || !strings.Contains(w.Body.String(), "다음 차수 진행 중") {
		t.Fatal("incomplete group workflow changed")
	}
}
func TestSplitOverview166Browser(t *testing.T) {
	if os.Getenv("SPLIT166_OVERVIEW_BROWSER") != "1" {
		t.Skip("optional actual Chromium split overview")
	}
	a := completedSplitOverviewFixture(t)
	owner := adminCookie(a)
	server := httptest.NewServer(a)
	defer server.Close()
	before := jsonRaw(a.state)
	cfg := map[string]any{"cookie": map[string]string{"name": owner.Name, "value": owner.Value}, "board": a.state.Board, "id": a.state.ShippingRecords[0].ID}
	cmd := exec.Command("node", "audit/browser-split-overview-v1.4.166.cjs", server.URL, string(jsonRaw(cfg)))
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, jsonRaw(a.state)) {
		t.Fatal("browser GET changed business state")
	}
}
