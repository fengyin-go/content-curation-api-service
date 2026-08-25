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
	// 进入下游前先确认取消状态，对齐 publication.Runner 的约定。
	if err := ctx.Err(); err != nil {
		return err
	}
	if w.Started != nil {
		select {
		case w.Started <- struct{}{}:
		default:
		}
	}
	if w.Release != nil {
		// 在等待下游放行期间也要响应取消，否则取消后仍会阻塞至放行并继续。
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
