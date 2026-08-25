package requestmeta

import "sync"

type Session struct {
	Viewer string
}

type Pool struct {
	mu   sync.Mutex
	free *Session
}

func NewPool() *Pool { return &Pool{} }

func (p *Pool) Acquire(viewer string) *Session {
	p.mu.Lock()
	session := p.free
	p.free = nil
	p.mu.Unlock()
	if session == nil {
		session = &Session{}
	}
	session.Viewer = viewer
	return session
}

func (p *Pool) Release(session *Session) {
	session.Viewer = ""
	p.mu.Lock()
	p.free = session
	p.mu.Unlock()
}
