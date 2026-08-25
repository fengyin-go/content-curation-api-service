package store

import "collection/internal/model"

func (s *MemoryStore) CreateCollection(c *model.Collection) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.collections[c.ID] = c
	return nil
}

func (s *MemoryStore) GetCollection(id string) (*model.Collection, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	c, ok := s.collections[id]
	if !ok {
		return nil, ErrNotFound
	}
	return c, nil
}

func (s *MemoryStore) ListCollections() []*model.Collection {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Collection, 0, len(s.collections))
	for _, c := range s.collections {
		list = append(list, c)
	}
	return list
}

func (s *MemoryStore) UpdateCollection(c *model.Collection) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.collections[c.ID]; !ok {
		return ErrNotFound
	}
	s.collections[c.ID] = c
	return nil
}

func (s *MemoryStore) DeleteCollection(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.collections[id]; !ok {
		return ErrNotFound
	}
	delete(s.collections, id)
	return nil
}
