package handlers

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/you/fraud-engine/internal/util"
)

type BlacklistHandler struct {
	blacklist BlacklistService
}

type BlacklistService interface {
	Add(ctx context.Context, email string) error
	Remove(ctx context.Context, email string) error
}

func NewBlacklistHandler(blacklist BlacklistService) *BlacklistHandler {
	return &BlacklistHandler{blacklist: blacklist}
}

type BlacklistRequest struct {
	Email string `json:"email"`
}

func (h *BlacklistHandler) Add(w http.ResponseWriter, r *http.Request) {
	var req BlacklistRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		util.WriteError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.Email == "" {
		util.WriteError(w, http.StatusBadRequest, "Email is required")
		return
	}

	if err := h.blacklist.Add(r.Context(), req.Email); err != nil {
		util.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}

	util.WriteJSON(w, http.StatusOK, map[string]string{"status": "added"})
}

func (h *BlacklistHandler) Remove(w http.ResponseWriter, r *http.Request) {
	var req BlacklistRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		util.WriteError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.Email == "" {
		util.WriteError(w, http.StatusBadRequest, "Email is required")
		return
	}

	if err := h.blacklist.Remove(r.Context(), req.Email); err != nil {
		util.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}

	util.WriteJSON(w, http.StatusOK, map[string]string{"status": "removed"})
}
