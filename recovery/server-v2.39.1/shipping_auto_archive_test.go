package main

import (
	"filippo.io/age"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestStagedPhotosCompleteOnApproval282(t *testing.T) {
	a := fixture(t)
	p := a.state.Projects[0]
	board := a.state.Board
	path := "/work/" + board + "/shipping-early/" + fmtID(p.ID)
	if w := workerPhotoUpload(t, a, path, uploadPhotoRevision(&a.state, p, true), token(), board, 1); w.Code != 303 {
		t.Fatal(w.Code)
	}
	rec := approveShipment(t, a)
	view, err := shippingListView(&a.state, "", url.Values{"pending": {"1"}}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if len(rec.Photos) != 1 || rec.ArchivedAt == nil || view["PendingCount"] != 0 || view["ArchivedCount"] != 1 {
		t.Fatalf("photos %d, pending %v, archived %v", len(rec.Photos), view["PendingCount"], view["ArchivedCount"])
	}
}

func TestStagedRepairExistingRecord282(t *testing.T) {
	a := fixture(t)
	rec := approveShipment(t, a)
	if w := shippingUpload(t, a, rec.ID, 1, false); w.Code != 303 {
		t.Fatal(w.Code)
	}
	// State written by older builds: the snapshot already contains a shipping photo.
	before := &a.state.ShippingRecords[0]
	before.ArchivedAt = nil
	before.PhotoUploadKeys = []string{token()}
	key := before.PhotoUploadKeys[0]
	ph := before.Photos[0]
	if err := a.persist(&a.state); err != nil {
		t.Fatal(err)
	}
	pending := shippingPendingSignature(&a.state)
	fresh, err := newApp(a.dir)
	if err != nil {
		t.Fatal(err)
	}
	verify := func(app *App) {
		t.Helper()
		r := shippingRecord(&app.state, rec.ID)
		if r == nil || r.ArchivedAt == nil || !r.ArchivedAt.Equal(rec.InspectedAt) || len(r.Photos) != 1 || r.Photos[0].ID != ph.ID || r.Memo != before.Memo || len(r.PhotoUploadKeys) != 1 || r.PhotoUploadKeys[0] != key {
			t.Fatal("incorrect backfill")
		}
		if shippingPendingSignature(&app.state) == pending {
			t.Fatal("no status refresh")
		}
		board := "/shipping-records/" + app.state.Board
		if w := call(app, "GET", board+"/"+r.ID+"/photo/"+ph.ID, nil); w.Code != 200 || w.Body.Len() == 0 {
			t.Fatal("photo inaccessible")
		}
		for _, base := range []string{board, "/shipping-archive-admin"} {
			session := adminCookie(app)
			for _, q := range []string{"?pending=1", "", "/status"} {
				w := call(app, "GET", base+q, nil, session)
				if w.Code != 200 || strings.Contains(w.Body.String(), r.ID) != (q == "") {
					t.Fatalf("archive membership %s (%d)", q, w.Code)
				}
			}
		}
	}
	verify(fresh)
	saved := string(jsonRaw(fresh.state.ShippingRecords))
	second, err := newApp(a.dir)
	if err != nil {
		t.Fatal(err)
	}
	verify(second)
	if string(jsonRaw(second.state.ShippingRecords)) != saved {
		t.Fatal("backfill not idempotent")
	}
	restored, err := newApp(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	identity, err := age.GenerateX25519Identity()
	if err != nil {
		t.Fatal(err)
	}
	recoveryKey := RecoveryKey{1, repository, token(), identity.String()}
	a.state.Integration.Backup.Key = recoveryKey
	backup, err := a.portable(a.state)
	if err != nil {
		t.Fatal(err)
	}
	if err = restored.restorePortable(recoveryKey, backup); err != nil {
		t.Fatal(err)
	}
	verify(restored)
}

func TestStagedShipmentIgnoreUnrelatedPhotos282(t *testing.T) {
	a := fixture(t)
	rec := approveShipment(t, a)
	if w := shippingUpload(t, a, rec.ID, 1, false); w.Code != 303 {
		t.Fatal(w.Code)
	}
	original := a.state.ShippingRecords[0]
	a.state.ShippingRecords[0].Project.Photos = original.Photos
	a.state.ShippingRecords[0].ArchivedAt = nil
	a.state.ShippingRecords[0].Photos = []Photo{{ID: token()}}
	a.repairStagedShipments(&a.state)
	if a.state.ShippingRecords[0].ArchivedAt != nil {
		t.Fatal("missing file or project notes treated as shipping photo")
	}
	a.state.ShippingRecords[0].Photos = nil
	a.repairStagedShipments(&a.state)
	if a.state.ShippingRecords[0].ArchivedAt != nil {
		t.Fatal("note photo counted")
	}
	a.state.ShippingRecords[0] = original
	a.repairStagedShipments(&a.state)
	if string(jsonRaw(a.state.ShippingRecords[0])) != string(jsonRaw(original)) {
		t.Fatal("manual archive modified")
	}
}

func TestStagedAfterApprovalAndLastPhoto282(t *testing.T) {
	a := fixture(t)
	record := approveShipment(t, a)
	p := a.state.Projects[0]
	owner := adminCookie(a)
	if w := earlyPhotoUpload(t, a, p.ID, earlyShippingRevision(&a.state, p), token(), "admin-csrf", 1, owner); w.Code != 303 {
		t.Fatal(w.Code)
	}
	r := shippingRecord(&a.state, record.ID)
	if r.ArchivedAt == nil || r.ArchivedAt.Before(record.InspectedAt) || len(r.Photos) != 1 {
		t.Fatal("admin upload to pending record")
	}
	if w := deleteOneRequest(a, r.ID, r.Photos[0].ID, shippingPhotoRevision(r), owner); w.Code != 303 {
		t.Fatal(w.Code)
	}
	fresh, err := newApp(a.dir)
	if err != nil {
		t.Fatal(err)
	}
	reset := fresh.state.ShippingRecords[0]
	if reset.ArchivedAt != nil || len(reset.Photos) != 0 || reset.EarlyPhotoArchive || fresh.state.Projects[0].Shipping.Completed == nil {
		t.Fatal("deleted last photo must require a new photo, without undoing inspection")
	}
}

func TestStagedPhotosPerDelivery282(t *testing.T) {
	a := splitFixture(t)
	board := a.state.Board
	add := func() {
		p := a.state.Projects[0]
		path := "/work/" + board + "/shipping-early/" + fmtID(p.ID)
		if w := workerPhotoUpload(t, a, path, uploadPhotoRevision(&a.state, p, true), token(), board, 1); w.Code != 303 {
			t.Fatal(w.Code)
		}
	}
	add()
	splitSetting(t, a)
	if len(a.state.ShippingRecords) != 0 || len(a.state.ShippingPhotoDrafts) != 1 {
		t.Fatal("setting-only inspection consumed shipment photos")
	}
	first := finishSplitLot(t, a, 0)
	if first.ArchivedAt == nil || splitArchiveDone(&a.state, first.DeliveryGroup) {
		t.Fatal("first lot should not close entire order")
	}
	add()
	second := finishSplitLot(t, a, 1)
	if second.ArchivedAt == nil || first.Photos[0].ID == second.Photos[0].ID || !splitArchiveDone(&a.state, first.DeliveryGroup) || a.state.Projects[0].Shipping.Completed == nil {
		t.Fatal("independent lot archives did not complete the order")
	}
	view, err := shippingListView(&a.state, "", url.Values{}, time.Now())
	if err != nil || view["PendingCount"] != 0 || view["ArchivedCount"] != 1 {
		t.Fatal("combined count incorrect", err)
	}
}
