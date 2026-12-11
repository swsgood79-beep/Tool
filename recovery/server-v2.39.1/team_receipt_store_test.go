package main

import (
	"bytes"
	"context"
	"errors"
	"filippo.io/age"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestTeamReceiptCompact182(t *testing.T) {
	a, e := desktopConfirmFixture179(t)
	before := originalBytes(t, a.dir)
	a.directHook = func(phase, name string) error {
		if phase == "written" {
			t.Fatal("ack rewrote whole business state")
		}
		return nil
	}
	if err := a.confirmDesktopTeamNotice(e); err != nil {
		t.Fatal(err)
	}
	after := originalBytes(t, a.dir)
	for name, data := range before {
		if !bytes.Equal(data, after[name]) {
			t.Fatal("business file changed", name)
		}
	}
	info, err := os.Stat(filepath.Join(a.dir, teamReceiptFilename))
	if err != nil || info.Size() > 2048 {
		t.Fatal("receipt not compact", info, err)
	}
	restored, err := newApp(a.dir)
	if err != nil || restored.desktopSnapshot().Unread != 0 {
		t.Fatal("restart receipt", err)
	}
	if err = restored.commitAnnouncement(func(s *State) error { s.TeamNotices[0].ReadBy = nil; return nil }); err != nil {
		t.Fatal(err)
	}
	again, err := newApp(a.dir)
	if err != nil || again.desktopSnapshot().Unread != 1 {
		t.Fatal("old receipt leaked across source checkpoint", err)
	}
}
func TestTeamReceiptPortable182(t *testing.T) {
	a, e := desktopConfirmFixture179(t)
	if err := a.confirmDesktopTeamNotice(e); err != nil {
		t.Fatal(err)
	}
	identity, err := age.GenerateX25519Identity()
	if err != nil {
		t.Fatal(err)
	}
	key := RecoveryKey{Version: 1, Repository: "test/recovery", BoxID: "synthetic182", Identity: identity.String()}
	a.state.Integration.Backup.Key = key
	data, err := a.portable(a.state)
	if err != nil {
		t.Fatal(err)
	}
	restored, err := newApp(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err = restored.restorePortable(key, data); err != nil {
		t.Fatal(err)
	}
	if restored.desktopSnapshot().Unread != 0 || !containsAccount(restored.state.TeamNotices[0].ReadBy, "") {
		t.Fatal("portable omitted receipt")
	}
	dir := t.TempDir()
	path, err := buildPortableFile(context.Background(), a.dir, dir, a.state, nil)
	if err != nil {
		t.Fatal(err)
	}
	verified, err := verifyPortableFile(context.Background(), path, t.TempDir(), key, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !containsAccount(verified.Manifest.State.TeamNotices[0].ReadBy, "") {
		t.Fatal("stream backup omitted receipt")
	}
}
func TestTeamReceiptFailureAndBusy182(t *testing.T) {
	a, e := desktopConfirmFixture179(t)
	path := filepath.Join(a.dir, teamReceiptFilename)
	if err := os.WriteFile(path, []byte("synthetic-invalid"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := a.confirmDesktopTeamNotice(e); err == nil || a.desktopSnapshot().Unread != 1 {
		t.Fatal("corrupt receipt overwritten or falsely read")
	}
	os.Remove(path)
	a.mu.Lock()
	done := make(chan error, 1)
	go func() { done <- a.confirmDesktopTeamNotice(e) }()
	select {
	case err := <-done:
		if !errors.Is(err, errTeamConfirmBusy) {
			t.Error("no bounded busy error", err)
		}
	case <-time.After(5 * time.Second):
		t.Error("native confirm left saving forever")
	}
	a.mu.Unlock()
	if err := a.confirmDesktopTeamNotice(e); err != nil {
		t.Fatal("retry", err)
	}
}
func TestTeamReceiptTiming182(t *testing.T) {
	if os.Getenv("PERF182") != "1" {
		t.Skip("optional synthetic timings")
	}
	a, e := desktopConfirmFixture179(t)
	if err := a.commitAnnouncement(func(s *State) error {
		for i := 0; i < 1200; i++ {
			s.MachiningJobs = append(s.MachiningJobs, MachiningJob{ID: "load-" + fmtID(int64(i)), Part: "TEST-1965L", Project: strings.Repeat("합성 프로젝트 ", 20), Required: 8})
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	var old, newTime time.Duration
	for i := 0; i < 3; i++ {
		if err := a.commitAnnouncement(func(s *State) error { s.TeamNotices[0].ReadBy = nil; return nil }); err != nil {
			t.Fatal(err)
		}
		start := time.Now()
		if err := a.commitAnnouncement(func(s *State) error { s.TeamNotices[0].ReadBy = []string{""}; return nil }); err != nil {
			t.Fatal(err)
		}
		old += time.Since(start)
		if err := a.commitAnnouncement(func(s *State) error { s.TeamNotices[0].ReadBy = nil; return nil }); err != nil {
			t.Fatal(err)
		}
		start = time.Now()
		if err := a.confirmDesktopTeamNotice(e); err != nil {
			t.Fatal(err)
		}
		newTime += time.Since(start)
	}
	t.Logf("synthetic1200jobs old_full_ack_avg=%s compact_ack_avg=%s (Linux,not company Windows)", old/3, newTime/3)
}
