package service

import (
	"errors"

	"collection/internal/review"
)

type ReviewFlow struct {
	gateway  *review.Gateway
	accepted int
}

func NewReviewFlow(gateway *review.Gateway) *ReviewFlow {
	return &ReviewFlow{gateway: gateway}
}

func (f *ReviewFlow) Submit() error {
	for attempt := 0; attempt < 2; attempt++ {
		err := review.Normalize(f.gateway.Check())
		if err == nil {
			f.accepted++
			return nil
		}
		if errors.Is(err, review.ErrRejected) {
			return err
		}
	}
	return review.ErrTemporary
}

func (f *ReviewFlow) Accepted() int { return f.accepted }
