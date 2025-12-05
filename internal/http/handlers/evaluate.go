package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/you/fraud-engine/internal/evaluator"
	"github.com/you/fraud-engine/internal/logger"
	"github.com/you/fraud-engine/internal/util"
	"go.uber.org/zap"
)

type EvaluateHandler struct {
	evaluator   *evaluator.Evaluator
	homeCountry string
}

func NewEvaluateHandler(eval *evaluator.Evaluator, homeCountry string) *EvaluateHandler {
	return &EvaluateHandler{
		evaluator:   eval,
		homeCountry: homeCountry,
	}
}

type EvaluateRequest struct {
	TraceID string                 `json:"trace_id,omitempty"`
	Event   map[string]interface{} `json:"event"`
}

func (h *EvaluateHandler) Handle(w http.ResponseWriter, r *http.Request) {
	var req EvaluateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		util.WriteError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.Event == nil {
		util.WriteError(w, http.StatusBadRequest, "Event is required")
		return
	}

	// Evaluate event
	result := h.evaluator.Evaluate(r.Context(), req.Event, h.homeCountry)

	// Log triggered rules
	if len(result.Triggered) > 0 {
		logger.Log.Warn("fraud rules triggered",
			zap.String("trace_id", req.TraceID),
			zap.Int("triggered_count", len(result.Triggered)),
			zap.Int("risk_score", result.RiskScore),
			zap.String("risk_level", result.RiskLevel),
		)
	}

	util.WriteJSON(w, http.StatusOK, result)
}
