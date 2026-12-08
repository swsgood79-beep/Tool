package main

import (
	"net/http/httptest"
	"os"
	"os/exec"
	"testing"
)

func TestManage175Browser(t *testing.T) {
	if os.Getenv("MANAGE175_BROWSER") != "1" {
		t.Skip("synthetic browser")
	}
	a := fixture(t)
	owner := adminCookie(a)
	assembly := teamManager(t, a, "assembly175", &AdminMenus{Production: true})
	machine := teamManager(t, a, "machine175", &AdminMenus{Machining: true})
	ac := memberInspectorCookie(a, assembly.AccountID)
	mc := memberInspectorCookie(a, machine.AccountID)
	_, worker := machiningWorker(t, a, "correction175")
	if e := a.importMachining(machiningDraft(t, machiningSampleRows()), MachiningActor{}); e != nil {
		t.Fatal(e)
	}
	id := a.state.MachiningJobs[0].ID
	for _, phase := range []string{"cutting", "milling1"} {
		j := machiningFind(&a.state, id)
		if e := a.actMachining(worker, id, phase, "start", "", j.Revision, 0); e != nil {
			t.Fatal(e)
		}
		j = machiningFind(&a.state, id)
		runs := j.Cutting
		q := 20
		if phase == "milling1" {
			runs = j.MillingFirst
			q = 12
		}
		if e := a.actMachining(worker, id, phase, "complete", machiningActive(runs).ID, j.Revision, q); e != nil {
			t.Fatal(e)
		}
	}
	srv := httptest.NewServer(a)
	defer srv.Close()
	cfg := map[string]any{"normal_id": id, "owner": map[string]string{"name": owner.Name, "value": owner.Value}, "assembly": map[string]string{"name": ac.Name, "value": ac.Value}, "machine": map[string]string{"name": mc.Name, "value": mc.Value}}
	cmd := exec.Command("node", "audit/browser-manage-v1.4.176.cjs", srv.URL, string(jsonRaw(cfg)))
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if e := cmd.Run(); e != nil {
		t.Fatal(e)
	}
}
