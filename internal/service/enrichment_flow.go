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
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := f.worker.Enrich(ctx); err != nil {
			return err
		}
	}
	return nil
}
