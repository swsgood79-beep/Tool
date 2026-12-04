package main

import "sort"

// Read-only projection: keep every lot's snapshot, inspector, photos and IDs
// independent. Never combine unrelated cycles just because the order number matches.
func shippingSplitOverview(s *State, anchor ShippingRecord) []ShippingRecord {
	if anchor.DeliveryID == "" || anchor.DeliveryGroup == "" {
		return nil
	}
	records := []ShippingRecord{}
	for _, r := range s.ShippingRecords {
		if r.DeliveryID != "" && r.DeliveryGroup == anchor.DeliveryGroup && r.Project.ID == anchor.Project.ID {
			records = append(records, r)
		}
	}
	sort.SliceStable(records, func(i, j int) bool {
		if records[i].DeliveryNumber != records[j].DeliveryNumber {
			return records[i].DeliveryNumber < records[j].DeliveryNumber
		}
		if !records[i].InspectedAt.Equal(records[j].InspectedAt) {
			return records[i].InspectedAt.Before(records[j].InspectedAt)
		}
		return records[i].ID < records[j].ID
	})
	return records
}
func shippingSplitPhotoCount(records []ShippingRecord) int {
	total := 0
	for _, r := range records {
		total += len(r.Photos)
	}
	return total
}
