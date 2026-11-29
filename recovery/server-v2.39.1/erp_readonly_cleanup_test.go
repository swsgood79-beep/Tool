package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestERPAutoReceiptRetiredWithoutProbeOrDataDeletion133(t *testing.T) {
	a := fixture(t)
	owner := adminCookie(a)
	calls := 0
	a.erpDBProbe = func(context.Context, string) ERPDBReport { calls++; return ERPDBReport{Status: "ok", Connected: true} }
	saved := []string{"erp-observer-pending.dat", "ERP-receipt-observation-synthetic.dat", "ERP-ui-receipt-check-synthetic.dat"}
	for _, name := range saved {
		if e := os.WriteFile(filepath.Join(a.dir, name), []byte("synthetic existing backup"), 0600); e != nil {
			t.Fatal(e)
		}
	}
	before := string(jsonRaw(a.state))
	for _, mode := range []string{"receipt", "observe-access", "receipt-contract", "ui-receipt"} {
		response := call(a, "POST", "/machining-admin/db-check", url.Values{"csrf": {"admin-csrf"}, "mode": {mode}}, owner)
		if response.Code != 410 {
			t.Fatal(mode, response.Code, response.Body.String())
		}
	}
	for _, path := range []string{"/machining-admin/receipt-observer", "/machining-admin/receipt-observer/download", "/erp-receipt-helper/prepare"} {
		for _, method := range []string{"GET", "POST"} {
			if response := call(a, method, path, url.Values{"action": {"recover"}}, owner); response.Code != 410 {
				t.Fatal(path, response.Code)
			}
		}
	}
	if calls != 0 || a.erpDBBusy || before != string(jsonRaw(a.state)) {
		t.Fatal("retired action touched probe or operating state")
	}
	for _, name := range saved {
		b, e := os.ReadFile(filepath.Join(a.dir, name))
		if e != nil || string(b) != "synthetic existing backup" {
			t.Fatal("existing backup modified", name, e)
		}
	}
	raw := []byte(`{"status":"receipt_contract","receipt_definitions":[{"definition":"PRIVATE-CONTENT"}],"ui_receipt":{"elements":[{"name":"PRIVATE-CONTENT"}]},"receipt_metadata":[{"detail":"PRIVATE-CONTENT"}],"observation":{"events":[{"text":"PRIVATE-CONTENT"}]}}`)
	if r := decodeDBProbe(raw); r.Status != "failed" || strings.Contains(string(jsonRaw(r)), "PRIVATE") {
		t.Fatal("retired report fields accepted")
	}
	for _, path := range []string{"erp-ui-receipt.ps1", "erp-ui-msaa.cs", "erp-observation.ps1", "erp-receipt-metadata.ps1", "erp-receipt-contract.ps1"} {
		if _, e := os.Stat(path); !os.IsNotExist(e) {
			t.Fatal("obsolete runtime retained", path)
		}
	}
	cmd := erpDBPowerShellCommand(context.Background(), "")
	b, e := io.ReadAll(cmd.Stdin)
	if e != nil {
		t.Fatal(e)
	}
	for _, word := range []string{"RECEIPT_CONTRACT_SCRIPT", "OBSERVATION_SCRIPT", "ReceiptMetadata", "ObservationAccess", "AccessibleObjectFromWindow", "CREATE EVENT SESSION"} {
		if strings.Contains(string(b), word) {
			t.Fatal("removed script injected", word)
		}
	}
}
func TestERPReadonlyCleanupBrowser133(t *testing.T) {
	if os.Getenv("ALPHA133_BROWSER") != "1" {
		t.Skip("optional Chromium")
	}
	a, id, _ := cardOutstandingFixture(t)
	owner := adminCookie(a)
	a.erpDBProbe = func(ctx context.Context, _ string) ERPDBReport {
		if _, ok := erpDBPreviewOptions(ctx); ok {
			return ERPDBReport{Status: "purchase_preview", Connected: true, PurchaseRows: []ERPDBPurchase{}}
		}
		if _, ok := ctx.Value(erpOrderOutstandingBatchKey{}).([]string); ok {
			return ERPDBReport{Status: "order_outstanding", Connected: true, OutstandingRows: []OrderOutstandingRow{{Order: "TEST-001", Robot: "TEST-ROBOT-LONG-123456789012345678901234567890", Item: "가상 BASE", Quantity: 4, Customer: "가상 공급사", Due: "20261201", Purchase: "TEST-PO-0001"}}}
		}
		return ERPDBReport{Status: "ok", Connected: true, Columns: []ERPDBColumn{{Schema: "dbo", Object: "SYNTH_ITEMS", Column: "PART", Type: "nvarchar"}}}
	}
	before := string(jsonRaw(a.state))
	server := httptest.NewServer(http.HandlerFunc(a.ServeHTTP))
	defer server.Close()
	options := map[string]any{"owner": map[string]string{"name": owner.Name, "value": owner.Value}, "id": id, "board": a.state.Board}
	command := exec.Command("node", "audit/browser-erp-readonly-v1.4.133.cjs", server.URL, string(jsonRaw(options)))
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
	if e := command.Run(); e != nil {
		t.Fatal(e)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if before != string(jsonRaw(a.state)) {
		t.Fatal("readonly browser changed operating data")
	}
}
