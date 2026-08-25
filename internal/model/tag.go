package model

import (
	"strings"
)

type Tag struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func (t *Tag) Validate() error {
	t.Name = strings.TrimSpace(t.Name)
	if t.Name == "" {
		return NewValidationError("name", "标签名称不能为空")
	}
	return nil
}
