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
		// 每次发起下游调用前先确认请求是否已取消，避免取消后继续产生下游调用。
		if err := ctx.Err(); err != nil {
			return err
		}
		// 必须透传请求 ctx，而非 context.Background()，否则下游永远感知不到取消。
		if err := f.worker.Enrich(ctx); err != nil {
			return err
		}
	}
	return nil
}
