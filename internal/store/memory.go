package store

import (
	"sync"

	"collection/internal/model"
)

type MemoryStore struct {
	mu          sync.RWMutex
	collections map[string]*model.Collection
	items       map[string]*model.Item
	categories  map[string]*model.Category
	tags        map[string]*model.Tag
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		collections: make(map[string]*model.Collection),
		items:       make(map[string]*model.Item),
		categories:  make(map[string]*model.Category),
		tags:        make(map[string]*model.Tag),
	}
}

var _ Store = (*MemoryStore)(nil)
