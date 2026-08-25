package service

import (
	"context"

	"collection/internal/feed"
)

type FeedFlow struct {
	producer *feed.Producer
}

func NewFeedFlow(producer *feed.Producer) *FeedFlow {
	return &FeedFlow{producer: producer}
}

func (f *FeedFlow) Collect(ctx context.Context, titles []string) ([]string, error) {
	items, errs := f.producer.Stream(ctx, titles)
	result := make([]string, 0, len(titles))
	for items != nil || errs != nil {
		select {
		case item, ok := <-items:
			if !ok {
				items = nil
				continue
			}
			result = append(result, item)
		case err, ok := <-errs:
			if !ok {
				errs = nil
				continue
			}
			return nil, err
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	return result, nil
}
