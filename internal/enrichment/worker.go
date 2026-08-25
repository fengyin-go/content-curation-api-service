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
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	if w.Started != nil {
		select {
		case w.Started <- struct{}{}:
		default:
		}
	}
	if w.Release != nil {
		select {
		case <-w.Release:
		case <-ctx.Done():
			return ctx.Err()
		}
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
