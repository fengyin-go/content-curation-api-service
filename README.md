# Collection 内容专题合集服务

纯 Go 标准库实现的业务后端，零第三方依赖。

## 运行

```bash
cd origin
go run ./cmd/server
```

## 构建

```bash
go build ./cmd/server
```

## API 一览

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/collections | 创建专题 |
| GET | /api/collections | 专题列表（支持分类/状态/关键词/分页） |
| GET | /api/collections/{id} | 专题详情 |
| PUT | /api/collections/{id} | 更新专题 |
| DELETE | /api/collections/{id} | 删除专题 |
| POST | /api/collections/{id}/publish | 发布专题（draft→published） |
| POST | /api/collections/{id}/archive | 归档专题（draft/published→archived） |
| POST | /api/collections/{id}/tags | 添加标签 |
| DELETE | /api/collections/{id}/tags/{tag} | 删除标签 |
| POST | /api/items | 创建条目 |
| GET | /api/items | 条目列表（支持 collection_id/关键词/分页） |
| GET | /api/items/{id} | 条目详情 |
| PUT | /api/items/{id} | 更新条目 |
| DELETE | /api/items/{id} | 删除条目 |
| POST | /api/items/{id}/move-up | 条目上移 |
| POST | /api/items/{id}/move-down | 条目下移 |
| POST | /api/items/{id}/top | 条目置顶 |
| POST | /api/categories | 创建分类 |
| GET | /api/categories | 分类列表 |
| GET | /api/categories/{id} | 分类详情 |
| PUT | /api/categories/{id} | 更新分类 |
| DELETE | /api/categories/{id} | 删除分类 |
| POST | /api/tags | 创建标签 |
| GET | /api/tags | 标签列表 |
| GET | /api/tags/{id} | 标签详情 |
| PUT | /api/tags/{id} | 更新标签 |
| DELETE | /api/tags/{id} | 删除标签 |
