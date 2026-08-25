package service

import (
	"context"

	"collection/internal/publication"
)

type PublicationFlow struct {
	runner *publication.Runner
}

func NewPublicationFlow(runner *publication.Runner) *PublicationFlow {
	return &PublicationFlow{runner: runner}
}

func (f *PublicationFlow) Submit(ctx context.Context, title string) error {
	return f.runner.Run(ctx, title)
}
