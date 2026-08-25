package service

import (
	"reflect"
	"testing"

	"collection/internal/requestmeta"
)

func TestAuditCallbackKeepsRequestViewer(t *testing.T) {
	flow := NewAuditFlow(requestmeta.NewPool())
	alice, finishAlice := flow.Begin("alice")
	flow.End(alice)
	bob, finishBob := flow.Begin("bob")
	finishAlice()
	finishBob()
	flow.End(bob)
	if got, want := flow.Seen(), []string{"alice", "bob"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("deferred audit callbacks crossed request viewers: got %v want %v", got, want)
	}
}
