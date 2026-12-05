package main

import (
	"testing"
)

func TestShipment165FiftyInitialAndAppendBoundary(t *testing.T) {
	a := fixture(t)
	r := approveShipment(t, a)
	if w := shippingUpload(t, a, r.ID, 51, false); w.Code != 400 || len(a.state.ShippingRecords[0].Photos) != 0 {
		t.Fatal("51 initial photos accepted", w.Code)
	}
	if w := shippingUpload(t, a, r.ID, 50, false); w.Code != 303 || len(a.state.ShippingRecords[0].Photos) != 50 {
		t.Fatal("50 photos rejected", w.Code, w.Body.String())
	}
	original := string(jsonRaw(a.state.ShippingRecords))
	if w := archivePhotoUpload(t, a, r.ID, token(), shippingPhotoRevision(&a.state.ShippingRecords[0]), 1); w.Code != 400 || original != string(jsonRaw(a.state.ShippingRecords)) {
		t.Fatal("append51 changed existing records")
	}
	b := fixture(t)
	record := approveShipment(t, b)
	if w := shippingUpload(t, b, record.ID, 30, false); w.Code != 303 {
		t.Fatal(w.Code)
	}
	before := append([]Photo(nil), b.state.ShippingRecords[0].Photos...)
	if w := archivePhotoUpload(t, b, record.ID, token(), shippingPhotoRevision(&b.state.ShippingRecords[0]), 20); w.Code != 303 || len(b.state.ShippingRecords[0].Photos) != 50 {
		t.Fatal("existing30+20 rejected", w.Code, w.Body.String())
	}
	for i, p := range before {
		if b.state.ShippingRecords[0].Photos[i].ID != p.ID {
			t.Fatal("existing photos overwritten")
		}
	}
}
