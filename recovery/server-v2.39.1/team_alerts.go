package main

import (
	"fmt"
	"net/http"
	"strings"
	"time"
)

type TeamNotice struct {
	TestKind                                          string `json:",omitempty"`
	Purchase                                          string `json:",omitempty"`
	Test                                              bool   `json:",omitempty"`
	Withdrawn                                         bool   `json:",omitempty"`
	ID                                                int64
	JobID, RunID, Order, Project, Part, Phase, Worker string
	Quantity, Completed, Required                     int
	At                                                time.Time
	Recipients, ReadBy                                []string
}

func containsAccount(ids []string, id string) bool {
	for _, v := range ids {
		if v == id {
			return true
		}
	}
	return false
}
func machiningCompletionNotice(s *State, j *MachiningJob, phase string, r MachiningRun, at time.Time) {
	if phase != "milling2" && phase != "milling" {
		return
	}
	// Called in the same durable transaction as completion; retries cannot create
	// another notification for a run that is already completed.
	rs := j.Cutting
	label := "절단"
	if phase == "milling1" {
		rs = j.MillingFirst
		label = "가공 1차"
	} else if phase == "milling2" || phase == "milling" {
		rs = j.Milling
		label = "가공 2차"
	}
	recipients := []string{""}
	for _, u := range s.AdminAccounts {
		ss := Session{AccountID: u.ID}
		if u.Enabled && adminMenus(s, ss).ReceivesMachiningAlerts() {
			recipients = append(recipients, u.ID)
		}
	}
	if j.Test {
		recipients = testRecipients(s, "machining")
	}
	worker := r.StartedBy.Name
	if r.CompletedBy != nil {
		worker = r.CompletedBy.Name
	}
	id := s.next()
	s.TeamNotices = append(s.TeamNotices, TeamNotice{ID: id, Purchase: j.Purchase, Test: j.Test, JobID: j.ID, RunID: r.ID, Order: j.Order, Project: j.Project, Part: j.Part, Phase: label, Worker: worker, Quantity: r.Quantity, Completed: machiningDone(rs), Required: j.Required, At: at, Recipients: recipients})
}
func teamNoticeVisible(s *State, n TeamNotice, session Session) bool {
	allowed := adminMenus(s, session).ReceivesMachiningAlerts()
	if n.Test && n.TestKind == "assembly" {
		allowed = adminMenus(s, session).Production
	}
	return !n.Withdrawn && allowed && containsAccount(n.Recipients, session.AccountID)
}

type machiningNoticeRun struct{ jobID, runID string }
type receivedMachiningRuns map[machiningNoticeRun]struct{}

func indexReceivedMachiningRuns(s *State) receivedMachiningRuns {
	runs := make(receivedMachiningRuns)
	for _, job := range s.MachiningJobs {
		for _, run := range job.Milling {
			if run.Completed != nil && run.ReceiptAt != nil {
				runs[machiningNoticeRun{job.ID, run.ID}] = struct{}{}
			}
		}
	}
	return runs
}

func (runs receivedMachiningRuns) includes(n TeamNotice) bool {
	if n.TestKind == "assembly" || n.JobID == "" || n.RunID == "" {
		return false
	}
	_, received := runs[machiningNoticeRun{n.JobID, n.RunID}]
	return received
}

func teamNoticeDesktop(n TeamNotice) desktopEvent {
	return desktopEvent{Machining: &n, ID: n.ID, Title: n.Phase + " 완료", Order: n.Order, Project: n.Project, Worker: n.Worker, Note: fmt.Sprintf("%s · 이번 완료 %d개 · 누적 %d/%d개 · 남음 %d개", n.Part, n.Quantity, n.Completed, n.Required, max(0, n.Required-n.Completed)) + " · 발주 " + n.Purchase, When: n.At.In(kst).Format("01.02 15:04"), Target: "/team-menu?notice=" + fmtID(n.ID)}
}

// Handle the exact receipt POST before routes that take a blocking App lock.
func (a *App) teamAlertConfirmHTTP(w http.ResponseWriter, r *http.Request) bool {
	if r.URL.Path != "/team-alerts" || r.Method != "POST" {
		return false
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "알림 확인 요청을 확인해 주세요", http.StatusBadRequest)
		return true
	}
	if err := a.lockTeamConfirmation(r.Context()); err != nil {
		http.Error(w, "다른 작업을 저장 중입니다. 잠시 후 다시 확인해 주세요.", http.StatusServiceUnavailable)
		return true
	}
	defer a.mu.Unlock()
	if !localRequest(r) && !requestMatchesTunnel(r, a.state.Integration.Connection.PublicURL) {
		http.Error(w, "허용하지 않는 접속 주소 또는 출처", http.StatusForbidden)
		return true
	}
	session, ok := a.admin(w, r)
	if ok {
		a.teamAlertsHTTP(w, r, session)
	}
	return true
}

// Device detection only controls presentation. The notice and read receipt
// stay available to the same account on its desktop clients.
func teamAlertsOnMobile(r *http.Request, s Session) bool {
	if s.NativeGrantID != "" || r.URL.Query().Get("display") == "mobile" || r.Header.Get("Sec-CH-UA-Mobile") == "?1" {
		return true
	}
	agent := strings.ToLower(r.UserAgent())
	for _, marker := range []string{"android", "iphone", "ipad", "ipod", "mobile"} {
		if strings.Contains(agent, marker) {
			return true
		}
	}
	return false
}

func (a *App) teamAlertsHTTP(w http.ResponseWriter, r *http.Request, s Session) bool {
	if r.URL.Path != "/team-alerts" {
		return false
	}
	w.Header().Set("Cache-Control", "no-store")
	if !managerAccount(&a.state, s) && !adminMenus(&a.state, s).Machining {
		http.Error(w, "관리자 계정이 필요합니다", 403)
		return true
	}
	if r.Method == "POST" {
		id := number(r.FormValue("id"))
		found := false
		for _, n := range a.state.TeamNotices {
			if n.ID == id && teamNoticeVisible(&a.state, n, s) {
				found = true
			}
		}
		if !found {
			http.NotFound(w, r)
			return true
		}
		if e := a.acknowledgeTeamNotice(id, s); e != nil {
			http.Error(w, "알림 확인 저장 실패", 500)
			return true
		}
	} else if r.Method != "GET" {
		http.Error(w, "지원하지 않는 요청", 405)
		return true
	}
	mobile := teamAlertsOnMobile(r, s)
	list := []TeamNotice{}
	received := indexReceivedMachiningRuns(&a.state)
	for _, n := range a.state.TeamNotices {
		if mobile && n.TestKind != "assembly" {
			continue
		}
		if !received.includes(n) && teamNoticeVisible(&a.state, n, s) && !containsAccount(n.ReadBy, s.AccountID) {
			list = append(list, n)
			if len(list) >= 100 {
				break
			}
		}
	}
	jsonReply(w, map[string]any{"notices": list, "menus": adminMenus(&a.state, s), "pending": pendingMenu(&a.state, s), "mobile": mobile, "native_desktop": a.teamNativeDesktop && s.AccountID == "" && localRequest(r)})
	return true
}
