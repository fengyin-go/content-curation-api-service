package publication

import (
	"context"
	"sync"
)

type Runner struct {
	mu        sync.Mutex
	completed []string
}

func (r *Runner) Run(ctx context.Context, title string) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	r.mu.Lock()
	r.completed = append(r.completed, title)
	r.mu.Unlock()
	return nil
}

func (r *Runner) Completed() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.completed...)
}
