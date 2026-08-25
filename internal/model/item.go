package model

import (
	"strings"
	"time"
)

type Item struct {
	ID           string    `json:"id"`
	CollectionID string    `json:"collection_id"`
	Title        string    `json:"title"`
	URL          string    `json:"url"`
	Summary      string    `json:"summary"`
	SortOrder    int       `json:"sort_order"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (i *Item) Validate() error {
	i.Title = strings.TrimSpace(i.Title)
	i.URL = strings.TrimSpace(i.URL)
	i.Summary = strings.TrimSpace(i.Summary)
	i.CollectionID = strings.TrimSpace(i.CollectionID)
	if i.Title == "" {
		return NewValidationError("title", "条目标题不能为空")
	}
	if i.CollectionID == "" {
		return NewValidationError("collection_id", "所属专题 ID 不能为空")
	}
	if i.URL == "" {
		return NewValidationError("url", "条目链接不能为空")
	}
	return nil
}

type ItemFilter struct {
	CollectionID string
	Keyword      string
}

func (f ItemFilter) Match(i *Item) bool {
	if f.CollectionID != "" && i.CollectionID != f.CollectionID {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(i.Title), k) &&
			!strings.Contains(strings.ToLower(i.Summary), k) {
			return false
		}
	}
	return true
}
