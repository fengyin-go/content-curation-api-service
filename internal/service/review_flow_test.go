package service

import (
	"errors"
	"testing"

	"collection/internal/review"
)

func TestRejectedReviewIsNotRetried(t *testing.T) {
	gateway := &review.Gateway{Results: []error{review.ErrRejected, nil}}
	flow := NewReviewFlow(gateway)
	err := flow.Submit()
	if !errors.Is(err, review.ErrRejected) {
		t.Fatalf("rejected review lost its error identity and returned %v", err)
	}
	if gateway.Calls != 1 {
		t.Fatalf("rejected review should not be retried, got %d gateway calls", gateway.Calls)
	}
	if flow.Accepted() != 0 {
		t.Fatalf("rejected review left an accepted side effect count of %d", flow.Accepted())
	}
}
