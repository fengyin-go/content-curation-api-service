package delivery

import "sync"

type State struct {
	Version int
	Status  string
}

type Tracker struct {
	mu    sync.Mutex
	state map[string]State
}

func NewTracker() *Tracker { return &Tracker{state: make(map[string]State)} }

func (t *Tracker) Apply(key string, next State) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	current := t.state[key]
	if next.Version < current.Version {
		return false
	}
	t.state[key] = next
	return true
}

func (t *Tracker) Get(key string) State {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.state[key]
}
