package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"collection/internal/enrichment"
)

func TestCancelledEnrichmentStopsRetries(t *testing.T) {
	started := make(chan struct{}, 3)
	release := make(chan struct{})
	worker := &enrichment.Worker{Started: started, Release: release}
	flow := NewEnrichmentFlow(worker)
	ctx, cancel := context.WithCancel(context.Background())
	finished := make(chan error, 1)
	go func() { finished <- flow.Run(ctx, 3) }()
	<-started
	cancel()
	close(release)
	select {
	case err := <-finished:
		if !errors.Is(err, context.Canceled) || worker.Calls() != 0 {
			t.Fatalf("cancelled enrichment kept retrying: err=%v downstream_calls=%d", err, worker.Calls())
		}
	case <-time.After(time.Second):
		t.Fatal("cancelled enrichment did not stop before the timeout")
	}
}
