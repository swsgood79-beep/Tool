package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"sort"
	"time"
)

type deletedProject struct {
	Project       Project
	Original      json.RawMessage `json:",omitempty"`
	PendingEvents []Event         `json:",omitempty"`
	DeletedAt     time.Time
}

func (a *App) deleteProject(r *http.Request, id int64) error {
	if r.FormValue("confirm") != "1" {
		return errors.New("삭제 확인이 필요합니다.")
	}
	revision := r.FormValue("revision")
	return a.transaction(func(s *State) error {
		for i, p := range s.Projects {
			if p.ID != id {
				continue
			}
			if revision != "" && number(revision) != p.Revision {
				return errors.New("수주 내용이 변경되었습니다. 삭제 화면을 다시 열어 주세요.")
			}
			host, err := objectFor(*s, "projects-v2.dat")
			if err != nil {
				return err
			}
			entry := deletedProject{Project: p, DeletedAt: time.Now()}
			if original := objectsByID(host["Projects"], "ID")[fmtID(id)]; original != nil {
				entry.Original = jsonRaw(original)
			}
			events := s.Events[:0]
			for _, e := range s.Events {
				if e.ProjectID == id && e.Pending {
					entry.PendingEvents = append(entry.PendingEvents, e)
				} else {
					events = append(events, e)
				}
			}
			s.Events = events
			s.DeletedProjects = append(s.DeletedProjects, entry)
			s.Projects = append(s.Projects[:i], s.Projects[i+1:]...)
			return nil
		}
		return errors.New("수주를 찾을 수 없습니다.")
	})
}

func (a *App) restoreDeletedProject(id, revision int64) error {
	return a.transaction(func(s *State) error {
		for i, entry := range s.DeletedProjects {
			p := entry.Project
			if p.ID != id {
				continue
			}
			if revision != p.Revision {
				return errors.New("휴지통 목록이 변경되었습니다. 현재 수주를 다시 확인해 주세요.")
			}
			if s.project(id) != nil || findOrderByNumber(s, p.Number) != nil {
				return errors.New("같은 수주번호가 이미 등록되어 있습니다. 기존 수주번호를 확인해 주세요.")
			}
			if err := restoreProjectProjection(s, entry.Original); err != nil {
				return err
			}
			p.rotate()
			p.touch()
			s.Projects = append(s.Projects, p)
			// A restored request belongs in the inspection queue. Keep its
			// original ID and chronological position for existing views.
			s.Events = append(s.Events, entry.PendingEvents...)
			sort.SliceStable(s.Events, func(i, j int) bool { return s.Events[i].ID < s.Events[j].ID })
			s.DeletedProjects = append(s.DeletedProjects[:i], s.DeletedProjects[i+1:]...)
			return nil
		}
		return errors.New("휴지통에서 수주를 찾을 수 없습니다.")
	})
}

// The canonical writer uses the original row for historical fields such as
// a legacy completion date that predates the separate inspection stages.
func restoreProjectProjection(s *State, original json.RawMessage) error {
	if len(original) == 0 {
		return nil
	}
	host, err := objectFor(*s, "projects-v2.dat")
	if err != nil {
		return err
	}
	var rows []json.RawMessage
	if data := host["Projects"]; len(data) != 0 {
		if err := json.Unmarshal(data, &rows); err != nil {
			return err
		}
	}
	host["Projects"] = jsonRaw(append(rows, original))
	if s.LegacySnapshots == nil {
		s.LegacySnapshots = make(map[string]json.RawMessage)
	}
	s.LegacySnapshots["projects-v2.dat"] = jsonRaw(host)
	return nil
}

func (a *App) projectTrashHTTP(w http.ResponseWriter, r *http.Request, session Session) bool {
	if r.URL.Path != "/projects/trash" {
		return false
	}
	message := ""
	switch r.Method {
	case "GET":
	case "POST":
		id := number(r.FormValue("id"))
		if err := a.restoreDeletedProject(id, number(r.FormValue("revision"))); err != nil {
			message = err.Error()
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(http.StatusConflict)
		} else {
			http.Redirect(w, r, "/projects/"+fmtID(id)+"/info", http.StatusSeeOther)
			return true
		}
	default:
		w.Header().Set("Allow", "GET, POST")
		http.Error(w, "지원하지 않는 요청입니다.", http.StatusMethodNotAllowed)
		return true
	}
	type trashRow struct {
		Project
		Deleted string
	}
	rows := make([]trashRow, 0, len(a.state.DeletedProjects))
	for i := len(a.state.DeletedProjects) - 1; i >= 0; i-- {
		entry := a.state.DeletedProjects[i]
		rows = append(rows, trashRow{entry.Project, entry.DeletedAt.In(kst).Format("2006-01-02 15:04")})
	}
	a.render(w, "project-trash.html", map[string]any{"CSRF": session.CSRF, "Orders": rows, "Error": message})
	return true
}
