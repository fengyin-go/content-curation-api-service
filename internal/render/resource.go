package render

import (
	"errors"
	"sync"
)

var ErrRender = errors.New("渲染失败")

type Resource struct {
	mu      sync.Mutex
	closed  bool
	onClose func()
}

func (r *Resource) Close() {
	r.mu.Lock()
	if r.closed {
		r.mu.Unlock()
		return
	}
	r.closed = true
	onClose := r.onClose
	r.mu.Unlock()
	if onClose != nil {
		onClose()
	}
}

func (r *Resource) Closed() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.closed
}

type Factory struct {
	mu      sync.Mutex
	limit   int
	active  int
	Created []*Resource
}

func NewFactory(limit int) *Factory { return &Factory{limit: limit} }

func (f *Factory) Open() (*Resource, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.limit > 0 && f.active >= f.limit {
		return nil, errors.New("渲染资源已耗尽")
	}
	f.active++
	resource := &Resource{onClose: func() {
		f.mu.Lock()
		f.active--
		f.mu.Unlock()
	}}
	f.Created = append(f.Created, resource)
	return resource, nil
}
