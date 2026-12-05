package main

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"sync/atomic"
	"testing"
)

func TestEarlyShipment165Browser(t *testing.T) {
	if os.Getenv("EARLY165_BROWSER") != "1" {
		t.Skip("optional real browser staged shipment photos")
	}
	a := fixture(t)
	a.state.OwnerName = "가상 관리자"
	cookie := adminCookie(a)
	a.state.Projects = nil
	ids := []int64{}
	for i := 0; i < 5; i++ {
		p := Project{ID: int64(9100 + i), Number: "TEST-" + fmtID(int64(i+1)), Name: "가상 사진 수주", Revision: 1, InfoRevision: 1, ShippingDueDate: "2026-12-05"}
		p.rotate()
		a.state.Projects = append(a.state.Projects, p)
		ids = append(ids, p.ID)
	}
	var raw bytes.Buffer
	im := image.NewRGBA(image.Rect(0, 0, 3200, 2400))
	draw.Draw(im, im.Bounds(), image.NewUniform(color.NRGBA{30, 100, 160, 255}), image.Point{}, draw.Src)
	png.Encode(&raw, im)
	large := append(raw.Bytes(), make([]byte, (4<<20)-raw.Len())...)
	var attempts atomic.Int32
	uploadSizes := []int64{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/__large.png" {
			w.Header().Set("Content-Type", "image/png")
			w.Write(large)
			return
		}
		if r.URL.Path == "/shipping-photo-admin/9104/save" {
			uploadSizes = append(uploadSizes, r.ContentLength)
			if attempts.Add(1) == 1 {
				http.Error(w, "synthetic retry failure", 500)
				return
			}
		}
		if strings.HasPrefix(r.URL.Path, "/__approve/") && r.Method == "POST" {
			a.mu.Lock()
			defer a.mu.Unlock()
			id := number(strings.TrimPrefix(r.URL.Path, "/__approve/"))
			p := a.state.project(id)
			if e := a.requestInspection(p.ID, "combined", "가상 작업자", p.SettingForm, p.CombinedForm); e != nil {
				t.Error(e)
				w.WriteHeader(500)
				return
			}
			p = a.state.project(id)
			if e := a.approve(p.ID, "combined", p.Setting.EventID); e != nil {
				t.Error(e)
				w.WriteHeader(500)
				return
			}
			jsonReply(w, map[string]any{"id": a.state.ShippingRecords[len(a.state.ShippingRecords)-1].ID})
			return
		}
		a.ServeHTTP(w, r)
	}))
	defer server.Close()
	cfg := map[string]any{"ids": ids, "board": a.state.Board, "cookie": map[string]string{"name": cookie.Name, "value": cookie.Value}}
	cmd := exec.Command("node", "audit/browser-early-shipping-v1.4.165.cjs", server.URL, string(jsonRaw(cfg)))
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if e := cmd.Run(); e != nil {
		t.Fatal(e)
	}
	if len(a.state.ShippingPhotoDrafts) != 1 || len(a.state.ShippingPhotoDrafts[0].Photos) != 50 || len(a.state.ShippingRecords) != 4 {
		t.Fatal("wrong snapshots")
	}
	if len(uploadSizes) != 3 || uploadSizes[0] >= 2<<20 || uploadSizes[1] >= 2<<20 {
		t.Fatal("originals uploaded", uploadSizes)
	}
	for _, ph := range a.state.ShippingPhotoDrafts[0].Photos[:15] {
		if ph.Width != 1600 || ph.Height != 1200 {
			t.Fatal("not resized", ph)
		}
	}
	for i, r := range a.state.ShippingRecords {
		count := 5
		if i == 3 {
			count = 2
		}
		if len(r.Photos) != count || r.ArchivedAt == nil {
			t.Fatal("merge/archive failed", i, len(r.Photos))
		}
	}
}
