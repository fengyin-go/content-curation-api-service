package handler

import (
	"net/http"

	"collection/internal/model"
	"collection/pkg/httpx"
)

func (s *Server) registerCollectionRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/collections", s.createCollection)
	mux.HandleFunc("GET /api/collections", s.listCollections)
	mux.HandleFunc("GET /api/collections/{id}", s.getCollection)
	mux.HandleFunc("PUT /api/collections/{id}", s.updateCollection)
	mux.HandleFunc("DELETE /api/collections/{id}", s.deleteCollection)
	mux.HandleFunc("POST /api/collections/{id}/publish", s.publishCollection)
	mux.HandleFunc("POST /api/collections/{id}/archive", s.archiveCollection)
	mux.HandleFunc("POST /api/collections/{id}/tags", s.addCollectionTag)
	mux.HandleFunc("DELETE /api/collections/{id}/tags/{tag}", s.removeCollectionTag)
}

type createCollectionRequest struct {
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Cover       string   `json:"cover"`
	CategoryID  string   `json:"category_id"`
	Tags        []string `json:"tags"`
}

func (s *Server) createCollection(w http.ResponseWriter, r *http.Request) {
	var req createCollectionRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	coll, err := s.svc.CreateCollection(model.Collection{
		Title:       req.Title,
		Description: req.Description,
		Cover:       req.Cover,
		CategoryID:  req.CategoryID,
		Tags:        req.Tags,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, coll)
}

func (s *Server) listCollections(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.CollectionFilter{
		CategoryID: r.URL.Query().Get("category_id"),
		Status:     r.URL.Query().Get("status"),
		Keyword:    r.URL.Query().Get("keyword"),
		Tag:        r.URL.Query().Get("tag"),
	}
	items, total, err := s.svc.ListCollections(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getCollection(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	coll, err := s.svc.GetCollection(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, coll)
}

type updateCollectionRequest struct {
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Cover       string   `json:"cover"`
	CategoryID  string   `json:"category_id"`
	Tags        []string `json:"tags"`
}

func (s *Server) updateCollection(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateCollectionRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	coll, err := s.svc.UpdateCollection(id, model.Collection{
		Title:       req.Title,
		Description: req.Description,
		Cover:       req.Cover,
		CategoryID:  req.CategoryID,
		Tags:        req.Tags,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, coll)
}

func (s *Server) deleteCollection(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteCollection(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

func (s *Server) publishCollection(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	coll, err := s.svc.PublishCollection(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, coll)
}

func (s *Server) archiveCollection(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	coll, err := s.svc.ArchiveCollection(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, coll)
}

type addTagRequest struct {
	Tag string `json:"tag"`
}

func (s *Server) addCollectionTag(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req addTagRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	coll, err := s.svc.AddCollectionTag(id, req.Tag)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, coll)
}

func (s *Server) removeCollectionTag(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	tagName := r.PathValue("tag")
	coll, err := s.svc.RemoveCollectionTag(id, tagName)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, coll)
}
