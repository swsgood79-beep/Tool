package main

import (
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

func TestDesktopSamplerDoesNotWaitForSave181(t *testing.T) {
	a, e := desktopConfirmFixture179(t)
	s := newDesktopSampler()
	started, release := make(chan struct{}), make(chan struct{})
	a.directHook = func(phase, name string) error {
		if phase == "written" && name == "projects-v2.dat" {
			close(started)
			<-release
		}
		return nil
	}
	saved := make(chan error, 1)
	go func() {
		a.mu.Lock()
		defer a.mu.Unlock()
		err := a.transaction(func(st *State) error { st.Projects[0].Name = "synthetic blocked ordinary save"; return nil })
		if err == nil {
			err = a.acknowledgeTeamNotice(e.ID, Session{})
		}
		saved <- err
	}()
	<-started
	var reads atomic.Int32
	sample := func() desktopView { reads.Add(1); return a.desktopSnapshot() }
	before := time.Now()
	if !s.request(sample, func() {}) {
		t.Fatal("initial request")
	}
	for i := 0; i < 500; i++ {
		if s.request(sample, func() {}) {
			t.Fatal("unbounded workers")
		}
		if _, ok := s.take(); ok {
			t.Fatal("snapshot appeared before durable save")
		}
	}
	if time.Since(before) > 250*time.Millisecond {
		close(release)
		t.Fatal("UI requests blocked by slow disk/store lock")
	}
	close(release)
	if err := <-saved; err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if v, ok := s.take(); ok {
			if v.Unread != 0 || reads.Load() != 1 {
				t.Fatal("stale/native duplicate work", v.Unread, reads.Load())
			}
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("sample not delivered")
}
func TestDesktopSamplerFailureKeepsUnread181(t *testing.T) {
	a, e := desktopConfirmFixture179(t)
	a.directHook = func(phase, name string) error {
		if phase == "team-receipt-prepared" {
			return errors.New("synthetic save failure")
		}
		return nil
	}
	if err := a.confirmDesktopTeamNotice(e); err == nil {
		t.Fatal("save should fail")
	}
	v := a.desktopSnapshot()
	if v.Unread != 1 {
		t.Fatal("failed save prematurely cleared badge")
	}
	s := newDesktopSampler()
	ready := make(chan struct{})
	s.request(a.desktopSnapshot, func() { close(ready) })
	<-ready
	got, ok := s.take()
	if !ok || got.Unread != 1 {
		t.Fatal("unread lost")
	}
}
func TestDesktopExcludeStaleConfirmation181(t *testing.T) {
	e := desktopEvent{ID: 1, Machining: &TeamNotice{ID: 1}}
	inspection := desktopEvent{ID: 2, Pending: true}
	old := desktopView{Unread: 2, Events: []desktopEvent{e, inspection}}
	v := desktopExcludeConfirmed(old, map[int64]bool{1: true})
	if v.Unread != 1 || len(v.Events) != 1 || v.Events[0].ID != 2 {
		t.Fatal("stale sample reintroduced confirmed alert or removed inspection")
	}
	if old.Unread != 2 || len(old.Events) != 2 {
		t.Fatal("mutated sample")
	}
	latest := desktopView{Unread: 1, Events: []desktopEvent{inspection}}
	v = desktopExcludeConfirmed(latest, map[int64]bool{1: true})
	if v.Unread != 1 {
		t.Fatal("double decrement")
	}
}
