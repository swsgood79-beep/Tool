package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"testing"
	"time"
)

func sheetFixture(order string) ERPDBReport {
	r := ERPDBReport{Status: "process_parts", Connected: true}
	if order == "EMPTY" {
		return r
	}
	counts := []int{8, 39}
	amounts := []string{"10.000", "2"}
	if order == "SPLIT" {
		counts = []int{8, 8}
		amounts = []string{"4.00", "6"}
	}
	if order == "UNKNOWN" {
		counts = []int{8}
		amounts = []string{""}
	}
	for line, count := range counts {
		for i := 0; i < count; i++ {
			name := []string{"LM GUIDE", "LM BLOCK", "SENSOR", "MOTOR", "REDUCER", "TIMING BELT", "MOTOR PULLEY", "SCREW PULLEY"}[i%8]
			code := []string{"TEST-LM-20", "TEST-BLOCK-20", "TEST-SENSOR-01", "TEST-MOTOR-400", "TEST-R10", "TEST-BELT-S3M", "TEST-PULLEY-1", "TEST-PULLEY-2"}[i%8]
			spec := ""
			if count == 39 && i == 1 {
				spec = strings.Repeat("가상 긴 규격 ", 12)
				code = strings.Repeat("LONG-CODE-", 10)
			}
			if count == 39 && i == 2 {
				name = "<b>TEST</b>"
			}
			r.ProcessParts = append(r.ProcessParts, processPart{Unit: "100", RobotQty: amounts[line], Order: order, Line: fmt.Sprint(line + 1), Robot: "MR080-NR-1300-40N-R10-V3", Date: "20260101", Request: "SAMPLE", Sequence: fmt.Sprint(100*line + i + 1), Name: name, Code: code, Spec: spec, Quantity: []string{"2.000", "4", "3", "1", "1", "1", "1", "1"}[i%8]})
		}
	}
	return r
}

func TestProcessSheetQuality(t *testing.T) {
	for _, mode := range []string{"good", "duplicate", "wrong", "busy", "unlinked", "truncated", "empty", "disconnected"} {
		r := sheetFixture("SAMPLE")
		j := processSheetJob{Order: "SAMPLE", Busy: true, Rows: r.ProcessParts}
		switch mode {
		case "duplicate":
			r.ProcessParts[1].Sequence = r.ProcessParts[0].Sequence
		case "wrong":
			r.ProcessParts[0].Order = "OTHER"
		case "busy":
			r.Status = "failed"
		case "unlinked":
			r.ProcessParts[0].Line = ""
		case "truncated":
			r.Truncated = true
		case "empty":
			r.ProcessParts = nil
		case "disconnected":
			r.Connected = false
		}
		j.finish(r)
		if j.Busy || j.Message == "" || (len(j.Rows) == 47) != (mode == "good") || mode != "good" && len(j.Rows) != 0 {
			t.Fatal(mode)
		}
	}
	cmd := erpDBPowerShellCommand(context.WithValue(context.Background(), processPartsKey{}, "T'12"), "")
	body, _ := io.ReadAll(cmd.Stdin)
	if !strings.Contains(string(body), "$CertificateOrder='T''12'") || !strings.Contains(string(body), "FROM dbo.DEMREQ_HIS d") || strings.Contains(string(body), "PDTCMD_HIS") {
		t.Fatal("command mapping")
	}
	if regexp.MustCompile(`(?i)\b(INSERT|DELETE|MERGE|EXEC|DROP|UPDATE|ALTER|CREATE|PDTCMD_MST|PDTCMD_HIS|INSCER_MST)\b`).MatchString(erpProcessPartsScript) {
		t.Fatal("must be a read-only pre-assembly query")
	}
	for _, clause := range []string{"FROM dbo.RCVORD_HIS h", "MAX(h.RCV_QTY)", "HAVING COUNT(*)=1", "r.UNT_CD=d.UNT_CD", "r.RCVORD_NO=d.RCVORD_NO", "r.RCVORD_SEQ=d.RCVORD_SEQ", "r.ITM_CD=d.MITM_CD"} {
		if !strings.Contains(erpProcessPartsScript, clause) {
			t.Fatal("missing robot quantity condition", clause)
		}
	}
}
func TestProcessSheetHTTP(t *testing.T) {
	a := fixture(t)
	owner := adminCookie(a)
	worker, _ := machiningWorker(t, a, "sheet-worker")
	csrf := a.sessions[hashToken(owner.Value)].CSRF
	for _, route := range []string{processSheetPath, processSheetPath + "/status"} {
		if call(a, "GET", route, nil, worker).Code != 403 {
			t.Fatal("worker scope")
		}
	}
	if call(a, "POST", processSheetPath, url.Values{"order": {"TEST"}}, owner).Code != 403 {
		t.Fatal("csrf")
	}
	a.erpCertificateProbe = func(ctx context.Context, folder string) ERPDBReport {
		return sheetFixture(ctx.Value(processPartsKey{}).(string))
	}
	before := string(jsonRaw(a.state))
	f := url.Values{"csrf": {csrf}, "order": {"test"}}
	w := call(a, "POST", processSheetPath, f, owner)
	var j processSheetJob
	if w.Code != 202 || json.Unmarshal(w.Body.Bytes(), &j) != nil || j.ID == "" {
		t.Fatal(w.Code, w.Body.String())
	}
	if call(a, "GET", processSheetPath+"/status?id=bad", nil, owner).Code != 409 {
		t.Fatal("stale results")
	}
	for i := 0; i < 100; i++ {
		w = call(a, "GET", processSheetPath+"/status?id="+j.ID, nil, owner)
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &j) != nil {
			t.Fatal("poll")
		}
		if !j.Busy {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if j.Busy || len(j.Rows) != 47 || j.Rows[0].RobotQty != "10.000" || j.Order != "TEST" || a.erpCertificates != nil || before != string(jsonRaw(a.state)) {
		t.Fatal("requisition before assembly", j.Message)
	}
}
func TestProcessSheetBrowser246(t *testing.T) {
	if os.Getenv("ALPHA246_BROWSER") != "1" {
		t.Skip("optional Chromium")
	}
	a := fixture(t)
	owner := adminCookie(a)
	a.erpCertificateProbe = func(ctx context.Context, _ string) ERPDBReport {
		return sheetFixture(ctx.Value(processPartsKey{}).(string))
	}
	server := httptest.NewServer(http.HandlerFunc(a.ServeHTTP))
	defer server.Close()
	cmd := exec.Command("node", "audit/process-sheet-v1.4.246.cjs", server.URL, string(jsonRaw(map[string]string{"name": owner.Name, "value": owner.Value})))
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if e := cmd.Run(); e != nil {
		t.Fatal(e)
	}
}
