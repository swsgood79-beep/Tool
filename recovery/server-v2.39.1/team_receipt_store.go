package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

const teamReceiptFilename = "team-notice-receipts-v1.dat"

type teamReceipt struct {
	ID     int64
	ReadBy []string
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
	// A normal state checkpoint includes ReadBy and changes Generation. Old overlays
	// cannot affect restored/replaced state or reused notice IDs.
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
	byID := map[int64][]string{}
	for _, r := range stored.Receipts {
		byID[r.ID] = r.ReadBy
	}
	for i := range a.state.TeamNotices {
		n := &a.state.TeamNotices[i]
		for _, account := range byID[n.ID] {
			if containsAccount(n.Recipients, account) && !containsAccount(n.ReadBy, account) {
				n.ReadBy = append(n.ReadBy, account)
			}
		}
	}
	return nil
}

// Caller holds App.mu. Persist this tiny receipt before updating the in-memory badge.
func (a *App) saveTeamReceipt(id int64, account string) error {
	stored, err := a.readTeamReceiptStore()
	if err != nil {
		return err
	}
	found := false
	for i := range stored.Receipts {
		r := &stored.Receipts[i]
		if r.ID == id {
			if !containsAccount(r.ReadBy, account) {
				r.ReadBy = append(r.ReadBy, account)
			}
			found = true
			break
		}
	}
	if !found {
		stored.Receipts = append(stored.Receipts, teamReceipt{ID: id, ReadBy: []string{account}})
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
