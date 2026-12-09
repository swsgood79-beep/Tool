package main

import (
	"context"
	"net/url"
	"strings"
	"testing"
)

func TestMachiningCorrection175(t *testing.T) {
	a := fixture(t)
	owner := adminCookie(a)
	_, worker := machiningWorker(t, a, "correct-worker")
	session := a.sessions[hashToken(owner.Value)]
	if e := a.importMachining(machiningDraft(t, machiningSampleRows()), MachiningActor{}); e != nil {
		t.Fatal(e)
	}
	id := a.state.MachiningJobs[0].ID
	work := func(phase string, q int) {
		t.Helper()
		j := machiningFind(&a.state, id)
		if e := a.actMachining(worker, id, phase, "start", "", j.Revision, 0); e != nil {
			t.Fatal(e)
		}
		j = machiningFind(&a.state, id)
		runs := j.Cutting
		if phase == "milling1" {
			runs = j.MillingFirst
		}
		if phase == "milling2" {
			runs = j.Milling
		}
		if e := a.actMachining(worker, id, phase, "complete", machiningActive(runs).ID, j.Revision, q); e != nil {
			t.Fatal(e)
		}
	}
	work("cutting", 20)
	work("milling1", 12)
	j := machiningFind(&a.state, id)
	original := j.MillingFirst[0]
	revision := j.Revision
	if e := a.correctMachining(worker, id, "milling1", original.ID, "stage-quantity", "오입력", revision, 8); e == nil {
		t.Fatal("worker edit allowed")
	}
	beforeFailure := string(jsonRaw(a.state.MachiningJobs))
	sourceHash := a.state.LegacySourceHash
	a.state.LegacySourceHash = "force-persist-failure"
	if e := a.correctMachining(session, id, "milling1", original.ID, "stage-quantity", "저장실패검증", revision, 8); e == nil {
		t.Fatal("persist failure accepted")
	}
	if string(jsonRaw(a.state.MachiningJobs)) != beforeFailure {
		t.Fatal("failed correction changed jobs/audit")
	}
	a.state.LegacySourceHash = sourceHash
	if e := a.correctMachining(session, id, "milling1", original.ID, "stage-quantity", "오입력", revision, 8); e != nil {
		t.Fatal(e)
	}
	j = machiningFind(&a.state, id)
	if j.MillingFirst[0].Quantity != 8 || j.Corrections[0].Before.Quantity != 12 || !j.MillingFirst[0].Completed.Equal(*original.Completed) {
		t.Fatal("audit/time")
	}
	if e := a.correctMachining(session, id, "milling1", original.ID, "stage-cancel", "오입력", revision, 0); e == nil {
		t.Fatal("stale revision")
	}
	if e := a.actMachining(worker, id, "milling2", "start", "", j.Revision, 0); e != nil {
		t.Fatal(e)
	}
	j = machiningFind(&a.state, id)
	if e := a.correctMachining(session, id, "milling1", original.ID, "stage-cancel", "오입력", j.Revision, 0); e == nil {
		t.Fatal("downstream changed")
	}
	active := machiningActive(j.Milling)
	if e := a.correctMachining(session, id, "milling2", active.ID, "stage-cancel", "잘못 시작", j.Revision, 0); e != nil {
		t.Fatal(e)
	}
	work("milling2", 4)
	j = machiningFind(&a.state, id)
	run := j.Milling[0]
	if e := a.correctMachining(session, id, "milling2", run.ID, "stage-quantity", "수량 정정", j.Revision, 3); e != nil {
		t.Fatal(e)
	}
	if len(a.state.TeamNotices) != 2 || !a.state.TeamNotices[0].Withdrawn || a.state.TeamNotices[1].Quantity != 3 || a.state.TeamNotices[1].Purchase != "PO-001" {
		t.Fatal("notice correction")
	}
	j = machiningFind(&a.state, id)
	if e := a.machiningAdminAction(session, id, "receipt", run.ID, j.Revision, 0); e != nil {
		t.Fatal(e)
	}
	j = machiningFind(&a.state, id)
	receipt := j.Milling[0].ReceiptAt
	if e := a.correctMachining(session, id, "milling2", run.ID, "stage-quantity", "입고 확인 후 정정", j.Revision, 2); e != nil {
		t.Fatal(e)
	}
	j = machiningFind(&a.state, id)
	lastEdit := j.Corrections[len(j.Corrections)-1]
	if j.Milling[0].Quantity != 2 || j.Milling[0].ReceiptAt != nil || lastEdit.Before.ReceiptAt == nil || !lastEdit.Before.ReceiptAt.Equal(*receipt) {
		t.Fatal("original receipt should be audited and the corrected quantity should await receipt")
	}
	if e := a.machiningAdminAction(session, id, "receipt", run.ID, j.Revision, 0); e != nil {
		t.Fatal(e)
	}
	j = machiningFind(&a.state, id)
	beforeCancel := string(jsonRaw(j.Corrections))
	if e := a.correctMachining(session, id, "milling2", run.ID, "stage-cancel", "", j.Revision, 0); e != nil {
		t.Fatal(e)
	}
	j = machiningFind(&a.state, id)
	if len(j.Milling) != 0 || string(jsonRaw(j.Corrections)) != beforeCancel {
		t.Fatal("cancelled work still active or new correction history added")
	}
	if e := a.actMachining(worker, id, "milling2", "start", "", j.Revision, 0); e != nil {
		t.Fatal("cancelled quantity cannot be restarted", e)
	}
	restored, e := newApp(a.dir)
	if e != nil {
		t.Fatal(e)
	}
	if len(machiningFind(&restored.state, id).Corrections) != 3 {
		t.Fatal("audit persistence")
	}
}
func TestMachiningLab175(t *testing.T) {
	a := fixture(t)
	owner := adminCookie(a)
	worker, _ := machiningWorker(t, a, "lab-worker")
	csrf := a.sessions[hashToken(owner.Value)].CSRF
	a.state.MachiningTestRecipients = []string{""}
	if e := a.importMachining(machiningDraft(t, machiningSampleRows()), MachiningActor{}); e != nil {
		t.Fatal(e)
	}
	before := string(jsonRaw(a.state.MachiningJobs))
	path := "/machining-admin/test-items"
	if w := call(a, "POST", path, url.Values{"action": {"create"}}, owner); w.Code != 403 {
		t.Fatal("CSRF")
	}
	if w := call(a, "GET", path, nil, worker); w.Code != 403 {
		t.Fatal("worker lab access")
	}
	if w := call(a, "POST", path, url.Values{"csrf": {csrf}, "action": {"create"}, "length": {"1965"}, "quantity": {"20"}}, owner); w.Code != 303 {
		t.Fatal(w.Code, w.Body.String())
	}
	j := a.state.MachiningJobs[len(a.state.MachiningJobs)-1]
	id := j.ID
	if !j.Test || !strings.Contains(j.Part, "1965L") {
		t.Fatal("test marker")
	}
	if len(machiningSorted(&a.state)) != 2 {
		t.Fatal("test entered operating list")
	}
	for _, phase := range []string{"cutting", "milling1", "milling2"} {
		j = *machiningFind(&a.state, id)
		q := "20"
		if phase == "milling2" {
			q = "12"
		}
		w := call(a, "POST", path, url.Values{"csrf": {csrf}, "action": {"complete"}, "id": {id}, "revision": {fmtID(j.Revision)}, "phase": {phase}, "quantity": {q}}, owner)
		if w.Code != 303 {
			t.Fatal(w.Code, w.Body.String())
		}
	}
	n := a.state.TeamNotices[0]
	if !n.Test || n.Quantity != 12 || len(n.Recipients) != 1 || n.Purchase != j.Purchase {
		t.Fatal("test notice recipient/details")
	}
	if popupHeight(teamNoticeDesktop(n)) != 456 {
		t.Fatal("native layout")
	}
	if string(jsonRaw(a.state.MachiningJobs[:len(a.state.MachiningJobs)-1])) != before {
		t.Fatal("test modified operating jobs")
	}
	if w := call(a, "GET", path, nil, owner); w.Code != 200 || !strings.Contains(w.Body.String(), "바로 테스트하기") {
		t.Fatal("lab template", w.Code)
	}
	a.erpDBProbe = func(context.Context, string) ERPDBReport { return dbSyncSample() }
	if e := a.importMachining(MachiningDraft{Hash: "refresh-after-lab", Rows: []MachiningSource{{Purchase: "OTHER", Order: "OTHER", Part: "OTHER", Quantity: 1}}}, MachiningActor{}); e != nil {
		t.Fatal(e)
	}
	if machiningFind(&a.state, id).Missing {
		t.Fatal("ERP refresh marked test missing")
	}
}

func TestTestRecipientIsolation175(t *testing.T) {
	a := fixture(t)
	owner := adminCookie(a)
	csrf := a.sessions[hashToken(owner.Value)].CSRF
	assembly := teamManager(t, a, "assembly-test-admin", &AdminMenus{Production: true})
	machine := teamManager(t, a, "machine-test-admin", &AdminMenus{Machining: true})
	w := call(a, "POST", "/machining-admin/test-items", url.Values{"csrf": {csrf}, "action": {"recipients"}, "assembly_recipient": {assembly.AccountID}, "machining_recipient": {machine.AccountID}}, owner)
	if w.Code != 303 {
		t.Fatal(w.Code, w.Body.String())
	}
	if len(a.state.AssemblyTestRecipients) != 1 || len(a.state.MachiningTestRecipients) != 1 {
		t.Fatal("recipient save")
	}
	w = call(a, "POST", "/machining-admin/test-items", url.Values{"csrf": {csrf}, "action": {"assembly-notice"}}, owner)
	if w.Code != 303 {
		t.Fatal(w.Code)
	}
	n := a.state.TeamNotices[0]
	if !teamNoticeVisible(&a.state, n, assembly) || teamNoticeVisible(&a.state, n, machine) || teamNoticeVisible(&a.state, n, Session{}) {
		t.Fatal("assembly recipient leakage")
	}
	if a.desktopSnapshot().Unread != 0 {
		t.Fatal("unselected owner desktop receives test")
	}
	if w = call(a, "POST", "/machining-admin/test-items", url.Values{"csrf": {csrf}, "action": {"recipients"}, "machining_recipient": {assembly.AccountID}}, owner); w.Code != 409 {
		t.Fatal("wrong team recipient allowed")
	}
	restored, e := newApp(a.dir)
	if e != nil {
		t.Fatal(e)
	}
	if len(restored.state.AssemblyTestRecipients) != 1 || restored.state.AssemblyTestRecipients[0] != assembly.AccountID {
		t.Fatal("recipient restart")
	}
}
