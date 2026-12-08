package main

import (
	"context"
	"path/filepath"
)

// Caller holds a.mu. The durable state was committed before this signal.
func (a *App) queueDerivedReport() {
	a.reportRevision++
	select {
	case a.reportAsync <- struct{}{}:
	default:
	}
}
func (a *App) startDerivedReportWorker(ctx context.Context) {
	a.mu.Lock()
	if a.reportAsync != nil {
		a.mu.Unlock()
		return
	}
	a.reportAsync = make(chan struct{}, 1)
	a.reportAsyncDone = make(chan struct{})
	a.queueDerivedReport()
	a.mu.Unlock()
	go func() {
		defer close(a.reportAsyncDone)
		for {
			select {
			case <-ctx.Done():
				return
			case <-a.reportAsync:
			}
			a.mu.Lock()
			revision := a.reportRevision
			snapshot, err := clone(a.state)
			build := a.reportBuild
			a.mu.Unlock()
			if err == nil {
				if build == nil {
					build = workbook
				}
				var data []byte
				data, err = build(snapshot)
				a.mu.Lock()
				if ctx.Err() != nil {
					a.mu.Unlock()
					return
				}
				if revision == a.reportRevision {
					if err == nil {
						err = atomicFile(filepath.Join(a.dir, "검사완료기록-복구서버.xlsx"), data)
					}
					a.reportError = ""
					if err != nil {
						a.reportError = err.Error()
					}
				}
				a.mu.Unlock()
			} else {
				a.mu.Lock()
				if revision == a.reportRevision {
					a.reportError = err.Error()
				}
				a.mu.Unlock()
			}
		}
	}()
}
