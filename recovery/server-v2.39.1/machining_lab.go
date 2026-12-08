package main

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

func (a *App) machiningLabHTTP(w http.ResponseWriter, r *http.Request, s Session) bool {
	if r.URL.Path != "/machining-admin/test-items" {
		return false
	}
	w.Header().Set("Cache-Control", "no-store")
	if s.AccountID != "" || !validAccountSession(&a.state, s) {
		http.Error(w, "대표 관리자만 이용할 수 있습니다", 403)
		return true
	}
	message := ""
	if r.Method == "POST" {
		if !equal(r.FormValue("csrf"), s.CSRF) {
			http.Error(w, "요청 확인 실패", 403)
			return true
		}
		var err error
		switch r.FormValue("action") {
		case "recipients":
			var machining, assembly []string
			machining, err = validateTestRecipients(&a.state, r.Form["machining_recipient"], "machining")
			if err == nil {
				assembly, err = validateTestRecipients(&a.state, r.Form["assembly_recipient"], "assembly")
			}
			if err == nil {
				err = a.commitAnnouncement(func(st *State) error {
					st.MachiningTestRecipients = machining
					st.AssemblyTestRecipients = assembly
					return nil
				})
			}
		case "machining-notice":
			recipients := testRecipients(&a.state, "machining")
			if len(recipients) == 0 {
				err = errors.New("가공 테스트 수신자가 없습니다. 아래 ‘테스트 수신자 설정’에서 받을 관리자를 선택하고 저장해 주세요")
				break
			}
			err = a.commitAnnouncement(func(st *State) error {
				key := strings.ToUpper(token()[:8])
				st.TeamNotices = append(st.TeamNotices, TeamNotice{ID: st.next(), Test: true, TestKind: "machining", Phase: "가공 2차", Order: "TEST-ORDER-" + key, Project: "가공 2차 완료 알림 테스트", Part: "TEST-BASE-1965L-" + key, Purchase: "TEST-PO-" + key, Worker: "테스트 · " + machiningActor(st, s).Name, Quantity: 8, Completed: 8, Required: 8, At: time.Now(), Recipients: recipients})
				return nil
			})
		case "assembly-notice":
			recipients := testRecipients(&a.state, "assembly")
			if len(recipients) == 0 {
				err = errors.New("조립 테스트 알림을 받을 관리자를 먼저 선택해 저장해 주세요")
				break
			}
			err = a.commitAnnouncement(func(st *State) error {
				st.TeamNotices = append(st.TeamNotices, TeamNotice{ID: st.next(), Test: true, TestKind: "assembly", Phase: "조립 알림 테스트", Order: "TEST-ASSEMBLY", Project: "조립 알림 테스트", Part: "TEST-ASSEMBLY-PART", Purchase: "TEST-PO", Worker: machiningActor(st, s).Name, Quantity: 1, Completed: 1, Required: 1, At: time.Now(), Recipients: recipients})
				return nil
			})
		case "create":
			length, quantity := int(number(r.FormValue("length"))), int(number(r.FormValue("quantity")))
			if length < 1 || length > 100000 || quantity < 1 || quantity > 1000 {
				err = errors.New("길이 1~100000mm, 수량 1~1000개로 입력해 주세요")
			} else {
				err = a.commitAnnouncement(func(st *State) error {
					count := 0
					for _, j := range st.MachiningJobs {
						if j.Test {
							count++
						}
					}
					if count >= 50 {
						return errors.New("테스트 품목은 최대 50개입니다")
					}
					key := strings.ToUpper(token()[:8])
					part := fmt.Sprintf("TEST-BASE-%dL-%s", length, key)
					purchase := "TEST-PO-" + key
					order := "TEST-ORDER-" + key
					source := MachiningSource{Purchase: purchase, Order: order, Project: "테스트 프로젝트", Robot: "TEST-ROBOT", Part: part, Quantity: quantity}
					st.MachiningJobs = append(st.MachiningJobs, MachiningJob{Test: true, Workflow: 2, ID: machiningKey(purchase, order, part), Purchase: purchase, Order: order, Project: source.Project, Part: part, Required: quantity, ReportOutstanding: quantity, Sources: []MachiningSource{source}, Revision: 1, LastSeen: time.Now()})
					return nil
				})
			}
		case "complete":
			if len(testRecipients(&a.state, "machining")) == 0 {
				err = errors.New("가공 테스트 알림을 받을 관리자를 먼저 선택해 저장해 주세요")
				break
			}
			j := machiningFind(&a.state, r.FormValue("id"))
			if j == nil || !j.Test {
				err = errors.New("테스트 품목만 처리할 수 있습니다")
				break
			}
			if j.Revision != number(r.FormValue("revision")) {
				err = errors.New("테스트 기록이 변경됐습니다. 새로고침해 주세요")
				break
			}
			phase := r.FormValue("phase")
			runs := j.Cutting
			switch phase {
			case "cutting":
			case "milling1":
				runs = j.MillingFirst
			case "milling2":
				runs = j.Milling
			default:
				err = errors.New("공정을 확인해 주세요")
			}
			if err != nil {
				break
			}
			quantity := int(number(r.FormValue("quantity")))
			upper := j.Required - machiningDone(j.Cutting)
			if phase == "milling1" {
				upper = machiningDone(j.Cutting) - machiningDone(j.MillingFirst)
			}
			if phase == "milling2" {
				upper = machiningDone(j.MillingFirst) - machiningDone(j.Milling)
			}
			if quantity < 1 || quantity > upper {
				err = errors.New("선행 공정 완료 수량 안에서 입력해 주세요")
				break
			}
			actor := machiningActor(&a.state, s)
			actor.Name = "테스트 · " + actor.Name
			run := machiningActive(runs)
			if run == nil {
				err = a.actMachiningAs(actor, j.ID, phase, "start", "", j.Revision, 0, true)
				if err != nil {
					break
				}
				j = machiningFind(&a.state, j.ID)
				runs = j.Cutting
				if phase == "milling1" {
					runs = j.MillingFirst
				}
				if phase == "milling2" {
					runs = j.Milling
				}
				run = machiningActive(runs)
			}
			err = a.actMachiningAs(actor, j.ID, phase, "complete", run.ID, j.Revision, quantity, true)
		default:
			err = errors.New("테스트 요청을 확인해 주세요")
		}
		if err != nil {
			message = err.Error()
			w.WriteHeader(409)
		} else {
			next := "/machining-admin/test-items?saved=1"
			if r.FormValue("action") == "machining-notice" {
				next = "/machining-admin/test-items?sent=machining"
			}
			http.Redirect(w, r, next, 303)
			return true
		}
	} else if r.Method != "GET" {
		http.Error(w, "지원하지 않는 요청입니다", 405)
		return true
	}
	jobs := []MachiningJob{}
	for _, j := range a.state.MachiningJobs {
		if j.Test {
			jobs = append(jobs, j)
		}
	}
	a.renderTemplate(w, templates, "machining-lab.html", map[string]any{"CSRF": s.CSRF, "Jobs": jobs, "Message": message, "Recipients": testRecipientChoices(&a.state), "Saved": r.URL.Query().Get("saved") == "1", "Sent": r.URL.Query().Get("sent") == "machining", "HasMachiningRecipients": len(testRecipients(&a.state, "machining")) > 0})
	return true
}
