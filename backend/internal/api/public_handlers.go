package api

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/troybhareswara/aeterna-fashion/backend/internal/store"
)

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if err := s.store.DB().PingContext(r.Context()); err != nil {
		writeError(w, http.StatusServiceUnavailable, "DB_UNAVAILABLE", "database check failed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{
		"status": "ok",
		"db":     "ok",
	})
}

func (s *Server) handlePublicCollections(w http.ResponseWriter, r *http.Request) {
	items, err := s.store.ListCollections(r.Context(), false)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) handlePublicCategories(w http.ResponseWriter, r *http.Request) {
	gender := r.URL.Query().Get("gender")
	items, err := s.store.ListCategories(r.Context(), gender)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) handlePublicProducts(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	minPrice, _ := strconv.ParseInt(q.Get("min_price"), 10, 64)
	maxPrice, _ := strconv.ParseInt(q.Get("max_price"), 10, 64)
	limit, _ := strconv.ParseInt(q.Get("limit"), 10, 64)
	offset, _ := strconv.ParseInt(q.Get("offset"), 10, 64)

	items, total, err := s.store.ListProducts(r.Context(), store.ProductFilter{
		Gender:         q.Get("gender"),
		CategorySlug:   q.Get("category"),
		CollectionSlug: q.Get("collection"),
		Availability:   q.Get("status"),
		Query:          q.Get("q"),
		MinPriceIDR:    minPrice,
		MaxPriceIDR:    maxPrice,
		Sort:           q.Get("sort"),
		IncludeDrafts:  false,
		Limit:          limit,
		Offset:         offset,
	})
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"items": items,
		"total": total,
	})
}

func (s *Server) handlePublicProductDetail(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	product, err := s.store.GetProductBySlug(r.Context(), slug)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"product": product})
}

func (s *Server) handleServeMedia(w http.ResponseWriter, r *http.Request) {
	filename := chi.URLParam(r, "filename")
	serveRootFile(w, r, s.mediaRoot, filename, false)
}
