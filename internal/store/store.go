// Package store 定义数据访问接口与内存实现。
package store

import (
	"errors"

	"collection/internal/model"
)

var (
	ErrNotFound = errors.New("记录不存在")
	ErrConflict = errors.New("记录已存在或状态冲突")
)

// Store 聚合全部实体的数据访问方法，便于测试时替换实现。
type Store interface {
	CreateCollection(c *model.Collection) error
	GetCollection(id string) (*model.Collection, error)
	ListCollections() []*model.Collection
	UpdateCollection(c *model.Collection) error
	DeleteCollection(id string) error

	CreateItem(i *model.Item) error
	GetItem(id string) (*model.Item, error)
	ListItems() []*model.Item
	UpdateItem(i *model.Item) error
	DeleteItem(id string) error

	CreateCategory(c *model.Category) error
	GetCategory(id string) (*model.Category, error)
	ListCategories() []*model.Category
	UpdateCategory(c *model.Category) error
	DeleteCategory(id string) error

	CreateTag(t *model.Tag) error
	GetTag(id string) (*model.Tag, error)
	GetTagByName(name string) (*model.Tag, error)
	ListTags() []*model.Tag
	UpdateTag(t *model.Tag) error
	DeleteTag(id string) error
}
