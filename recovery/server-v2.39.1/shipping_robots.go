package main

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"
)

type robotBatchKey struct{}
type shippingRobotResult struct {
	Items   []robotItem `json:"items"`
	Total   int64       `json:"total"`
	Message string      `json:"message"`
	folder  string
	expires time.Time
}

// Caller holds App.mu. Only successful, validated results are reused. Do not
// persist live ERP fields into historical records or hold the lock during I/O.
func (a *App) shipmentRobots(ctx context.Context, numbers []string) map[string]shippingRobotResult {
	out := make(map[string]shippingRobotResult)
	cfg := a.erpDBSyncConfig()
	var missing []string
	now := time.Now()
	for _, num := range numbers {
		if _, seen := out[num]; seen {
			continue
		}
		if !validCertificateOrder(num) {
			out[num] = shippingRobotResult{Message: "수주번호 확인 필요"}
			continue
		}
		if cached := a.shippingRobotCache[num]; cached.folder == cfg.Folder && now.Before(cached.expires) {
			out[num] = cached
			continue
		}
		out[num] = shippingRobotResult{Message: "ERP 조회 실패"}
		missing = append(missing, num)
	}
	probe := a.erpDBProbe
	if probe == nil {
		if a.testMode {
			return out
		}
		probe = platformERPDBProbe
	}
	for len(missing) > 0 && a.robotLookups < 3 && ctx.Err() == nil {
		n := min(40, len(missing))
		batch := missing[:n]
		missing = missing[n:]
		groups := map[string][]robotLine{}
		for _, num := range batch {
			groups[num] = nil
		}
		report := func() ERPDBReport {
			query := ctx
			if len(batch) == 1 {
				query = context.WithValue(ctx, robotOrderKey{}, batch[0])
			} else {
				query = context.WithValue(ctx, robotBatchKey{}, batch)
			}
			c, cancel := context.WithTimeout(query, 23*time.Second)
			defer cancel()
			a.robotLookups++
			a.mu.Unlock()
			defer func() { a.mu.Lock(); a.robotLookups-- }()
			result := probe(c, cfg.Folder)
			if c.Err() != nil {
				return ERPDBReport{}
			}
			return result
		}()
		if cfg != a.erpDBSyncConfig() {
			return nil
		}
		if !report.Connected || report.Status != "robot_order" || ctx.Err() != nil {
			break
		}
		if report.Truncated || len(report.RobotLines) > 2000 {
			if len(batch) > 1 {
				for _, part := range [][]string{batch[:n/2], batch[n/2:]} {
					for k, v := range a.shipmentRobots(ctx, part) {
						out[k] = v
					}
				}
			}
			continue
		}
		for _, line := range report.RobotLines {
			num := strings.TrimSpace(line.Number)
			if _, ok := groups[num]; !ok {
				return out
			}
			groups[num] = append(groups[num], line)
		}
		for num, lines := range groups {
			report.RobotLines = lines
			items, total, ok := robotSummary(num, report)
			if !ok {
				continue
			}
			result := shippingRobotResult{Items: items, Total: total, folder: cfg.Folder, expires: time.Now().Add(5 * time.Minute)}
			if len(items) == 0 {
				result.Message = "조회 내역 없음"
			} else {
				if a.shippingRobotCache == nil || len(a.shippingRobotCache) >= 512 {
					a.shippingRobotCache = map[string]shippingRobotResult{}
				}
				a.shippingRobotCache[num] = result
			}
			out[num] = result
		}
	}
	return out
}

func (a *App) shippingRobotHTTP(w http.ResponseWriter, r *http.Request, record *ShippingRecord, admin bool, csrf string) {
	w.Header().Set("Cache-Control", "no-store")
	id, num := record.ID, strings.TrimSpace(record.Project.Number)
	result, ok := a.shipmentRobots(r.Context(), []string{num})[num]
	current := shippingRecord(&a.state, id)
	allowed := equal(csrf, a.state.Board)
	if admin {
		session, valid := a.session(r)
		allowed = valid && equal(csrf, session.CSRF)
	}
	if !allowed || current == nil || strings.TrimSpace(current.Project.Number) != num {
		http.NotFound(w, r)
		return
	}
	if !ok || result.Message == "ERP 조회 실패" {
		http.Error(w, "ERP 조회 실패", 502)
		return
	}
	jsonReply(w, result)
}

// The export job owns these copies. A failed lookup must not block the workbook.
func (a *App) prepareShippingRobots(ctx context.Context, records []ShippingRecord) {
	ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	nums := make([]string, len(records))
	for i, r := range records {
		nums[i] = strings.TrimSpace(r.Project.Number)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	results := a.shipmentRobots(ctx, nums)
	for i, num := range nums {
		records[i].robots = results[num]
		if results == nil {
			records[i].robots.Message = "ERP 조회 실패"
		}
	}
}

func (b *exportBook) robotSection(sheet string, row int, r shippingRobotResult) int {
	if len(r.Items) == 0 && r.Message == "" {
		return row
	}
	heading := "로봇 품번 및 수량 · ERP 수주 전체 기준"
	if r.Message != "" {
		return b.detailText(sheet, row, heading, r.Message)
	}
	b.detailSection(sheet, row, heading)
	row++
	merge := func(from, to, text string, style int) {
		b.merge(sheet, fmt.Sprint(from, row), fmt.Sprint(to, row), text, style)
	}
	merge("A", "B", "순번", b.Style.Header)
	merge("C", "J", "로봇 품번", b.Style.Header)
	merge("K", "L", "수주수량 (대)", b.Style.Header)
	b.height(sheet, row, 22)
	row++
	quantity := func(n int64) {
		merge("K", "L", "", b.Style.Center)
		b.check(b.File.SetCellInt(sheet, fmt.Sprint("K", row), n))
	}
	for i, item := range r.Items {
		merge("A", "B", fmt.Sprint(i+1), b.Style.Center)
		merge("C", "J", item.Item, b.Style.Body)
		quantity(item.Quantity)
		b.height(sheet, row, float64(22*((utf8.RuneCountInString(item.Item)+29)/30)))
		row++
	}
	merge("A", "J", fmt.Sprintf("합계 · %d개 품번", len(r.Items)), b.Style.Label)
	quantity(r.Total)
	b.height(sheet, row, 23)
	b.height(sheet, row+1, 5)
	return row + 2
}
