package service

import (
	"context"

	"collection/internal/enrichment"
)

type EnrichmentFlow struct {
	worker *enrichment.Worker
}

func NewEnrichmentFlow(worker *enrichment.Worker) *EnrichmentFlow {
	return &EnrichmentFlow{worker: worker}
}

func (f *EnrichmentFlow) Run(ctx context.Context, attempts int) error {
	for i := 0; i < attempts; i++ {
		if err := f.worker.Enrich(context.Background()); err != nil {
			return err
		}
	}
	return nil
}
