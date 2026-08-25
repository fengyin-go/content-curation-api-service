package service

import (
	"sync"

	"collection/internal/draft"
)

type DraftFlow struct {
	mu      sync.Mutex
	builder *draft.Builder
	cache   map[string]*draft.Draft
}

func NewDraftFlow(builder *draft.Builder) *DraftFlow {
	return &DraftFlow{builder: builder, cache: make(map[string]*draft.Draft)}
}

func (f *DraftFlow) Build(key, title, body string) (*draft.Draft, error) {
	result, err := f.builder.Build(key, title, body)
	if err != nil {
		return nil, err
	}
	f.mu.Lock()
	f.cache[key] = result
	f.mu.Unlock()
	return result, nil
}

func (f *DraftFlow) Get(key string) (*draft.Draft, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	result, ok := f.cache[key]
	return result, ok
}
