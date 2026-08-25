package service

import (
	"collection/internal/model"
	"collection/pkg/idgen"
)

func (s *Service) CreateCategory(input model.Category) (*model.Category, error) {
	input.ID = idgen.Hex()
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.CreateCategory(&input); err != nil {
		return nil, err
	}
	return &input, nil
}

func (s *Service) GetCategory(id string) (*model.Category, error) {
	return s.store.GetCategory(id)
}

func (s *Service) ListCategories() ([]*model.Category, error) {
	return s.store.ListCategories(), nil
}

func (s *Service) UpdateCategory(id string, input model.Category) (*model.Category, error) {
	c, err := s.store.GetCategory(id)
	if err != nil {
		return nil, err
	}
	c.Name = input.Name
	c.Description = input.Description
	if err := c.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateCategory(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Service) DeleteCategory(id string) error {
	return s.store.DeleteCategory(id)
}
