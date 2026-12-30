package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRobotOrderLookup(t *testing.T) {
	a := fixture(t)
	a.state.Projects[0].Number = "A261201-006"
	num := a.state.Projects[0].Number
	calls := 0
	a.erpDBProbe = func(ctx context.Context, folder string) ERPDBReport {
		calls++
		if ctx.Value(robotOrderKey{}) != num {
			t.Fatal("untrusted order")
		}
		if !a.mu.TryLock() {
			t.Fatal("application lock held")
		}
		a.mu.Unlock()
		return decodeDBProbe([]byte(`{"status":"robot_order","connected":true,"robot_lines":[{"number":"A261201-006","item":"DNC-01","qty":"2.000"},{"number":"A261201-006","item":"DNC-02","qty":"1"},{"number":"A261201-006","item":"DNC-01","qty":"6"}]}`))
	}
	path := "/robot-order/" + a.state.Board + "?project=" + fmtID(a.state.Projects[0].ID)
	w := call(a, "GET", path+"&order=other", nil)
	var result struct {
		Total int
		Items []robotItem
	}
	if w.Code != 200 || w.Header().Get("Cache-Control") != "no-store" || json.Unmarshal(w.Body.Bytes(), &result) != nil || result.Total != 9 || len(result.Items) != 2 || result.Items[0].Quantity != 8 {
		t.Fatal(w.Code, w.Body.String())
	}
	if call(a, "GET", "/robot-order/wrong?project=1", nil).Code != 404 {
		t.Fatal("board")
	}
	if call(a, "POST", path, nil).Code == 200 {
		t.Fatal("post")
	}
	page := call(a, "GET", "/work/"+a.state.Board, nil)
	if !strings.Contains(page.Body.String(), "robot-order-v1.4.292.js") || !strings.Contains(page.Body.String(), "material-receipts-board") {
		t.Fatal("markup")
	}
	a.state.Projects[0].Hidden = true
	if call(a, "GET", path, nil).Code != 404 || calls != 1 {
		t.Fatal("visibility or eager calls")
	}
}
func TestRobotOrderValidation(t *testing.T) {
	for _, row := range []robotLine{{"other", "A", "1"}, {"n", "A", "-1"}, {"n", "A", "0.5"}, {"n", "", "2"}} {
		if _, _, ok := robotSummary("n", ERPDBReport{Connected: true, Status: "robot_order", RobotLines: []robotLine{row}}); ok {
			t.Fatal("invalid row")
		}
	}
	if _, _, ok := robotSummary("n", ERPDBReport{Connected: true, Status: "robot_order", Truncated: true}); ok {
		t.Fatal("partial")
	}
	cmd := erpDBPowerShellCommand(context.WithValue(context.Background(), robotOrderKey{}, "A'01"), "")
	b, _ := io.ReadAll(cmd.Stdin)
	for _, part := range []string{"$RobotOrder='A''01'", "FROM dbo.RCVORD_HIS R", "R.UNT_CD=@unit AND R.RCVORD_NO=@orderNo", "R.ITM_CD,R.RCV_QTY"} {
		if !strings.Contains(string(b), part) {
			t.Fatal(part)
		}
	}
}
func TestRobotOrderStale(t *testing.T) {
	a := fixture(t)
	a.erpDBProbe = func(ctx context.Context, _ string) ERPDBReport {
		a.mu.Lock()
		a.state.Projects[0].Number = "changed"
		a.mu.Unlock()
		return ERPDBReport{Status: "robot_order", Connected: true}
	}
	w := httptest.NewRecorder()
	a.ServeHTTP(w, httptest.NewRequest("GET", "http://127.0.0.1:18791/robot-order/"+a.state.Board+"?project="+fmtID(a.state.Projects[0].ID), nil))
	if w.Code != 409 {
		t.Fatal(w.Code)
	}
}
