package model

import (
	"strings"
	"time"
)

const (
	CollectionDraft     = "draft"
	CollectionPublished = "published"
	CollectionArchived  = "archived"
)

var collectionTransitions = map[string]map[string]bool{
	CollectionDraft:     {CollectionPublished: true, CollectionArchived: true},
	CollectionPublished: {CollectionArchived: true},
}

// CanTransition 校验专题状态机流转是否合法。
func CanTransition(from, to string) bool {
	if m, ok := collectionTransitions[from]; ok {
		return m[to]
	}
	return false
}

type Collection struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Cover       string    `json:"cover"`
	CategoryID  string    `json:"category_id"`
	Status      string    `json:"status"`
	Tags        []string  `json:"tags"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (c *Collection) Validate() error {
	c.Title = strings.TrimSpace(c.Title)
	c.Description = strings.TrimSpace(c.Description)
	c.Cover = strings.TrimSpace(c.Cover)
	c.CategoryID = strings.TrimSpace(c.CategoryID)
	if c.Title == "" {
		return NewValidationError("title", "专题标题不能为空")
	}
	if c.CategoryID == "" {
		return NewValidationError("category_id", "分类 ID 不能为空")
	}
	if c.Status == "" {
		c.Status = CollectionDraft
	}
	if c.Status != CollectionDraft && c.Status != CollectionPublished && c.Status != CollectionArchived {
		return NewValidationError("status", "专题状态不合法")
	}
	return nil
}

type CollectionFilter struct {
	CategoryID string
	Status     string
	Keyword    string
	Tag        string
}

func (f CollectionFilter) Match(c *Collection) bool {
	if f.CategoryID != "" && c.CategoryID != f.CategoryID {
		return false
	}
	if f.Status != "" && c.Status != f.Status {
		return false
	}
	if f.Tag != "" {
		found := false
		for _, t := range c.Tags {
			if t == f.Tag {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(c.Title), k) &&
			!strings.Contains(strings.ToLower(c.Description), k) {
			return false
		}
	}
	return true
}
