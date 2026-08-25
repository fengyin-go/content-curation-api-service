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
	// 按值捕获发起请求时的查看者。会话来自池子、可能被后续请求复用并改写
	// Viewer 字段，若在延迟回调里再读 session.Viewer，两条审计会被串成
	// 后一个请求的查看者。
	return session, func() {
		f.mu.Lock()
		f.seen = append(f.seen, viewer)
		f.mu.Unlock()
	}
}

func (f *AuditFlow) End(session *requestmeta.Session) { f.pool.Release(session) }

func (f *AuditFlow) Seen() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.seen...)
}
