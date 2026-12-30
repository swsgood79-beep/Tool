package main

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type robotOrderKey struct{}
type robotLine struct{ Number, Item, Qty string }
type robotItem struct {
	Item     string `json:"item"`
	Quantity int64  `json:"quantity"`
}

func robotSummary(number string, report ERPDBReport) ([]robotItem, int64, bool) {
	if !report.Connected || report.Status != "robot_order" || report.Truncated || len(report.RobotLines) > 2000 {
		return nil, 0, false
	}
	items := []robotItem{}
	positions := map[string]int{}
	var total int64
	for _, row := range report.RobotLines {
		item := strings.TrimSpace(row.Item)
		whole, fraction, _ := strings.Cut(strings.TrimSpace(row.Qty), ".")
		n, err := strconv.ParseInt(whole, 10, 64)
		if strings.TrimSpace(row.Number) != number || !validText(item, 300) || err != nil || strings.Trim(fraction, "0") != "" || n < 0 || n > 9007199254740991-total {
			return nil, 0, false
		}
		i, exists := positions[item]
		if !exists {
			i = len(items)
			positions[item] = i
			items = append(items, robotItem{Item: item})
		}
		items[i].Quantity += n
		total += n
	}
	return items, total, true
}

// Called with App.mu held. Resolve the ERP order only from the visible server card.
// Never keep the application lock across a Windows process or database call.
func (a *App) robotOrderHTTP(w http.ResponseWriter, r *http.Request) bool {
	const prefix = "/robot-order/"
	if !strings.HasPrefix(r.URL.Path, prefix) {
		return false
	}
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != "GET" {
		http.Error(w, "조회만 가능합니다", 405)
		return true
	}
	board := strings.TrimPrefix(r.URL.Path, prefix)
	id, err := strconv.ParseInt(r.URL.Query().Get("project"), 10, 64)
	p := a.state.project(id)
	if err != nil || id <= 0 || !equal(board, a.state.Board) || p == nil || p.Hidden || p.LegacyCompleted || p.Shipping.Completed != nil {
		http.NotFound(w, r)
		return true
	}
	number := strings.TrimSpace(p.Number)
	if !validCertificateOrder(number) {
		http.Error(w, "수주번호 확인 필요", 400)
		return true
	}
	if a.robotLookups >= 3 {
		http.Error(w, "조회 중", 429)
		return true
	}
	probe := a.erpDBProbe
	if probe == nil {
		if a.testMode {
			http.Error(w, "격리 모드", 503)
			return true
		}
		probe = platformERPDBProbe
	}
	cfg := a.erpDBSyncConfig()
	ctx, cancel := context.WithTimeout(context.WithValue(r.Context(), robotOrderKey{}, number), 23*time.Second)
	defer cancel()
	report := func() ERPDBReport {
		a.robotLookups++
		a.mu.Unlock()
		defer func() { a.mu.Lock(); a.robotLookups-- }()
		return probe(ctx, cfg.Folder)
	}()
	p = a.state.project(id)
	if p == nil || p.Hidden || p.LegacyCompleted || p.Shipping.Completed != nil || strings.TrimSpace(p.Number) != number || !equal(board, a.state.Board) || cfg != a.erpDBSyncConfig() {
		http.Error(w, "수주 정보 변경", 409)
		return true
	}
	items, total, ok := robotSummary(number, report)
	if !ok || ctx.Err() != nil {
		http.Error(w, "ERP 수주 상세 확인 필요", 502)
		return true
	}
	jsonReply(w, map[string]any{"number": number, "items": items, "total": total})
	return true
}
