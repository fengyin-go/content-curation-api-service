package handler

import (
	"net/http"

	"collection/internal/model"
	"collection/pkg/httpx"
)

func (s *Server) registerItemRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/items", s.createItem)
	mux.HandleFunc("GET /api/items", s.listItems)
	mux.HandleFunc("GET /api/items/{id}", s.getItem)
	mux.HandleFunc("PUT /api/items/{id}", s.updateItem)
	mux.HandleFunc("DELETE /api/items/{id}", s.deleteItem)
	mux.HandleFunc("POST /api/items/{id}/move-up", s.moveItemUp)
	mux.HandleFunc("POST /api/items/{id}/move-down", s.moveItemDown)
	mux.HandleFunc("POST /api/items/{id}/top", s.topItem)
}

type createItemRequest struct {
	CollectionID string `json:"collection_id"`
	Title        string `json:"title"`
	URL          string `json:"url"`
	Summary      string `json:"summary"`
	SortOrder    int    `json:"sort_order"`
}

func (s *Server) createItem(w http.ResponseWriter, r *http.Request) {
	var req createItemRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	item, err := s.svc.CreateItem(model.Item{
		CollectionID: req.CollectionID,
		Title:        req.Title,
		URL:          req.URL,
		Summary:      req.Summary,
		SortOrder:    req.SortOrder,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, item)
}

func (s *Server) listItems(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.ItemFilter{
		CollectionID: r.URL.Query().Get("collection_id"),
		Keyword:      r.URL.Query().Get("keyword"),
	}
	items, total, err := s.svc.ListItems(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getItem(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	item, err := s.svc.GetItem(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, item)
}

type updateItemRequest struct {
	Title     string `json:"title"`
	URL       string `json:"url"`
	Summary   string `json:"summary"`
	SortOrder int    `json:"sort_order"`
}

func (s *Server) updateItem(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateItemRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	item, err := s.svc.UpdateItem(id, model.Item{
		Title:     req.Title,
		URL:       req.URL,
		Summary:   req.Summary,
		SortOrder: req.SortOrder,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, item)
}

func (s *Server) deleteItem(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteItem(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

func (s *Server) moveItemUp(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	item, err := s.svc.MoveItemUp(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, item)
}

func (s *Server) moveItemDown(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	item, err := s.svc.MoveItemDown(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, item)
}

func (s *Server) topItem(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	item, err := s.svc.TopItem(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, item)
}
