package service

import "collection/internal/policy"

type PolicyFlow struct {
	validator policy.Validator
}

func NewPolicyFlow(validator policy.Validator) *PolicyFlow {
	return &PolicyFlow{validator: validator}
}

func (f *PolicyFlow) Allow(word string) bool {
	if f.validator == nil {
		return true
	}
	return f.validator.Validate(word)
}
