package service

import (
	"collection/internal/model"
	"collection/pkg/idgen"
)

func (s *Service) CreateTag(input model.Tag) (*model.Tag, error) {
	input.ID = idgen.Hex()
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.CreateTag(&input); err != nil {
		return nil, err
	}
	return &input, nil
}

func (s *Service) GetTag(id string) (*model.Tag, error) {
	return s.store.GetTag(id)
}

func (s *Service) ListTags() ([]*model.Tag, error) {
	return s.store.ListTags(), nil
}

func (s *Service) UpdateTag(id string, input model.Tag) (*model.Tag, error) {
	t, err := s.store.GetTag(id)
	if err != nil {
		return nil, err
	}
	t.Name = input.Name
	if err := t.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateTag(t); err != nil {
		return nil, err
	}
	return t, nil
}

func (s *Service) DeleteTag(id string) error {
	return s.store.DeleteTag(id)
}
