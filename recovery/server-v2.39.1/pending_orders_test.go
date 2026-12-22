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
	if directory, _ := ctx.Value(pendingVendorsKey{}).(bool); directory {
		names := []string{"한빛테크", "푸른정밀", "  한빛테크 ", "", " 한빛 부품 ", "해솔정밀기계"}
		for i := 0; i < 125; i++ {
			names = append(names, fmt.Sprintf("예시상사 %03d", i))
		}
		return ERPDBReport{Connected: true, Status: "pending_vendors", VendorNames: names}
	}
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
		if i >= 48 {
			vendor = "한빛테크"
		}
		if i == 53 {
			vendor = ""
		}
		report.PendingRows = append(report.PendingRows, pendingDBRow{pendingLine: pendingLine{Project: "시범 자동화 라인", Order: fmt.Sprintf("AB1234-%03d", i/6+1), Purchase: fmt.Sprintf("TEST-%05d", i+1), Vendor: vendor, Code: fmt.Sprintf("DEMO-AX-%03d", i), Item: "모터 브래킷", Quantity: float64(i) + 1.5, Due: day.AddDate(0, 0, i-2).Format("20060102")}, Ordered: period.From})
	}
	if exclude, _ := ctx.Value(pendingExcludeDeliveredKey{}).(bool); exclude {
		report.PendingRows = report.PendingRows[6:]
	}
	return report
}
func TestPendingExcludeDelivered(t *testing.T) {
	a := fixture(t)
	owner := adminCookie(a)
	a.erpDBProbe = pendingFixture
	for _, v := range []string{"1", "0", "1", ""} {
		url := "/pending-orders/data"
		if v != "" {
			url += "?excludeDelivered=" + v
		}
		w := call(a, "GET", url, nil, owner)
		if w.Code != 200 || strings.Contains(w.Body.String(), "AB1234-001") != (v != "1") || !strings.Contains(w.Body.String(), "AB1234-002") {
			t.Fatal("delivery filter or cache", v, w.Code)
		}
		ctx := context.WithValue(context.Background(), pendingPeriodKey{}, pendingPeriod(time.Now()))
		cmd := erpDBPowerShellCommand(context.WithValue(ctx, pendingExcludeDeliveredKey{}, v == "1"), "")
		b, _ := io.ReadAll(cmd.Stdin)
		if strings.Contains(string(b), "$ExcludeDelivered=$true") != (v == "1") || !strings.Contains(string(b), "dbo.PDTDEV_HIS d") || !strings.Contains(string(b), "HAVING SUM(CAST(d.DEV_QTY") {
			t.Fatal("probe", v)
		}
	}
	for _, v := range []string{"bogus", "1&excludeDelivered=0"} {
		if w := call(a, "GET", "/pending-orders/data?excludeDelivered="+v, nil, owner); w.Code != 400 {
			t.Fatal(v, w.Code)
		}
	}
}
func TestPendingQuery(t *testing.T) {
	p := pendingPeriod(time.Date(2026, 1, 1, 17, 30, 0, 0, time.UTC))
	if p.From != "20251201" || p.To != "20260101" {
		t.Fatal(p)
	}
	cmd := erpDBPowerShellCommand(context.WithValue(context.Background(), pendingPeriodKey{}, p), "")
	b, _ := io.ReadAll(cmd.Stdin)
	s := string(b)
	if !strings.Contains(s, "$PendingPurchases=$true\n$DateFrom='20251201'\n$DateTo='20260101'") {
		t.Fatal("period")
	}
	_, q, _ := strings.Cut(s, "$pendingSql=@'")
	q, _, _ = strings.Cut(q, "'@")
	if !strings.Contains(q, "__ORDER__ AS SalesOrder") || !strings.Contains(s, "h.RCVORD_NO") || !strings.Contains(s, "m.RCVORD_NO") || !strings.Contains(q, "h.PURORD_DATE,112") || !strings.Contains(q, "BETWEEN @start AND @end") || !strings.Contains(q, "ISNULL(h.PUR_QTY,0)>ISNULL(h.IN_QTY,0)") || !strings.Contains(q, "h.UNT_CD=@unit") {
		t.Fatal(q)
	}
	for _, bad := range []string{"TRY_", "UPDATE ", "INSERT ", "DELETE ", "EXEC ", "SELECT *"} {
		if strings.Contains(strings.ToUpper(q), bad) {
			t.Fatal(bad)
		}
	}
	r := decodeDBProbe([]byte(`{"status":"pending_purchases","connected":true,"pending_rows":[
 {"project":"project","order":"  DEMO-001  ","vendor":"v1","code":"P","item":"N","quantity":3.25,"due":"2026.01.02","ordered":"2026-01-01"},
 {"item":"late","ordered":"20260101","quantity":1,"due":"2025/12/29"},
 {"item":"other","ordered":"20260101","quantity":1},
 {"item":"zero","ordered":"20260101","quantity":0},
 {"item":"bad","ordered":"20251131","quantity":1},
 {"item":"before","ordered":"20251130","quantity":1},
 {"item":"start","ordered":"20251201","quantity":1,"due":"20260103"},
 {"item":"old","ordered":"20251003","quantity":4},
 {"item":"future","ordered":"20260102","quantity":1}]}`))
	data := pendingList(r, p, time.Now())
	if len(data.Rows) != 4 || data.Rows[0].Item != "late" || data.Rows[1].Order != "DEMO-001" || data.Rows[1].Quantity != 3.25 || data.Rows[1].Due != "2026-01-02" || data.Rows[2].Item != "start" || data.Rows[3].Due != "" {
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
		for _, url := range []string{"/pending-orders", "/pending-orders/data", "/pending-orders/vendors"} {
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
	for _, revokeMenu := range []bool{false, true} {
		a := fixture(t)
		teamManager(t, a, "legacy", nil)
		c := memberInspectorCookie(a, "legacy")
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
		if a.pendingRead("", pendingPeriod(time.Now()), time.Now(), true, false) != a.pendingOrders {
			t.Fatal("job not shared")
		}
		if revokeMenu {
			adminAccount(&a.state, "legacy").PendingOff = true
		} else {
			delete(a.sessions, hashToken(c.Value))
		}
		a.mu.Unlock()
		close(release)
		if <-result != 403 {
			t.Fatal("revoked session read ERP")
		}
	}
}
func TestPendingBrowser267(t *testing.T) {
	if os.Getenv("ALPHA267_BROWSER") != "1" {
		t.Skip("browser")
	}
	a := fixture(t)
	a.erpDBProbe = pendingFixture
	owner := adminCookie(a)
	a.state.AdminAccounts = append(a.state.AdminAccounts, AdminAccount{ID: "quality", Name: "검사 담당", Role: "admin", Enabled: true, Revision: 1, Menus: &AdminMenus{Production: true}})
	member := memberInspectorCookie(a, "quality")
	srv := httptest.NewServer(a)
	defer srv.Close()
	cmd := exec.Command("node", "audit/browser-pending-v1.4.267.cjs", srv.URL, owner.Name, owner.Value, member.Value)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
}

func TestPendingRangeAndVendors(t *testing.T) {
	a := fixture(t)
	c := adminCookie(a)
	a.erpDBProbe = pendingFixture
	for _, bad := range []string{"from=2024-02-28", "to=2024-02-29", "from=2025-02-29&to=2025-03-01", "from=2025-01-01&to=2024-12-31", "from=2025-01-01&to=2025-01-02&to=2025-03-02", "from=xxx&to=xxx"} {
		if w := call(a, "GET", "/pending-orders/data?"+bad, nil, c); w.Code != 400 {
			t.Fatal(bad, w.Code)
		}
	}
	for _, day := range []string{"2024-02-29", "2025-01-01", "2024-02-29"} {
		w := call(a, "GET", "/pending-orders/data?from="+day+"&to="+day, nil, c)
		if w.Code != 200 {
			t.Fatal(w.Code)
		}
		for _, want := range []string{`"from":"` + day + `"`, `"to":"` + day + `"`, `"today":"` + time.Now().Format(time.DateOnly) + `"`, `"purchase":"TEST-00001"`, `"vendor":"거래처명 미확인"`} {
			if !strings.Contains(w.Body.String(), want) {
				t.Fatal(want)
			}
		}
	}
	q, _, _ := strings.Cut(erpDBScript, "}elseif($OutstandingOrder")
	for _, required := range []string{"GROUP BY src.SupplierCode", "MIN(src.LocalName) IS NULL", "MIN(src.AnyName)=MAX(src.AnyName)", "h.PURORD_NO,", "$purchase=([string]$rd[6]).Trim()", "purchase=$purchase"} {
		if !strings.Contains(q, required) {
			t.Fatal(required)
		}
	}
	if strings.Contains(q, "$vendor=([string]$rd[6]") {
		t.Fatal("supplier code exposed")
	}
}

func TestPendingRefresh(t *testing.T) {
	a := fixture(t)
	c := adminCookie(a)
	count := 0
	a.erpDBProbe = func(ctx context.Context, folder string) ERPDBReport {
		count++
		return pendingFixture(ctx, folder)
	}
	for _, test := range []struct {
		suffix string
		want   int
	}{{"", 1}, {"", 1}, {"&refresh=1", 2}, {"", 2}} {
		w := call(a, "GET", "/pending-orders/data?from=2024-02-29&to=2024-03-01"+test.suffix, nil, c)
		if w.Code != 200 || count != test.want {
			t.Fatal(w.Code, count, test)
		}
	}
}

func TestPendingFromPreviousMonthStart(t *testing.T) {
	for _, tc := range []struct{ today, from string }{
		{"2026-12-21", "2026-11-01"},
		{"2027-01-01", "2026-12-01"},
		{"2024-02-29", "2024-01-01"},
		{"2024-03-31", "2024-02-01"},
		{"2025-03-31", "2025-02-01"},
		{"2026-05-31", "2026-04-01"},
		{"2026-03-01", "2026-02-01"},
	} {
		now, err := time.ParseInLocation(time.DateOnly, tc.today, kst)
		if err != nil {
			t.Fatal(err)
		}
		for _, query := range []string{"", "refresh=1"} {
			period, ok := requestedPendingPeriod(query, now)
			if !ok || pendingDate(period.From) != tc.from || pendingDate(period.To) != tc.today {
				t.Errorf("today=%s query=%q got=%+v want start=%s", tc.today, query, period, tc.from)
			}
		}
	}
}

func TestPendingVendorDirectory(t *testing.T) {
	a := fixture(t)
	owner := adminCookie(a)
	const path = "/pending-orders/vendors"
	if call(a, "GET", path, nil).Code != 403 || call(a, "POST", path, nil, owner).Code != 405 {
		t.Fatal("directory authorization")
	}
	calls := 0
	a.erpDBProbe = func(ctx context.Context, folder string) ERPDBReport {
		calls++
		if ctx.Value(pendingPeriodKey{}) != nil || ctx.Value(pendingVendorsKey{}) != true {
			return ERPDBReport{}
		}
		return decodeDBProbe([]byte(`{"status":"pending_vendors","connected":true,"vendor_names":["미발주 업체"," 미발주 업체 "," ","공통 업체"],"private":"hidden"}`))
	}
	for _, suffix := range []string{"", "?from=2024-01-01&to=2024-01-01"} {
		w := call(a, "GET", path+suffix, nil, owner)
		if w.Code != 200 || strings.TrimSpace(w.Body.String()) != `{"vendors":["미발주 업체","공통 업체"]}` || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal(w.Code, w.Body.String())
		}
	}
	if calls != 1 {
		t.Fatal(calls)
	}
	ctx := context.WithValue(context.Background(), pendingVendorsKey{}, true)
	cmd := erpDBPowerShellCommand(ctx, "")
	b, _ := io.ReadAll(cmd.Stdin)
	if !strings.Contains(string(b), "$PendingVendors=$true") {
		t.Fatal("vendor query not dispatched")
	}
	_, q, _ := strings.Cut(string(b), "$vendorSql=@'")
	q, _, _ = strings.Cut(q, "'@")
	if !strings.Contains(q, "FROM dbo.CSTMST_INFO") || strings.Contains(q, "PURORD") || strings.Contains(q, "@unit") || strings.Contains(q, "TOP ") {
		t.Fatal(q)
	}
}
func TestPendingVendorRevocation(t *testing.T) {
	a := fixture(t)
	c := adminCookie(a)
	started, release := make(chan struct{}), make(chan struct{})
	a.erpDBProbe = func(ctx context.Context, folder string) ERPDBReport {
		close(started)
		<-release
		return pendingFixture(ctx, folder)
	}
	result := make(chan int, 1)
	go func() { result <- call(a, "GET", "/pending-orders/vendors", nil, c).Code }()
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("directory not running")
	}
	a.mu.Lock()
	delete(a.sessions, hashToken(c.Value))
	a.mu.Unlock()
	close(release)
	if <-result != 403 {
		t.Fatal("revoked access")
	}
}
