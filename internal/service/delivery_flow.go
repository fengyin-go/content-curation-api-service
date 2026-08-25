package service

import "collection/internal/delivery"

type DeliveryFlow struct {
	tracker *delivery.Tracker
	sent    map[string]bool
}

func NewDeliveryFlow(tracker *delivery.Tracker) *DeliveryFlow {
	return &DeliveryFlow{tracker: tracker, sent: make(map[string]bool)}
}

func (f *DeliveryFlow) Deliver(key string, version int) {
	if !f.sent[key] {
		f.sent[key] = true
	}
	f.tracker.Apply(key, delivery.State{Version: version, Status: "delivered"})
}

func (f *DeliveryFlow) DelayedProgress(key string, version int) {
	f.tracker.Apply(key, delivery.State{Version: version, Status: "processing"})
}

func (f *DeliveryFlow) State(key string) delivery.State { return f.tracker.Get(key) }
