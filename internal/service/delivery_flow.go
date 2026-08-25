package service

import (
	"fmt"

	"collection/internal/delivery"
)

type DeliveryFlow struct {
	tracker   *delivery.Tracker
	sent      map[string]bool
	sentCount int
}

func NewDeliveryFlow(tracker *delivery.Tracker) *DeliveryFlow {
	return &DeliveryFlow{tracker: tracker, sent: make(map[string]bool)}
}

func (f *DeliveryFlow) Deliver(key string, version int) {
	attemptKey := fmt.Sprintf("%s-%d", key, version)
	if !f.sent[attemptKey] {
		f.sent[attemptKey] = true
		f.sentCount++
	}
	f.tracker.Apply(key, delivery.State{Version: version, Status: "delivered"})
}

func (f *DeliveryFlow) DelayedProgress(key string, version int) {
	f.tracker.Apply(key, delivery.State{Version: version, Status: "processing"})
}

func (f *DeliveryFlow) State(key string) delivery.State { return f.tracker.Get(key) }

func (f *DeliveryFlow) SentCount() int { return f.sentCount }
