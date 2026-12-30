package main

import (
	"strings"
	"testing"
)

func TestShipmentCountsList(t *testing.T) {
	a := completedSplitOverviewFixture(t)
	owner := adminCookie(a)
	rows := a.state.ShippingRecords
	video := ShippingAttachment{ID: "vid", Kind: "video", Playback: &ShippingAttachment{ID: "preview", Kind: "video"}}
	file := ShippingAttachment{ID: "file", Kind: "file", Parts: []Photo{{ID: "part1"}, {ID: "part2"}}}
	rows[0].Attachments = []ShippingAttachment{video, file}
	rows[1].Attachments = []ShippingAttachment{file, {ID: "other", Kind: "file"}}
	check := func(photos string, files, videos bool) {
		t.Helper()
		for _, w := range []string{call(a, "GET", "/shipping-archive-admin", nil, owner).Body.String(), call(a, "GET", "/shipping-records/"+a.state.Board, nil).Body.String()} {
			if !strings.Contains(w, photos) || strings.Contains(w, "📎 파일") != files || strings.Contains(w, "🎬 영상") != videos || files && !strings.Contains(w, "파일 2개") || videos && !strings.Contains(w, "영상 1개") {
				t.Fatal("incorrect attachment counts", photos, files, videos)
			}
		}
	}
	check("사진 5장", true, true)
	row := rows[0]
	row.DeliveryGroup = ""
	row.DeliveryID = ""
	row.Attachments = []ShippingAttachment{video}
	a.state.ShippingRecords = []ShippingRecord{row}
	check("사진 2장", false, true)
	a.state.ShippingRecords[0].Attachments = rows[1].Attachments
	check("사진 2장", true, false)
	a.state.ShippingRecords[0].Attachments = nil
	check("사진 2장", false, false)
}
