package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"sync/atomic"
	"testing"
)

func outstanding138Rows() []OrderOutstandingRow {
	a := "TEST-ROBOT-A-LONG-1234567890123456789012345678901234567890"
	b := "TEST-ROBOT-B-LONG-1234567890123456789012345678901234567890"
	return []OrderOutstandingRow{
		{Order: "TEST-001", Robot: a, Item: "가상 ENCODER", Part: "TEST-PART-ENCODER-12345678901234567890123456789012345678901234567890", Quantity: 2, Customer: "가상 공급사 A", Due: "20261115", Purchase: "TEST-PO-00317"},
		{Order: "TEST-001", Robot: a, Item: "가상 BASE", Part: "TEST-PART-BASE", Quantity: 2, Customer: "가공사업부", Due: "20261124", Purchase: "TEST-PO-00327"},
		{Order: "TEST-001", Robot: a, Item: "가상 SCALE", Part: "TEST-PART-SCALE", Quantity: 2, Customer: "가상 공급사 A", Due: "20261118", Purchase: "TEST-PO-00317"},
		{Order: "TEST-001", Robot: a, Item: "가상 MAIN COVER", Part: "TEST-PART-COVER", Quantity: 2, Customer: "가공사업부", Due: "20261124", Purchase: "TEST-PO-00327"},
		{Order: "TEST-001", Robot: b, Item: "가상 SLIDE TABLE", Part: "TEST-PART-SLIDE", Quantity: 4, Customer: "가상 공급사 B", Due: "20261125", Purchase: "TEST-PO-00317"},
		{Order: "TEST-001", Robot: b, Item: "가상 COVER", Part: "", Quantity: 1.5, Customer: "가상 공급사 C", Due: "20261201", Purchase: ""},
	}
}
func TestOutstandingDialog138Browser(t *testing.T) {
	if os.Getenv("ALPHA138_BROWSER") != "1" {
		t.Skip("optional Chromium")
	}
	a, id, _ := cardOutstandingFixture(t)
	owner := adminCookie(a)
	before := string(jsonRaw(a.state))
	var mode atomic.Value
	mode.Store("normal")
	a.erpDBProbe = func(ctx context.Context, _ string) ERPDBReport {
		m := mode.Load().(string)
		if m == "error" {
			return ERPDBReport{Status: "failed", Stage: "connect"}
		}
		r := ERPDBReport{Status: "order_outstanding", Connected: true}
		if m == "zero" {
			return r
		}
		orders, _ := ctx.Value(erpOrderOutstandingBatchKey{}).([]string)
		for _, order := range orders {
			if order == "TEST-001" {
				if m == "long" {
					for i := 0; i < 10; i++ {
						for _, row := range outstanding138Rows() {
							row.Item += fmt.Sprintf(" 가상행%02d", i)
							r.OutstandingRows = append(r.OutstandingRows, row)
						}
					}
				} else {
					r.OutstandingRows = outstanding138Rows()
					if m == "compact" {
						r.OutstandingRows[0].Part = "TEST-PART-ENC"
					}
				}
			}
		}
		return r
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/synthetic-outstanding138-mode" {
			switch m := r.URL.Query().Get("value"); m {
			case "normal", "compact", "long", "error", "zero":
				mode.Store(m)
				a.mu.Lock()
				a.outstandingCards = nil
				a.mu.Unlock()
				w.WriteHeader(204)
			default:
				http.Error(w, "bad test mode", 400)
			}
			return
		}
		a.ServeHTTP(w, r)
	}))
	defer server.Close()
	options := map[string]any{"owner": map[string]string{"name": owner.Name, "value": owner.Value}, "id": id, "board": a.state.Board}
	command := exec.Command("node", "audit/browser-outstanding-v1.4.138.cjs", server.URL, string(jsonRaw(options)))
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
	if e := command.Run(); e != nil {
		t.Fatal(e)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if before != string(jsonRaw(a.state)) {
		t.Fatal("view/search/grouping modified operating data")
	}
}
