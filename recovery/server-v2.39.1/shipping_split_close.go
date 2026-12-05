package main

import (
	"errors"
	"time"
)

type SplitShipmentClosure struct {
	ProjectID                                  int64
	Group, RecordID, ActorAccountID, ActorName string
	When                                       time.Time
	Lots                                       []DeliveryArchiveLink
}

func splitClosure(s *State, group string) *SplitShipmentClosure {
	if group == "" {
		return nil
	}
	for i := range s.SplitShipmentClosures {
		if s.SplitShipmentClosures[i].Group == group {
			return &s.SplitShipmentClosures[i]
		}
	}
	return nil
}
func splitCloseRevision(s *State, r ShippingRecord) string {
	p := s.project(r.Project.ID)
	return digest(jsonRaw([]any{p, shippingSplitOverview(s, r), earlyShippingDraft(s, r.Project.ID), splitClosure(s, r.DeliveryGroup)}))
}
func (a *App) closeSplitShipment(id, revision, account, name string) error {
	if r := shippingRecord(&a.state, id); r != nil {
		if c := splitClosure(&a.state, r.DeliveryGroup); c != nil && c.ProjectID == r.Project.ID {
			return nil
		}
	}
	return a.commitAnnouncement(func(s *State) error {
		r := shippingRecord(s, id)
		if r == nil || r.DeliveryID == "" || r.DeliveryGroup == "" {
			return errors.New("분할 출고 기록을 확인해 주세요")
		}
		if c := splitClosure(s, r.DeliveryGroup); c != nil {
			if c.ProjectID == r.Project.ID {
				return nil
			}
			return errors.New("수주 연결을 확인해 주세요")
		}
		if !equal(revision, splitCloseRevision(s, *r)) {
			return errors.New("차수 또는 사진이 변경됐습니다. 새로고침 후 확인해 주세요")
		}
		p := s.project(r.Project.ID)
		if p == nil || p.DeliveryGroup != r.DeliveryGroup || p.Setting.Completed == nil {
			return errors.New("현재 분할 수주와 세팅검사 기록을 확인해 주세요")
		}
		for _, lot := range p.DeliveryLots {
			if lot.Inspection.Pending {
				return errors.New("검사 대기 중인 차수는 먼저 검사 승인 또는 반려로 정리해 주세요")
			}
		}
		records := shippingSplitOverview(s, *r)
		var latest *ShippingRecord
		for _, rec := range records {
			if rec.Project.Shipping.Completed != nil && (latest == nil || rec.InspectedAt.After(latest.InspectedAt)) {
				latest = shippingRecord(s, rec.ID)
			}
		}
		if latest == nil {
			return errors.New("실제 완료된 출하검사 기록이 있는 수주만 정리할 수 있습니다")
		}
		if d := earlyShippingDraft(s, p.ID); d != nil && len(d.Photos) > 0 {
			if len(latest.Photos)+len(d.Photos) > shippingPhotoLimit {
				return errors.New("미리 등록한 사진을 포함하면 한 차수의 50장 한도를 넘습니다. 사진 연결을 먼저 확인해 주세요")
			}
			takeEarlyShippingPhotos(s, latest)
		}
		now := time.Now()
		closure := SplitShipmentClosure{ProjectID: p.ID, Group: r.DeliveryGroup, RecordID: latest.ID, ActorAccountID: account, ActorName: name, When: now, Lots: splitSiblings(s, *r)}
		for i := range s.ShippingRecords {
			rec := &s.ShippingRecords[i]
			if rec.Project.ID == p.ID && rec.DeliveryGroup == r.DeliveryGroup && rec.ArchivedAt == nil {
				at := now
				rec.ArchivedAt = &at
			}
		}
		s.SplitShipmentClosures = append(s.SplitShipmentClosures, closure)
		p.DeliveryClosedAt = &now
		p.touch()
		return nil
	})
}

type SplitPhotoEntry struct {
	RecordID string
	Number   int
	Photo    Photo
}

func shippingSplitPhotos(records []ShippingRecord) []SplitPhotoEntry {
	out := []SplitPhotoEntry{}
	seen := map[string]bool{}
	for _, r := range records {
		for _, p := range r.Photos {
			if !seen[p.ID] {
				seen[p.ID] = true
				out = append(out, SplitPhotoEntry{r.ID, r.DeliveryNumber, p})
			}
		}
	}
	return out
}
