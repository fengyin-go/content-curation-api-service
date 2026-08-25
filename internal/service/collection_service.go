package service

import (
	"sort"
	"time"

	"collection/internal/model"
	"collection/internal/store"
	"collection/pkg/idgen"
)

func (s *Service) CreateCollection(input model.Collection) (*model.Collection, error) {
	input.ID = idgen.Hex()
	input.CreatedAt = time.Now()
	input.UpdatedAt = input.CreatedAt
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetCategory(input.CategoryID); err != nil {
		if err == store.ErrNotFound {
			return nil, model.NewValidationError("category_id", "分类不存在")
		}
		return nil, err
	}
	if err := s.store.CreateCollection(&input); err != nil {
		return nil, err
	}
	return &input, nil
}

func (s *Service) GetCollection(id string) (*model.Collection, error) {
	return s.store.GetCollection(id)
}

func (s *Service) ListCollections(filter model.CollectionFilter, page, size int) ([]*model.Collection, int, error) {
	all := s.store.ListCollections()
	matched := make([]*model.Collection, 0, len(all))
	for _, c := range all {
		if filter.Match(c) {
			matched = append(matched, c)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Collection{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateCollection(id string, input model.Collection) (*model.Collection, error) {
	c, err := s.store.GetCollection(id)
	if err != nil {
		return nil, err
	}
	c.Title = input.Title
	c.Description = input.Description
	c.Cover = input.Cover
	c.CategoryID = input.CategoryID
	c.UpdatedAt = time.Now()
	if err := c.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetCategory(c.CategoryID); err != nil {
		if err == store.ErrNotFound {
			return nil, model.NewValidationError("category_id", "分类不存在")
		}
		return nil, err
	}
	if err := s.store.UpdateCollection(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Service) DeleteCollection(id string) error {
	return s.store.DeleteCollection(id)
}

func (s *Service) PublishCollection(id string) (*model.Collection, error) {
	c, err := s.store.GetCollection(id)
	if err != nil {
		return nil, err
	}
	if !model.CanTransition(c.Status, model.CollectionPublished) {
		return nil, model.NewValidationError("status", "当前状态不允许发布")
	}
	c.Status = model.CollectionPublished
	c.UpdatedAt = time.Now()
	if err := s.store.UpdateCollection(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Service) ArchiveCollection(id string) (*model.Collection, error) {
	c, err := s.store.GetCollection(id)
	if err != nil {
		return nil, err
	}
	if !model.CanTransition(c.Status, model.CollectionArchived) {
		return nil, model.NewValidationError("status", "当前状态不允许归档")
	}
	c.Status = model.CollectionArchived
	c.UpdatedAt = time.Now()
	if err := s.store.UpdateCollection(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Service) AddCollectionTag(id string, tagName string) (*model.Collection, error) {
	c, err := s.store.GetCollection(id)
	if err != nil {
		return nil, err
	}
	for _, t := range c.Tags {
		if t == tagName {
			return nil, store.ErrConflict
		}
	}
	c.Tags = append(c.Tags, tagName)
	c.UpdatedAt = time.Now()
	if err := s.store.UpdateCollection(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Service) RemoveCollectionTag(id string, tagName string) (*model.Collection, error) {
	c, err := s.store.GetCollection(id)
	if err != nil {
		return nil, err
	}
	found := false
	newTags := make([]string, 0, len(c.Tags))
	for _, t := range c.Tags {
		if t == tagName {
			found = true
			continue
		}
		newTags = append(newTags, t)
	}
	if !found {
		return nil, store.ErrNotFound
	}
	c.Tags = newTags
	c.UpdatedAt = time.Now()
	if err := s.store.UpdateCollection(c); err != nil {
		return nil, err
	}
	return c, nil
}
