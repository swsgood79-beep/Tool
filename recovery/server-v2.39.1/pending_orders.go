package main

import (
	"context"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

type pendingPeriodKey struct{}
type pendingExcludeDeliveredKey struct{}
type pendingLine struct {
	Order    string  `json:"order"`
	Purchase string  `json:"purchase"`
	Project  string  `json:"project"`
	Vendor   string  `json:"vendor"`
	Code     string  `json:"code"`
	Item     string  `json:"item"`
	Due      string  `json:"due"`
	Quantity float64 `json:"quantity"`
}
type pendingDBRow struct {
	pendingLine
	Ordered string `json:"ordered"`
}
type pendingResult struct {
	To        string        `json:"to"`
	Rows      []pendingLine `json:"rows"`
	AsOf      string        `json:"asOf"`
	Today     string        `json:"today"`
	From      string        `json:"from"`
	Truncated bool          `json:"truncated"`
	Error     string        `json:"error,omitempty"`
}
type pendingLoad struct {
	done             chan struct{}
	folder           string
	period           erpDBPreviewRange
	excludeDelivered bool
	result           pendingResult
	expires          time.Time
}

func pendingDate(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 10 && (s[10] == ' ' || s[10] == 'T') {
		s = s[:10]
	}
	s = strings.NewReplacer("-", "", "/", "", ".", "").Replace(s)
	if len(s) > 8 && (s[8] == ' ' || s[8] == 'T') {
		s = s[:8]
	}
	d, e := time.Parse("20060102", s)
	if e != nil {
		return ""
	}
	return d.Format(time.DateOnly)
}
func pendingPeriod(now time.Time) erpDBPreviewRange {
	start := time.Date(now.Year(), now.Month()-1, 1, 0, 0, 0, 0, now.Location())
	return erpDBPreviewRange{From: start.Format("20060102"), To: now.Format("20060102")}
}
func requestedPendingPeriod(raw string, now time.Time) (erpDBPreviewRange, bool) {
	q, err := url.ParseQuery(raw)
	if err != nil {
		return erpDBPreviewRange{}, false
	}
	if !q.Has("from") && !q.Has("to") {
		return pendingPeriod(now), true
	}
	if len(q["from"]) != 1 || len(q["to"]) != 1 {
		return erpDBPreviewRange{}, false
	}
	from, errFrom := time.Parse(time.DateOnly, q.Get("from"))
	to, errTo := time.Parse(time.DateOnly, q.Get("to"))
	if errFrom != nil || errTo != nil || from.Year() == 0 || to.Before(from) {
		return erpDBPreviewRange{}, false
	}
	return erpDBPreviewRange{From: from.Format("20060102"), To: to.Format("20060102")}, true
}
func pendingList(report ERPDBReport, period erpDBPreviewRange, at time.Time) pendingResult {
	if report.Status != "pending_purchases" || !report.Connected {
		msg := "회사 PC에서 ERP 발주 내역을 읽지 못했습니다. 잠시 후 다시 조회하세요."
		switch report.Status {
		case "config_missing", "config_invalid", "ambiguous":
			msg = "회사 PC의 알파에서 ERP 연동 폴더를 확인하세요."
		case "timeout":
			msg = "ERP 응답이 늦어 조회가 중단되었습니다. 다시 조회하세요."
		}
		if report.ErrorCode == 195 {
			msg = "ERP에서 발주일 조회 함수를 지원하지 않습니다. (SQL 195)"
		}
		return pendingResult{Error: msg}
	}
	result := pendingResult{From: pendingDate(period.From), To: pendingDate(period.To), Today: at.Format(time.DateOnly), AsOf: at.Format("2006-01-02 15:04:05"), Rows: make([]pendingLine, 0, len(report.PendingRows)), Truncated: report.Truncated}
	for _, row := range report.PendingRows {
		ordered := pendingDate(row.Ordered)
		if ordered < result.From || ordered > result.To || row.Quantity <= 0 {
			continue
		}
		row.Due = pendingDate(row.Due)
		row.Purchase = strings.TrimSpace(row.Purchase)
		row.Order = strings.TrimSpace(row.Order)
		row.Project = strings.TrimSpace(row.Project)
		row.Vendor = strings.TrimSpace(row.Vendor)
		if row.Vendor == "" {
			row.Vendor = "거래처명 미확인"
		}
		result.Rows = append(result.Rows, row.pendingLine)
	}
	sort.SliceStable(result.Rows, func(i, j int) bool {
		x, y := result.Rows[i], result.Rows[j]
		if x.Due != y.Due {
			return x.Due != "" && (y.Due == "" || x.Due < y.Due)
		}
		if x.Vendor != y.Vendor {
			return x.Vendor < y.Vendor
		}
		return x.Code < y.Code
	})
	return result
}

// The caller holds a.mu. Share one in-flight read, never run PowerShell under the application lock.
func (a *App) pendingRead(folder string, period erpDBPreviewRange, now time.Time, refresh, excludeDelivered bool) *pendingLoad {
	if job := a.pendingOrders; job != nil && folder == job.folder && period == job.period && job.excludeDelivered == excludeDelivered && (job.expires.IsZero() || !refresh && job.expires.After(now)) {
		return job
	}
	job := &pendingLoad{folder: folder, excludeDelivered: excludeDelivered, period: period, done: make(chan struct{})}
	a.pendingOrders = job
	probe := a.erpDBProbe
	if probe == nil && !a.testMode {
		probe = platformERPDBProbe
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
		defer cancel()
		report := ERPDBReport{}
		if probe != nil {
			ctx = context.WithValue(ctx, pendingPeriodKey{}, period)
			report = probe(context.WithValue(ctx, pendingExcludeDeliveredKey{}, excludeDelivered), folder)
		}
		result := pendingList(report, period, time.Now())
		a.mu.Lock()
		job.result = result
		job.expires = time.Now().Add(12 * time.Second)
		if result.Error != "" {
			job.expires = time.Now().Add(2 * time.Second)
		}
		close(job.done)
		a.mu.Unlock()
	}()
	return job
}
func (a *App) pendingAllowed(r *http.Request) bool {
	s, ok := a.session(r)
	return ok && pendingMenu(&a.state, s) && (localRequest(r) || a.state.Integration.MobileEnabled)
}
func (a *App) pendingHTTP(w http.ResponseWriter, r *http.Request) bool {
	path := r.URL.Path
	if path != "/pending-orders" && path != "/pending-orders/data" && path != "/pending-orders/vendors" {
		return false
	}
	if r.Method != "GET" {
		w.Header().Set("Allow", "GET")
		http.Error(w, "조회 전용입니다", 405)
		return true
	}
	a.mu.Lock()
	if !a.pendingAllowed(r) {
		_, logged := a.session(r)
		a.mu.Unlock()
		if !logged && path == "/pending-orders" {
			http.Redirect(w, r, "/login?next=/pending-orders", 303)
		} else {
			http.Error(w, "미입고 현황 조회 권한이 없습니다. 대표 관리자에게 확인해 주세요.", 403)
		}
		return true
	}
	if path == "/pending-orders" {
		a.mu.Unlock()
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := templates.ExecuteTemplate(w, "pending-orders.html", nil); err != nil {
			http.Error(w, "화면을 열지 못했습니다", 500)
		}
		return true
	}
	if path == "/pending-orders/vendors" {
		job := a.pendingVendorRead(a.erpDBSyncConfig().Folder, time.Now())
		a.mu.Unlock()
		if !a.waitPending(w, r, job.done, job.folder) {
			return true
		}
		if job.names == nil {
			http.Error(w, "ERP 거래처 목록을 불러오지 못했습니다.", 502)
			return true
		}
		jsonReply(w, map[string]any{"vendors": job.names})
		return true
	}
	period, ok := requestedPendingPeriod(r.URL.RawQuery, time.Now())
	if !ok {
		a.mu.Unlock()
		http.Error(w, "발주일 시작일과 종료일을 확인하세요.", 400)
		return true
	}
	q := r.URL.Query()
	if q.Has("excludeDelivered") && (len(q["excludeDelivered"]) != 1 || q.Get("excludeDelivered") != "1" && q.Get("excludeDelivered") != "0") {
		a.mu.Unlock()
		http.Error(w, "납품 제외 조건을 확인하세요.", 400)
		return true
	}
	excludeDelivered := q.Get("excludeDelivered") == "1"
	// Different ranges and delivery filters must never share a result. Wait without holding the application lock.
	for a.pendingOrders != nil && a.pendingOrders.expires.IsZero() && (a.pendingOrders.period != period || a.pendingOrders.excludeDelivered != excludeDelivered) {
		done := a.pendingOrders.done
		a.mu.Unlock()
		select {
		case <-r.Context().Done():
			return true
		case <-done:
		}
		a.mu.Lock()
		if !a.pendingAllowed(r) {
			a.mu.Unlock()
			http.Error(w, "조회 권한이 변경되었습니다", 403)
			return true
		}
	}
	job := a.pendingRead(a.erpDBSyncConfig().Folder, period, time.Now(), q.Get("refresh") == "1", excludeDelivered)
	a.mu.Unlock()
	if !a.waitPending(w, r, job.done, job.folder) {
		return true
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if job.result.Error != "" {
		w.WriteHeader(502)
	}
	jsonReply(w, job.result)
	return true
}

func (a *App) waitPending(w http.ResponseWriter, r *http.Request, done <-chan struct{}, folder string) bool {
	select {
	case <-done:
	case <-r.Context().Done():
		return false
	}
	// An administrator may have changed roles or logged out while the ERP was busy.
	a.mu.Lock()
	valid := a.pendingAllowed(r) && a.erpDBSyncConfig().Folder == folder
	a.mu.Unlock()
	if !valid {
		http.Error(w, "조회 권한 또는 ERP 설정이 변경되었습니다", 403)
		return false
	}

	return true
}

type pendingVendorsKey struct{}
type pendingDirectory struct {
	folder  string
	done    chan struct{}
	names   []string
	expires time.Time
}

// Keep the ERP directory independent of order dates, result limits and order refreshes.
// The caller holds a.mu. A nil list denotes failure; an empty list is a valid ERP result.
func (a *App) pendingVendorRead(folder string, now time.Time) *pendingDirectory {
	if job := a.pendingVendors; job != nil && folder == job.folder && (job.expires.IsZero() || job.expires.After(now)) {
		return job
	}
	job := &pendingDirectory{folder: folder, done: make(chan struct{})}
	a.pendingVendors = job
	probe := a.erpDBProbe
	if probe == nil && !a.testMode {
		probe = platformERPDBProbe
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
		defer cancel()
		report := ERPDBReport{}
		if probe != nil {
			report = probe(context.WithValue(ctx, pendingVendorsKey{}, true), folder)
		}
		var names []string
		if report.Status == "pending_vendors" && report.Connected && !report.Truncated && report.VendorNames != nil {
			names = make([]string, 0, len(report.VendorNames))
			seen := make(map[string]bool, len(report.VendorNames))
			for _, name := range report.VendorNames {
				name = strings.TrimSpace(name)
				if name != "" && !seen[name] {
					names = append(names, name)
					seen[name] = true
				}
			}
		}
		a.mu.Lock()
		job.names = names
		job.expires = time.Now().Add(time.Minute)
		if names == nil {
			job.expires = time.Now()
		}
		close(job.done)
		a.mu.Unlock()
	}()
	return job
}
