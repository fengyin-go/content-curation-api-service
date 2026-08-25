package enrichment

import (
	"context"
	"sync"
)

type Worker struct {
	mu      sync.Mutex
	calls   int
	Started chan struct{}
	Release <-chan struct{}
}

func (w *Worker) Enrich(ctx context.Context) error {
	if w.Started != nil {
		select {
		case w.Started <- struct{}{}:
		default:
		}
	}
	if w.Release != nil {
		<-w.Release
	}
	w.mu.Lock()
	w.calls++
	w.mu.Unlock()
	return nil
}

func (w *Worker) Calls() int {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.calls
}
