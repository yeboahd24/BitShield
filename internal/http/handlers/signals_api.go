package handlers

import (
	"net/http"
	"time"

	"github.com/you/fraud-engine/internal/bitmask"
	"github.com/you/fraud-engine/internal/util"
)

// APISignal represents a signal for API responses (matching frontend interface)
type APISignal struct {
	ID          int32     `json:"id"`
	Name        string    `json:"name"`
	BitPosition int32     `json:"bit_position"`
	Description string    `json:"description"`
	Enabled     bool      `json:"enabled"`
	CreatedAt   time.Time `json:"created_at"`
}

// UpdatedSignalsHandler provides API-compatible signal responses
type UpdatedSignalsHandler struct{}

func NewUpdatedSignalsHandler() *UpdatedSignalsHandler {
	return &UpdatedSignalsHandler{}
}

func (h *UpdatedSignalsHandler) List(w http.ResponseWriter, r *http.Request) {
	signals := bitmask.GetSignals()
	
	// Convert internal signals to API format
	apiSignals := make([]APISignal, len(signals))
	for i, sig := range signals {
		apiSignals[i] = APISignal{
			ID:          int32(i + 1), // Generate sequential IDs for now
			Name:        sig.Name,
			BitPosition: sig.BitPosition,
			Description: sig.Description,
			Enabled:     true, // All loaded signals are enabled
			CreatedAt:   time.Now(), // Placeholder timestamp
		}
	}
	
	util.WriteJSON(w, http.StatusOK, apiSignals)
}