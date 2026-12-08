package main

// UI requests/takes never wait for the app lock or disk; one snapshot is in flight.
type desktopSampler struct {
	pending chan struct{}
	ready   chan desktopView
}

func newDesktopSampler() *desktopSampler {
	return &desktopSampler{pending: make(chan struct{}, 1), ready: make(chan desktopView, 1)}
}
func (s *desktopSampler) request(sample func() desktopView, notify func()) bool {
	select {
	case s.pending <- struct{}{}:
	default:
		return false
	}
	go func() { s.ready <- sample(); notify() }()
	return true
}
func (s *desktopSampler) take() (desktopView, bool) {
	select {
	case v := <-s.ready:
		<-s.pending
		return v, true
	default:
		return desktopView{}, false
	}
}

// A committed native confirmation must not be undone visually by an older sample.
func desktopExcludeConfirmed(v desktopView, confirmed map[int64]bool) desktopView {
	if len(confirmed) == 0 {
		return v
	}
	events := make([]desktopEvent, 0, len(v.Events))
	for _, e := range v.Events {
		if e.Machining != nil && confirmed[e.ID] {
			if v.Unread > 0 {
				v.Unread--
			}
			continue
		}
		events = append(events, e)
	}
	v.Events = events
	return v
}
