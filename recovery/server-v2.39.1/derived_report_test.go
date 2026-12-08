package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

func TestDerivedReportDoesNotBlockAndKeepsLatest176(t *testing.T) {
	a := fixture(t)
	ctx, cancel := context.WithCancel(context.Background())
	started, release := make(chan struct{}), make(chan struct{})
	var count atomic.Int32
	a.reportBuild = func(s State) ([]byte, error) {
		n := count.Add(1)
		if n == 1 {
			close(started)
			<-release
			return []byte("stale"), nil
		}
		return []byte(s.Projects[0].Name), nil
	}
	a.startDerivedReportWorker(ctx)
	defer func() {
		cancel()
		select {
		case <-a.reportAsyncDone:
		case <-time.After(5 * time.Second):
			t.Error("worker did not stop")
		}
	}()
	<-started
	done := make(chan error, 1)
	go func() {
		a.mu.Lock()
		defer a.mu.Unlock()
		done <- a.transaction(func(s *State) error { s.Projects[0].Name = "latest-durable"; return nil })
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		close(release)
		t.Fatal("action waited for blocked derived workbook")
	}
	restored, err := newApp(a.dir)
	if err != nil || restored.state.Projects[0].Name != "latest-durable" {
		close(release)
		t.Fatal("source not durable before workbook", err)
	}
	close(release)
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		data, _ := os.ReadFile(filepath.Join(a.dir, "검사완료기록-복구서버.xlsx"))
		if bytes.Equal(data, []byte("latest-durable")) {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("latest workbook not published")
}
func TestUnchangedOriginalsKeepCiphertext176(t *testing.T) {
	a := fixture(t)
	before := originalBytes(t, a.dir)
	if err := a.commitAnnouncement(func(s *State) error {
		s.MachiningImports = append(s.MachiningImports, MachiningImport{Hash: "synthetic-change"})
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	after := originalBytes(t, a.dir)
	for _, name := range originalFiles {
		if name == "projects-v2.dat" {
			if bytes.Equal(before[name], after[name]) {
				t.Fatal("state not persisted")
			}
			continue
		}
		if !bytes.Equal(before[name], after[name]) {
			t.Fatal("unchanged auxiliary file rewritten", name)
		}
	}
}
