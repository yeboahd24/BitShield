package handlers

import (
	"context"
	"net/http"

	"github.com/you/fraud-engine/internal/util"
)

type CacheHandler struct {
	cache CacheInvalidator
}

type CacheInvalidator interface {
	Invalidate(ctx context.Context) error
}

func NewCacheHandler(cache CacheInvalidator) *CacheHandler {
	return &CacheHandler{cache: cache}
}

func (h *CacheHandler) Invalidate(w http.ResponseWriter, r *http.Request) {
	if err := h.cache.Invalidate(r.Context()); err != nil {
		util.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}

	util.WriteJSON(w, http.StatusOK, map[string]string{"status": "cache invalidated"})
}
