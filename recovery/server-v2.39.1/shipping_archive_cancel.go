package main

import "sort"

func shippingInspectionCancelled(s *State, r ShippingRecord) bool {
	p := s.project(r.Project.ID)
	if p == nil {
		return false
	}
	if r.DeliveryID != "" {
		return !splitRecordMatches(s, r)
	}
	return p.Setting.Completed == nil || p.Shipping.Completed == nil || p.Shipping.EventID != r.Project.Shipping.EventID
}

// Approval alone must not discard the staged uploads if it is undone.
// A manually completed or subsequently edited archive stays historical.
func canReturnToShippingDraft(r ShippingRecord) bool {
	if r.ArchivedAt == nil {
		return true
	}
	if !r.EarlyPhotoArchive || r.Memo != "" || r.DateRevision != 0 || r.WorkerRevision != 0 {
		return false
	}
	for _, f := range r.Attachments {
		if !f.Early {
			return false
		}
	}
	return true
}

// A pending photo obligation belongs to the completed inspection cycle that
// created it. A still-present order whose cycle was reopened/cancelled no longer
// needs those photos. Missing source orders are intentionally retained: removing
// an order from the connected sheet is not an inspection cancellation.
func pruneCancelledShippingRecords(s *State) []Photo {
	removed := []Photo{}
	records := make([]ShippingRecord, 0, len(s.ShippingRecords))
	for _, r := range s.ShippingRecords {
		if canReturnToShippingDraft(r) && shippingInspectionCancelled(s, r) {
			restoreEarlyShippingPhotos(s, r)
			removed = append(removed, r.Project.Photos...)
			// Early files return to the draft. Ordinary pending uploads keep
			// the original cleanup behavior.
			for _, f := range r.Attachments {
				if !f.Early {
					for _, file := range f.files() {
						removed = append(removed, file.Parts...)
					}
				}
			}
		} else {
			records = append(records, r)
		}
	}
	s.ShippingRecords = records
	return removed
}

// Compare the complete pending set so a filtered/paged list also refreshes when
// cancellation changes its total or the current page becomes empty.
func shippingPendingSignature(s *State) string {
	ids := []string{}
	for _, r := range s.ShippingRecords {
		if r.ArchivedAt == nil {
			ids = append(ids, r.ID)
		}
	}
	sort.Strings(ids)
	return digest(jsonRaw(ids))
}
