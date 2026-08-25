package service

import (
	"sync"

	"collection/internal/requestmeta"
)

type AuditFlow struct {
	pool *requestmeta.Pool
	mu   sync.Mutex
	seen []string
}

func NewAuditFlow(pool *requestmeta.Pool) *AuditFlow {
	return &AuditFlow{pool: pool}
}

func (f *AuditFlow) Begin(viewer string) (*requestmeta.Session, func()) {
	session := f.pool.Acquire(viewer)
	snapshot := session.Viewer
	return session, func() {
		f.mu.Lock()
		f.seen = append(f.seen, snapshot)
		f.mu.Unlock()
	}
}

func (f *AuditFlow) End(session *requestmeta.Session) { f.pool.Release(session) }

func (f *AuditFlow) Seen() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.seen...)
}
