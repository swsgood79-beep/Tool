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

type teamReceiptScope struct{ Board, Generation string }

func teamReceiptScopeFor(state *State) teamReceiptScope {
	return teamReceiptScope{Board: digest([]byte(state.Board)), Generation: state.TeamReceiptEpoch}
}

func (a *App) readTeamReceiptStore(scope teamReceiptScope) (teamReceiptStore, error) {
	empty := teamReceiptStore{Version: 1, Board: scope.Board, Generation: scope.Generation}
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
	stored, err := a.readTeamReceiptStore(teamReceiptScopeFor(&a.state))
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

// The web handler calls this with App.mu held, unlike the native popup.
func (a *App) saveTeamReceipt(notice TeamNotice, account string) error {
	scope := teamReceiptScopeFor(&a.state)
	if err := a.storeTeamReceipt(scope, notice, account); err != nil {
		return err
	}
	a.applyTeamReceipt(scope, notice, account)
	return nil
}

func (a *App) storeTeamReceipt(scope teamReceiptScope, notice TeamNotice, account string) error {
	return a.storeTeamReceipts(scope, []TeamNotice{notice}, account)
}

func (a *App) storeTeamReceipts(scope teamReceiptScope, notices []TeamNotice, account string) error {
	a.teamReceiptMu.Lock()
	defer a.teamReceiptMu.Unlock()
	if scope != a.teamReceiptScope {
		return errors.New("알림이 변경되었습니다. 알림 목록을 다시 확인해 주세요")
	}
	stored, err := a.readTeamReceiptStore(scope)
	if err != nil {
		return err
	}
	type receiptKey struct {
		id       int64
		identity string
	}
	index := make(map[receiptKey]int, len(stored.Receipts))
	for i, receipt := range stored.Receipts {
		index[receiptKey{receipt.ID, receipt.Identity}] = i
	}
	for _, notice := range notices {
		key := receiptKey{notice.ID, teamReceiptIdentity(notice)}
		if i, found := index[key]; found {
			receipt := &stored.Receipts[i]
			if !containsAccount(receipt.ReadBy, account) {
				receipt.ReadBy = append(receipt.ReadBy, account)
			}
		} else {
			index[key] = len(stored.Receipts)
			stored.Receipts = append(stored.Receipts, teamReceipt{ID: key.id, Identity: key.identity, ReadBy: []string{account}})
		}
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
	return nil
}

// Caller holds App.mu. The protected receipt is already durable.
func (a *App) applyTeamReceipt(scope teamReceiptScope, notice TeamNotice, account string) {
	if scope != teamReceiptScopeFor(&a.state) {
		return
	}
	for i := range a.state.TeamNotices {
		n := &a.state.TeamNotices[i]
		if n.ID == notice.ID && !n.Withdrawn && containsAccount(n.Recipients, account) &&
			!containsAccount(n.ReadBy, account) && teamReceiptIdentity(*n) == teamReceiptIdentity(notice) {
			n.ReadBy = append(n.ReadBy, account)
			return
		}
	}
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
