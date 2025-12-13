package handlers

import (
	"net/http"

	"github.com/you/fraud-engine/internal/bitmask"
	"github.com/you/fraud-engine/internal/util"
)

type SignalsHandler struct{}

func NewSignalsHandler() *SignalsHandler {
	return &SignalsHandler{}
}

func (h *SignalsHandler) List(w http.ResponseWriter, r *http.Request) {
	signals := bitmask.GetSignals()
	// Return just the array of signals to match frontend expectations
	util.WriteJSON(w, http.StatusOK, signals)
}
