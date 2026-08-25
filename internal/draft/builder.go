package draft

import (
	"errors"
	"strings"
)

var ErrBuildFailed = errors.New("草稿构建失败")

type Draft struct {
	Key   string
	Title string
	Body  string
}

type Builder struct{}

func (b *Builder) Build(key, title, body string) (result *Draft, err error) {
	defer func() {
		if recover() != nil {
			result = nil
			err = ErrBuildFailed
		}
	}()
	candidate := &Draft{Key: key, Title: strings.TrimSpace(title)}
	if body == "panic" {
		panic("renderer failed")
	}
	candidate.Body = body
	return candidate, nil
}
