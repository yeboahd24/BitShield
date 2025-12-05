package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/you/fraud-engine/internal/bitmask"
	"github.com/you/fraud-engine/internal/rules"
	"github.com/you/fraud-engine/internal/util"
)

type RulesHandler struct {
	service *rules.Service
}

func NewRulesHandler(service *rules.Service) *RulesHandler {
	return &RulesHandler{service: service}
}

func (h *RulesHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req rules.CreateRuleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		util.WriteError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	rule, err := h.service.CreateRule(r.Context(), req)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") || strings.Contains(err.Error(), "23505") {
			util.WriteError(w, http.StatusConflict, "A rule with this name already exists. Please use a different name or update the existing rule.")
			return
		}
		util.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}

	util.WriteJSON(w, http.StatusCreated, rule)
}

func (h *RulesHandler) List(w http.ResponseWriter, r *http.Request) {
	var enabled *bool
	if e := r.URL.Query().Get("enabled"); e != "" {
		val := e == "true"
		enabled = &val
	}

	limit := int32(100)
	if l := r.URL.Query().Get("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil {
			limit = int32(parsed)
		}
	}

	offset := int32(0)
	if o := r.URL.Query().Get("offset"); o != "" {
		if parsed, err := strconv.Atoi(o); err == nil {
			offset = int32(parsed)
		}
	}

	rulesList, err := h.service.ListRules(r.Context(), enabled, limit, offset)
	if err != nil {
		util.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}

	util.WriteJSON(w, http.StatusOK, rulesList)
}

func (h *RulesHandler) Get(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		util.WriteError(w, http.StatusBadRequest, "Invalid rule ID")
		return
	}

	rule, err := h.service.GetRule(r.Context(), int32(id))
	if err != nil {
		util.WriteError(w, http.StatusNotFound, "Rule not found")
		return
	}

	util.WriteJSON(w, http.StatusOK, rule)
}

func (h *RulesHandler) Update(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		util.WriteError(w, http.StatusBadRequest, "Invalid rule ID")
		return
	}

	var req rules.UpdateRuleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		util.WriteError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	rule, err := h.service.UpdateRule(r.Context(), int32(id), req)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") || strings.Contains(err.Error(), "23505") {
			util.WriteError(w, http.StatusConflict, "A rule with this name already exists. Please use a different name.")
			return
		}
		util.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}

	util.WriteJSON(w, http.StatusOK, rule)
}

type CompileBitsRequest struct {
	BitNames []string `json:"bit_names"`
}

type CompileBitsResponse struct {
	Mask     uint64   `json:"mask"`
	BitNames []string `json:"bit_names"`
}

func (h *RulesHandler) CompileBits(w http.ResponseWriter, r *http.Request) {
	var req CompileBitsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		util.WriteError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	mask, err := bitmask.BitsToMask(req.BitNames)
	if err != nil {
		util.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	util.WriteJSON(w, http.StatusOK, CompileBitsResponse{
		Mask:     mask,
		BitNames: req.BitNames,
	})
}
