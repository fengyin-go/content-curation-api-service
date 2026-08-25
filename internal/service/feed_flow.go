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
	for item := range items {
		result = append(result, item)
	}
	if err := <-errs; err != nil {
		return nil, err
	}
	return result, nil
}
