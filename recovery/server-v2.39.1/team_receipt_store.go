package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

const teamReceiptFilename = "team-notice-receipts-v1.dat"

type teamReceipt struct {
	ID       int64
	Identity string
	ReadBy   []string
}
type teamReceiptStore struct {
	Version           int
	Board, Generation string
	Receipts          []teamReceipt
}

func (a *App) readTeamReceiptStore() (teamReceiptStore, error) {
	empty := teamReceiptStore{Version: 1, Board: digest([]byte(a.state.Board)), Generation: a.state.TeamReceiptEpoch}
	path := filepath.Join(a.dir, teamReceiptFilename)
	info, err := os.Stat(path)
	if os.IsNotExist(err) {
		return empty, nil
	}
	if err != nil {
		return empty, err
	}
	if info.Size() > 8<<20 {
		return empty, errors.New("알림 확인 파일 크기를 확인해 주세요")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return empty, err
	}
	plain, err := unprotect(raw)
	if err != nil {
		return empty, err
	}
	var saved teamReceiptStore
	if err = json.Unmarshal(plain, &saved); err != nil {
		return empty, err
	}
	if saved.Version != 1 {
		return empty, errors.New("알림 확인 파일 버전을 확인해 주세요")
	}
	// Receipt namespace is reset on restoration or an explicit unread reset.
	// Notice identity also prevents an old receipt affecting a reused ID.
	if saved.Board != empty.Board || saved.Generation != empty.Generation {
		return empty, nil
	}
	return saved, nil
}
func (a *App) restoreTeamReceiptOverlay() error {
	stored, err := a.readTeamReceiptStore()
	if err != nil {
		return err
	}
	byID := map[int64][]teamReceipt{}
	for _, r := range stored.Receipts {
		byID[r.ID] = append(byID[r.ID], r)
	}
	for i := range a.state.TeamNotices {
		n := &a.state.TeamNotices[i]
		for _, record := range byID[n.ID] {
			if record.Identity != teamReceiptIdentity(*n) {
				continue
			}
			for _, account := range record.ReadBy {
				if containsAccount(n.Recipients, account) && !containsAccount(n.ReadBy, account) {
					n.ReadBy = append(n.ReadBy, account)
				}
			}
		}
	}

	return nil
}

// Caller holds App.mu. Persist this tiny receipt before updating the in-memory badge.
func (a *App) saveTeamReceipt(notice TeamNotice, account string) error {
	id, identity := notice.ID, teamReceiptIdentity(notice)
	stored, err := a.readTeamReceiptStore()
	if err != nil {
		return err
	}
	found := false
	for i := range stored.Receipts {
		r := &stored.Receipts[i]
		if r.ID == id && r.Identity == identity {
			if !containsAccount(r.ReadBy, account) {
				r.ReadBy = append(r.ReadBy, account)
			}
			found = true
			break
		}
	}
	if !found {
		stored.Receipts = append(stored.Receipts, teamReceipt{ID: id, Identity: identity, ReadBy: []string{account}})
	}
	plain, err := json.Marshal(stored)
	if err != nil {
		return err
	}
	if len(plain) > 8<<20 {
		return errors.New("알림 확인 기록 크기를 확인해 주세요")
	}
	protected, err := protect(plain)
	if err != nil {
		return err
	}
	if a.directHook != nil {
		if err = a.directHook("team-receipt-prepared", teamReceiptFilename); err != nil {
			return err
		}
	}
	if err = atomicFile(filepath.Join(a.dir, teamReceiptFilename), protected); err != nil {
		return err
	}
	for i := range a.state.TeamNotices {
		n := &a.state.TeamNotices[i]
		if n.ID == id && !containsAccount(n.ReadBy, account) {
			n.ReadBy = append(n.ReadBy, account)
		}
	}
	return nil
}

func teamReceiptIdentity(n TeamNotice) string {
	return digest(jsonRaw(struct {
		ID                 int64
		Job, Run, At, Part string
	}{n.ID, n.JobID, n.RunID, n.At.UTC().Format("2006-01-02T15:04:05.999999999Z07:00"), n.Part}))
}
func teamReceiptNamespaceRevoked(before, next State) bool {
	if len(before.TeamNotices) == 0 {
		return false
	}
	byID := map[int64][]string{}
	for _, n := range next.TeamNotices {
		byID[n.ID] = n.ReadBy
	}
	for _, n := range before.TeamNotices {
		for _, account := range n.ReadBy {
			if !containsAccount(byID[n.ID], account) {
				return true
			}
		}
	}
	return false
}
