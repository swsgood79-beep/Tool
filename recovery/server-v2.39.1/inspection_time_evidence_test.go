package main

import (
	"html"
	"strings"
	"testing"
	"time"
)

func TestInspectionTimeEvidenceReadOnlyAndExactCycle(t *testing.T) {
	a := fixture(t)
	r := approveShipment(t, a)
	owner := adminCookie(a)
	before := string(jsonRaw(a.state))
	response := call(a, "GET", "/shipping-archive-admin/"+r.ID, nil, owner)
	if response.Code != 200 || !strings.Contains(response.Body.String(), "data-inspection-time-evidence") || !strings.Contains(html.UnescapeString(response.Body.String()), inspectionStamp(r.Project.Setting.Requested)) {
		t.Fatal("admin evidence missing", response.Code)
	}
	if before != string(jsonRaw(a.state)) {
		t.Fatal("read-only view changed evidence")
	}
	worker := call(a, "GET", "/shipping-records/"+a.state.Board+"/"+r.ID, nil)
	if worker.Code != 200 || strings.Contains(worker.Body.String(), "inspection-time-copy-text") {
		t.Fatal("worker received admin diagnostic")
	}
	if anon := call(a, "GET", "/shipping-archive-admin/"+r.ID, nil); anon.Code == 200 {
		t.Fatal("anonymous diagnostic access")
	}
	// Synthesize historical disagreement; report it without repairing or guessing.
	requested := time.Now().Add(-2 * time.Hour)
	approved := time.Now().Add(-time.Hour)
	other := approved.Add(time.Minute)
	r.Project.Setting.Requested = &requested
	r.Project.Setting.Completed = &requested
	r.Project.Setting.Inspector = &InspectionInspector{Source: "auto", RecordedAt: approved}
	r.Project.Name = "PRIVATE-NAME"
	r.Project.Number = "PRIVATE-ORDER"
	r.Project.Setting.Worker = "PRIVATE-WORKER"
	key := inspectionKey(r.Project.ID, "setting", r.Project.Setting.EventID, &requested)
	a.state.InspectionAudits = []InspectionAudit{{Action: "auto", Keys: []string{key}, When: approved}, {Action: "auto", Keys: []string{inspectionKey(r.Project.ID, "setting", r.Project.Setting.EventID+100, &requested)}, When: other}, {Action: "backfill", Keys: []string{key}, When: other}}
	before = string(jsonRaw(a.state))
	view := inspectionTimeEvidence(&a.state, r)
	if !view.Conflict || view.Rows[0].AutomaticCount != 1 || view.Rows[0].Automatic != inspectionStamp(&approved) {
		t.Fatal("wrong cycle/backfill used or disagreement hidden", view)
	}
	for _, secret := range []string{"PRIVATE-NAME", "PRIVATE-ORDER", "PRIVATE-WORKER", a.state.Board} {
		if strings.Contains(view.Text, secret) {
			t.Fatal("copy result includes business identifiers")
		}
	}
	if before != string(jsonRaw(a.state)) || !r.Project.Setting.Completed.Equal(requested) {
		t.Fatal("diagnostic rewrote original time")
	}
}
