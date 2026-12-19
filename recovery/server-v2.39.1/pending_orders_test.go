package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func pendingFixture(ctx context.Context, folder string) ERPDBReport {
	period, ok := ctx.Value(pendingPeriodKey{}).(erpDBPreviewRange)
	if !ok {
		return ERPDBReport{Connected: true, Status: "order_outstanding"}
	}
	day, _ := time.Parse("20060102", period.To)
	report := ERPDBReport{Connected: true, Status: "pending_purchases"}
	for i := 0; i < 54; i++ {
		vendor := "한빛테크"
		if i%2 == 1 {
			vendor = "푸른정밀"
		}
		report.PendingRows = append(report.PendingRows, pendingDBRow{pendingLine: pendingLine{Project: "시범 자동화 라인", Vendor: vendor, Code: fmt.Sprintf("DEMO-AX-%03d", i), Item: "모터 브래킷", Quantity: float64(i) + 1.5, Due: day.AddDate(0, 0, i-2).Format("20060102")}, Ordered: period.From})
	}
	return report
}
func TestPendingQuery(t *testing.T) {
	p := pendingPeriod(time.Date(2026, 1, 1, 17, 30, 0, 0, time.UTC))
	if p.From != "20251004" || p.To != "20260101" {
		t.Fatal(p)
	}
	cmd := erpDBPowerShellCommand(context.WithValue(context.Background(), pendingPeriodKey{}, p), "")
	b, _ := io.ReadAll(cmd.Stdin)
	s := string(b)
	if !strings.Contains(s, "$PendingPurchases=$true\n$DateFrom='20251004'\n$DateTo='20260101'") {
		t.Fatal("period")
	}
	_, q, _ := strings.Cut(s, "$pendingSql=@'")
	q, _, _ = strings.Cut(q, "'@")
	if !strings.Contains(q, "h.PURORD_DATE,112") || !strings.Contains(q, "BETWEEN @start AND @end") || !strings.Contains(q, "ISNULL(h.PUR_QTY,0)>ISNULL(h.IN_QTY,0)") || !strings.Contains(q, "h.UNT_CD=@unit") {
		t.Fatal(q)
	}
	for _, bad := range []string{"TRY_", "UPDATE ", "INSERT ", "DELETE ", "EXEC ", "SELECT *"} {
		if strings.Contains(strings.ToUpper(q), bad) {
			t.Fatal(bad)
		}
	}
	r := decodeDBProbe([]byte(`{"status":"pending_purchases","connected":true,"pending_rows":[
 {"project":"project","vendor":"v1","code":"P","item":"N","quantity":3.25,"due":"2026.01.02","ordered":"2025-10-04"},
 {"item":"late","ordered":"20260101","quantity":1,"due":"2025/12/29"},
 {"item":"other","ordered":"20260101","quantity":1},
 {"item":"zero","ordered":"20260101","quantity":0},
 {"item":"bad","ordered":"20251131","quantity":1},
 {"item":"old","ordered":"20251003","quantity":4},
 {"item":"future","ordered":"20260102","quantity":1}]}`))
	data := pendingList(r, p, time.Now())
	if len(data.Rows) != 3 || data.Rows[0].Item != "late" || data.Rows[1].Quantity != 3.25 || data.Rows[1].Due != "2026-01-02" || data.Rows[2].Due != "" {
		t.Fatalf("%+v", data)
	}
}
func TestPendingAccounts(t *testing.T) {
	a := fixture(t)
	owner := adminCookie(a)
	a.erpDBProbe = pendingFixture
	for _, role := range []string{"purchasing", "machining", "worker", "admin", ""} {
		id := "example" + role
		a.state.AdminAccounts = append(a.state.AdminAccounts, AdminAccount{ID: id, Enabled: true, Revision: 1, Role: role, Menus: &AdminMenus{Purchasing: true}})
		c := memberInspectorCookie(a, id)
		for _, url := range []string{"/pending-orders", "/pending-orders/data"} {
			w := call(a, "GET", url, nil, c)
			if (w.Code == 200) != (role == "admin" || role == "") {
				t.Fatal(role, url, w.Code)
			}
		}
	}
	for _, c := range []*http.Cookie{owner, memberInspectorCookie(a, "exampleadmin")} {
		w := call(a, "GET", "/pending-orders/data", nil, c)
		if w.Code != 200 || !strings.Contains(w.Body.String(), "DEMO-AX-000") || strings.Contains(w.Body.String(), "ordered") || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("read failure", w.Code)
		}
		if call(a, "POST", "/pending-orders/data", nil, c).Code != 405 {
			t.Fatal("write method")
		}
	}
	if call(a, "GET", "/pending-orders/data", nil).Code != 403 {
		t.Fatal("anonymous")
	}
	a.state.Integration.MobileEnabled = false
	a.state.Integration.Connection.PublicURL = "https://test.trycloudflare.com"
	req := httptest.NewRequest("GET", "https://test.trycloudflare.com/pending-orders/data", nil)
	req.AddCookie(owner)
	for _, enabled := range []bool{false, true} {
		a.state.Integration.MobileEnabled = enabled
		w := httptest.NewRecorder()
		a.ServeHTTP(w, req)
		if (w.Code == 200) != enabled {
			t.Fatal("external", enabled, w.Code)
		}
	}
}
func TestPendingConcurrentRevoke(t *testing.T) {
	a := fixture(t)
	c := adminCookie(a)
	started, release := make(chan struct{}), make(chan struct{})
	a.erpDBProbe = func(ctx context.Context, folder string) ERPDBReport {
		close(started)
		<-release
		return pendingFixture(ctx, folder)
	}
	result := make(chan int, 1)
	go func() { result <- call(a, "GET", "/pending-orders/data", nil, c).Code }()
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("probe not running")
	}
	a.mu.Lock()
	if a.pendingRead("", time.Now()) != a.pendingOrders {
		t.Fatal("job not shared")
	}
	delete(a.sessions, hashToken(c.Value))
	a.mu.Unlock()
	close(release)
	if <-result != 403 {
		t.Fatal("revoked session read ERP")
	}
}
func TestPendingBrowser249(t *testing.T) {
	if os.Getenv("ALPHA249_BROWSER") != "1" {
		t.Skip("browser")
	}
	a := fixture(t)
	a.erpDBProbe = pendingFixture
	owner := adminCookie(a)
	a.state.AdminAccounts = append(a.state.AdminAccounts, AdminAccount{ID: "quality", Name: "검사 담당", Role: "admin", Enabled: true, Revision: 1, Menus: &AdminMenus{Production: true}})
	member := memberInspectorCookie(a, "quality")
	srv := httptest.NewServer(a)
	defer srv.Close()
	cmd := exec.Command("node", "audit/browser-pending-v1.4.249.cjs", srv.URL, owner.Name, owner.Value, member.Value)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
}
