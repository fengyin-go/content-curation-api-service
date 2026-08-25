package service

import (
	"testing"

	"collection/internal/policy"
)

func TestDisabledPolicyUsesOpenDefault(t *testing.T) {
	flow := NewPolicyFlow(policy.Load(false))
	var allowed bool
	func() {
		defer func() {
			if recovered := recover(); recovered != nil {
				t.Fatalf("disabled policy panicked through a non-nil validator interface: %v", recovered)
			}
		}()
		allowed = flow.Allow("ordinary")
	}()
	if !allowed {
		t.Fatal("disabled policy should allow ordinary content through the open default")
	}
}
