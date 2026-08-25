package service

import (
	"sort"
	"time"

	"collection/internal/model"
	"collection/internal/store"
	"collection/pkg/idgen"
)

func (s *Service) CreateItem(input model.Item) (*model.Item, error) {
	input.ID = idgen.Hex()
	input.CreatedAt = time.Now()
	input.UpdatedAt = input.CreatedAt
	if err := input.Validate(); err != nil {
		return nil, err
	}
	coll, err := s.store.GetCollection(input.CollectionID)
	if err != nil {
		if err == store.ErrNotFound {
			return nil, model.NewValidationError("collection_id", "所属专题不存在")
		}
		return nil, err
	}
	if coll.Status == model.CollectionArchived {
		return nil, store.ErrConflict
	}
	if err := s.store.CreateItem(&input); err != nil {
		return nil, err
	}
	return &input, nil
}

func (s *Service) GetItem(id string) (*model.Item, error) {
	return s.store.GetItem(id)
}

func (s *Service) ListItems(filter model.ItemFilter, page, size int) ([]*model.Item, int, error) {
	all := s.store.ListItems()
	matched := make([]*model.Item, 0, len(all))
	for _, i := range all {
		if filter.Match(i) {
			matched = append(matched, i)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		if matched[i].SortOrder != matched[j].SortOrder {
			return matched[i].SortOrder < matched[j].SortOrder
		}
		return matched[i].CreatedAt.Before(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Item{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateItem(id string, input model.Item) (*model.Item, error) {
	i, err := s.store.GetItem(id)
	if err != nil {
		return nil, err
	}
	i.Title = input.Title
	i.URL = input.URL
	i.Summary = input.Summary
	i.SortOrder = input.SortOrder
	i.UpdatedAt = time.Now()
	if err := i.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateItem(i); err != nil {
		return nil, err
	}
	return i, nil
}

func (s *Service) DeleteItem(id string) error {
	return s.store.DeleteItem(id)
}

func (s *Service) MoveItemUp(id string) (*model.Item, error) {
	item, err := s.store.GetItem(id)
	if err != nil {
		return nil, err
	}
	all := s.store.ListItems()
	var prev *model.Item
	for _, i := range all {
		if i.CollectionID != item.CollectionID || i.ID == item.ID {
			continue
		}
		if i.SortOrder < item.SortOrder {
			if prev == nil || i.SortOrder > prev.SortOrder {
				prev = i
			}
		}
	}
	if prev == nil {
		return item, nil
	}
	item.SortOrder, prev.SortOrder = prev.SortOrder, item.SortOrder
	item.UpdatedAt = time.Now()
	prev.UpdatedAt = time.Now()
	if err := s.store.UpdateItem(item); err != nil {
		return nil, err
	}
	if err := s.store.UpdateItem(prev); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *Service) MoveItemDown(id string) (*model.Item, error) {
	item, err := s.store.GetItem(id)
	if err != nil {
		return nil, err
	}
	all := s.store.ListItems()
	var next *model.Item
	for _, i := range all {
		if i.CollectionID != item.CollectionID || i.ID == item.ID {
			continue
		}
		if i.SortOrder > item.SortOrder {
			if next == nil || i.SortOrder < next.SortOrder {
				next = i
			}
		}
	}
	if next == nil {
		return item, nil
	}
	item.SortOrder, next.SortOrder = next.SortOrder, item.SortOrder
	item.UpdatedAt = time.Now()
	next.UpdatedAt = time.Now()
	if err := s.store.UpdateItem(item); err != nil {
		return nil, err
	}
	if err := s.store.UpdateItem(next); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *Service) TopItem(id string) (*model.Item, error) {
	item, err := s.store.GetItem(id)
	if err != nil {
		return nil, err
	}
	minOrder := 0
	all := s.store.ListItems()
	for _, i := range all {
		if i.CollectionID == item.CollectionID && i.ID != item.ID {
			if i.SortOrder < minOrder {
				minOrder = i.SortOrder
			}
		}
	}
	item.SortOrder = minOrder - 1
	item.UpdatedAt = time.Now()
	if err := s.store.UpdateItem(item); err != nil {
		return nil, err
	}
	return item, nil
}
