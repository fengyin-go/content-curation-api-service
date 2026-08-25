package feed

import (
	"context"
	"errors"
)

var ErrEmptyTitle = errors.New("订阅条目标题为空")

type Producer struct{}

func (p *Producer) Stream(ctx context.Context, titles []string) (<-chan string, <-chan error) {
	items := make(chan string)
	errs := make(chan error, 1)
	go func() {
		defer close(items)
		defer close(errs)
		for _, title := range titles {
			if title == "" {
				errs <- ErrEmptyTitle
				return
			}
			select {
			case items <- title:
			case <-ctx.Done():
				errs <- ctx.Err()
				return
			}
		}
	}()
	return items, errs
}
