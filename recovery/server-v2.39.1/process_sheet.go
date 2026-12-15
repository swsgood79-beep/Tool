package main

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// The requisition can precede a production command, serial and inspection.
type processPartsKey struct{}
type processPart struct {
	Unit     string `json:"unit"`
	Order    string `json:"order"`
	Line     string `json:"line"`
	Robot    string `json:"robot"`
	Date     string `json:"req_date"`
	Request  string `json:"req_no"`
	Sequence string `json:"req_seq"`
	Code     string `json:"code"`
	Name     string `json:"name"`
	Spec     string `json:"spec"`
	Quantity string `json:"qty"`
	RobotQty string `json:"robot_qty"`
}
type processSheetJob struct {
	ID      string        `json:"id"`
	Order   string        `json:"order"`
	Busy    bool          `json:"busy"`
	Message string        `json:"message"`
	Rows    []processPart `json:"rows,omitempty"`
}

func (j *processSheetJob) finish(r ERPDBReport) {
	j.Busy = false
	j.Rows = nil
	if r.Status != "process_parts" || !r.Connected {
		j.Message = fmt.Sprintf("ERP 청구 조회 실패 · %s (%d)", r.Stage, r.ErrorCode)
		return
	}
	if r.Truncated || len(r.ProcessParts) > 5000 {
		j.Message = "청구 결과가 5,000행을 넘어 일부만 출력하지 않도록 중단했습니다."
		return
	}
	seen := map[[4]string]bool{}
	for _, p := range r.ProcessParts {
		key := [4]string{p.Unit, p.Date, p.Request, p.Sequence}
		if !strings.EqualFold(p.Order, j.Order) || p.Unit == "" || p.Line == "" || p.Robot == "" || p.Request == "" || p.Sequence == "" || p.Date == "" || seen[key] {
			j.Message = "수주·로봇 연결이 불분명하거나 중복된 청구 순번이 있습니다. ERP 원본을 확인하세요."
			return
		}
		seen[key] = true
	}
	if len(r.ProcessParts) == 0 {
		j.Message = "이 수주에 등록된 청구 내역이 없습니다. 수주번호와 ERP 청구현황을 확인하세요."
		return
	}
	j.Rows = r.ProcessParts
	j.Message = fmt.Sprintf("%s · 청구 원본 %d행", j.Order, len(j.Rows))
}

const processSheetPath = "/machining-admin/process-sheet"

func (a *App) processSheetHTTP(w http.ResponseWriter, r *http.Request, s Session) bool {
	path := r.URL.Path
	if path != processSheetPath && path != processSheetPath+"/status" {
		return false
	}
	w.Header().Set("Cache-Control", "no-store")
	if s.AccountID != "" {
		http.Error(w, "대표 관리자만 조회할 수 있습니다", 403)
		return true
	}
	switch {
	case r.Method == "GET" && path == processSheetPath:
		a.render(w, "process-sheet.html", map[string]any{"CSRF": s.CSRF})
	case r.Method == "GET" && path == processSheetPath+"/status":
		j := a.processSheet
		if j == nil || r.URL.Query().Get("id") != j.ID {
			http.Error(w, "다른 조회가 시작됐습니다. 수주번호를 다시 조회하세요.", 409)
			break
		}
		jsonReply(w, j)
	case r.Method == "POST" && path == processSheetPath:
		if a.processSheet != nil && a.processSheet.Busy {
			http.Error(w, "청구 조회 중입니다. 잠시 후 다시 시도하세요.", 409)
			break
		}
		order := strings.ToUpper(strings.TrimSpace(r.FormValue("order")))
		if !validCertificateOrder(order) {
			http.Error(w, "수주번호를 확인하세요.", 400)
			break
		}
		folder := a.erpDBSyncConfig().Folder
		if !validERPFolder(folder) {
			http.Error(w, "ERP 설치 폴더를 확인하세요.", 400)
			break
		}
		probe := a.erpCertificateProbe
		if probe == nil {
			if a.testMode {
				http.Error(w, "격리 시험에서는 ERP에 접속하지 않습니다.", 409)
				break
			}
			probe = platformERPDBProbe
		}
		parent := a.erpDBContext
		if parent == nil {
			parent = context.Background()
		}
		j := &processSheetJob{ID: token(), Order: order, Busy: true, Message: "조립 전 부품 청구 내역을 조회합니다."}
		a.processSheet = j
		go func() {
			ctx, cancel := context.WithTimeout(context.WithValue(parent, processPartsKey{}, order), 45*time.Second)
			defer cancel()
			report := decodeDBProbe(jsonRaw(probe(ctx, folder)))
			a.mu.Lock()
			defer a.mu.Unlock()
			if ctx.Err() != nil {
				j.Busy = false
				j.Message = "청구 조회 시간이 초과되었습니다."
				return
			}
			j.finish(report)
		}()
		w.WriteHeader(http.StatusAccepted)
		jsonReply(w, j)
	default:
		http.NotFound(w, r)
	}
	return true
}
