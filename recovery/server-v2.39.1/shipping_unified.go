package main

import (
	"crypto/sha256"
	"fmt"
	"sort"
	"strings"
)

type UnifiedInspection struct {
	Label  string
	Number int
	Stage  Stage
}
type UnifiedAttachment struct {
	RecordID string
	File     ShippingAttachment
}
type UnifiedShipment struct {
	Record        ShippingRecord
	Inspections   []UnifiedInspection
	Notes         []string
	SpecialPhotos []SplitPhotoEntry
	Attachments   []UnifiedAttachment
}

func unifiedLines(values []string) []string {
	out := []string{}
	seen := map[string]bool{}
	for _, text := range values {
		for _, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
			line = strings.TrimSpace(line)
			if line != "" && !seen[line] {
				seen[line] = true
				out = append(out, line)
			}
		}
	}
	return out
}
func unifiedNames(values []string) string {
	parts := []string{}
	for _, v := range values {
		parts = append(parts, strings.FieldsFunc(v, func(r rune) bool { return r == ',' || r == '，' || r == ';' || r == '\n' })...)
	}
	return strings.Join(unifiedLines(parts), ", ")
}

// A presentation/export projection only. Source snapshots and photo ownership
// remain intact, including conflicting notes and distinct inspection events.
func unifiedShipment(records []ShippingRecord, read func(Photo) ([]byte, error)) UnifiedShipment {
	u := UnifiedShipment{}
	if len(records) == 0 {
		return u
	}
	records = append([]ShippingRecord{}, records...)
	sort.SliceStable(records, func(i, j int) bool {
		if records[i].DeliveryNumber != records[j].DeliveryNumber {
			return records[i].DeliveryNumber < records[j].DeliveryNumber
		}
		return records[i].InspectedAt.Before(records[j].InspectedAt)
	})
	r := records[0]
	for _, v := range records {
		if v.ArchivedAt != nil && (r.ArchivedAt == nil || v.ArchivedAt.After(*r.ArchivedAt)) {
			r = v
		}
	}
	r.DeliveryNumber = 0
	r.Photos = nil
	r.Project.Photos = nil
	r.Attachments = nil
	r.Receipts = nil
	r.UnifiedInspections = nil
	r.UnifiedNotes = nil
	notes, special, additional, memos, dates, designers, settingWorkers, shippingWorkers, supplied, sourceNotes := []string{}, []string{}, []string{}, []string{}, []string{}, []string{}, []string{}, []string{}, []string{}, []string{}
	seenStage, seenPhoto, seenSpecial, seenFile, seenReceipt := map[string]bool{}, map[string]bool{}, map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, v := range records {
		dates = append(dates, v.Project.DueDates()...)
		designers = append(designers, v.Project.DesignerName)
		settingWorkers = append(settingWorkers, v.Project.Setting.Worker)
		shippingWorkers = append(shippingWorkers, v.Project.Shipping.Worker)
		supplied = append(supplied, v.Project.SuppliedMaterials)
		sourceNotes = append(sourceNotes, v.ExportSourceNote)
		special = append(special, v.Project.SpecialInstructions)
		additional = append(additional, v.Project.AdditionalInstructions)
		memos = append(memos, v.Memo)
		notes = append(notes, v.Project.SpecialInstructions, v.Project.AdditionalInstructions, v.Memo)
		for _, slot := range []struct {
			kind, label string
			stage       Stage
			number      int
		}{{"setting", "세팅검사", v.Project.Setting, 0}, {"shipping", fmt.Sprintf("출하검사 · %d차 출고", v.DeliveryNumber), v.Project.Shipping, v.DeliveryNumber}} {
			key := slot.kind + string(jsonRaw(slot.stage))
			if !seenStage[key] {
				seenStage[key] = true
				u.Inspections = append(u.Inspections, UnifiedInspection{slot.label, slot.number, slot.stage})
			}
		}
		if v.InspectedAt.After(r.InspectedAt) {
			r.InspectedAt = v.InspectedAt
		}
		for _, p := range v.Photos {
			if !seenPhoto[p.ID] {
				seenPhoto[p.ID] = true
				r.Photos = append(r.Photos, p)
			}
		}
		for _, p := range v.Project.Photos {
			key := p.ID
			if read != nil {
				if data, err := read(p); err == nil {
					key = fmt.Sprintf("%x", sha256.Sum256(data))
				}
			}
			if !seenSpecial[key] {
				seenSpecial[key] = true
				r.Project.Photos = append(r.Project.Photos, p)
				u.SpecialPhotos = append(u.SpecialPhotos, SplitPhotoEntry{v.ID, v.DeliveryNumber, p})
			}
		}
		for _, file := range v.Attachments {
			if !seenFile[file.ID] {
				seenFile[file.ID] = true
				r.Attachments = append(r.Attachments, file)
				u.Attachments = append(u.Attachments, UnifiedAttachment{v.ID, file})
			}
		}
		for _, item := range v.Receipts {
			key := string(jsonRaw(item))
			if !seenReceipt[key] {
				seenReceipt[key] = true
				r.Receipts = append(r.Receipts, item)
			}
		}
	}
	dates = unifiedLines(dates)
	sort.Strings(dates)
	setProjectDueDates(&r.Project, dates)
	r.Project.DesignerName = unifiedNames(designers)
	r.Project.Setting.Worker = unifiedNames(settingWorkers)
	r.Project.Shipping.Worker = unifiedNames(shippingWorkers)
	r.Project.SuppliedMaterials = strings.Join(unifiedLines(supplied), " · ")
	r.Project.SpecialInstructions = strings.Join(unifiedLines(special), "\n")
	r.Project.AdditionalInstructions = strings.Join(unifiedLines(additional), "\n")
	r.Memo = strings.Join(unifiedLines(memos), "\n")
	r.ExportSourceNote = strings.Join(unifiedLines(sourceNotes), " · ")
	u.Notes = unifiedLines(notes)
	r.UnifiedInspections = u.Inspections
	r.UnifiedNotes = u.Notes
	u.Record = r
	return u
}
func unifiedExportGroups(records []ShippingRecord, read func(Photo) ([]byte, error)) []ShippingRecord {
	out := []ShippingRecord{}
	groups := map[string][]ShippingRecord{}
	keys := []string{}
	for _, r := range records {
		if r.DeliveryGroup == "" || r.DeliveryID == "" {
			out = append(out, r)
			continue
		}
		key := fmt.Sprintf("%d/%s", r.Project.ID, r.DeliveryGroup)
		if _, ok := groups[key]; !ok {
			keys = append(keys, key)
		}
		groups[key] = append(groups[key], r)
	}
	for _, key := range keys {
		out = append(out, unifiedShipment(groups[key], read).Record)
	}
	return out
}
