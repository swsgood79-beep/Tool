package main

import (
	"fmt"
	"strings"
	"time"
)

type InspectionTimeRow struct {
	Label, Requested, Completed, Automatic, InspectorRecorded, EventRequested, EventCompleted, LiveRequested, LiveCompleted string
	Conflict                                                                                                                bool
	AutomaticCount                                                                                                          int
}
type InspectionTimeEvidence struct {
	Version, ServerTime, Archived, Text string
	Rows                                []InspectionTimeRow
	Conflict                            bool
}

func inspectionStamp(t *time.Time) string {
	if t == nil {
		return "미기록"
	}
	return t.In(kst).Format("2006.01.02 15:04:05.999999999 -07:00")
}
func inspectionTimeEvidence(s *State, r ShippingRecord) InspectionTimeEvidence {
	now := time.Now()
	v := InspectionTimeEvidence{Version: releaseVersion, ServerTime: inspectionStamp(&now), Archived: inspectionStamp(r.ArchivedAt)}
	var text strings.Builder
	fmt.Fprintf(&text, "검사 시각 확인 · PC %s\n서버 현재 시각 %s\n최종 보관 %s\n", v.Version, v.ServerTime, v.Archived)
	for _, item := range []struct {
		kind, label string
		stage       Stage
	}{{"setting", "세팅검사", r.Project.Setting}, {"shipping", "출하검사", r.Project.Shipping}} {
		st := item.stage
		row := InspectionTimeRow{Label: item.label, Requested: inspectionStamp(st.Requested), Completed: inspectionStamp(st.Completed), Automatic: "미기록", InspectorRecorded: "미기록", EventRequested: "미기록", EventCompleted: "미기록", LiveRequested: "같은 검사 주기 없음", LiveCompleted: "같은 검사 주기 없음"}
		key := inspectionKey(r.Project.ID, item.kind, st.EventID, st.Completed)
		for _, audit := range s.InspectionAudits {
			if audit.Action != "auto" {
				continue
			}
			matched := false
			for _, k := range audit.Keys {
				if k == key {
					matched = true
					break
				}
			}
			if !matched {
				continue
			}
			row.AutomaticCount++
			if row.AutomaticCount == 1 {
				row.Automatic = inspectionStamp(&audit.When)
			}
			if st.Completed != nil && !audit.When.Equal(*st.Completed) {
				row.Conflict = true
			}
		}
		if st.Inspector != nil && st.Inspector.Source == "auto" {
			row.InspectorRecorded = inspectionStamp(&st.Inspector.RecordedAt)
			if st.Completed != nil && !st.Inspector.RecordedAt.Equal(*st.Completed) {
				row.Conflict = true
			}
		}
		if st.EventID > 0 {
			for _, event := range s.Events {
				if event.ID == st.EventID && event.ProjectID == r.Project.ID && event.Inspection == item.kind {
					row.EventRequested = inspectionStamp(event.RequestedAt)
					if !event.Pending && !event.Rejected {
						row.EventCompleted = inspectionStamp(event.Completed)
						if st.Completed != nil && event.Completed != nil && !event.Completed.Equal(*st.Completed) {
							row.Conflict = true
						}
					}
					break
				}
			}
			if live := s.project(r.Project.ID); live != nil {
				current := live.Setting
				if item.kind == "shipping" {
					current = live.Shipping
				}
				if current.EventID == st.EventID {
					row.LiveRequested = inspectionStamp(current.Requested)
					row.LiveCompleted = inspectionStamp(current.Completed)
				}
			}
		}
		v.Conflict = v.Conflict || row.Conflict
		v.Rows = append(v.Rows, row)
		fmt.Fprintf(&text, "\n%s\n신청 %s\n보관 기록의 완료 %s\n완료 버튼 자동 이력 %s (%d건)\n검사자 자동 기록 %s\n이벤트 신청 %s\n이벤트 완료 %s\n현재 수주 신청 %s\n현재 수주 완료 %s\n시각 불일치 %t\n", row.Label, row.Requested, row.Completed, row.Automatic, row.AutomaticCount, row.InspectorRecorded, row.EventRequested, row.EventCompleted, row.LiveRequested, row.LiveCompleted, row.Conflict)
	}
	text.WriteString("\n저장 값을 읽기 전용으로 확인했습니다. 기록을 수정하지 않았습니다. 검사자 수동 보완 시각은 검사 완료 시각의 근거로 사용하지 않습니다.\n")
	v.Text = text.String()
	return v
}

func inspectionTimeShort(v any) string {
	switch value := v.(type) {
	case *time.Time:
		if value != nil {
			return value.In(kst).Format("2006.01.02 15:04:05")
		}
	case time.Time:
		return value.In(kst).Format("2006.01.02 15:04:05")
	}
	return "미기록"
}
func inspectionBrief(v string) string {
	if len(v) >= 19 && v[4] == '.' && v[7] == '.' {
		return v[:19]
	}
	return v
}
