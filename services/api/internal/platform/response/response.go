package response

import (
	"encoding/json"
	"net/http"
)

type Envelope struct {
	Success       bool        `json:"success"`
	Data          interface{} `json:"data,omitempty"`
	Error         *APIError   `json:"error,omitempty"`
	CorrelationID string      `json:"correlation_id,omitempty"`
}

type APIError struct {
	Code    string      `json:"code"`
	Message string      `json:"message"`
	Details interface{} `json:"details,omitempty"`
}

func JSON(w http.ResponseWriter, status int, payload Envelope) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func OK(w http.ResponseWriter, data interface{}, correlationID string) {
	JSON(w, http.StatusOK, Envelope{
		Success:       true,
		Data:          data,
		CorrelationID: correlationID,
	})
}

func Err(w http.ResponseWriter, status int, code string, message string, details interface{}, correlationID string) {
	JSON(w, status, Envelope{
		Success: false,
		Error: &APIError{
			Code:    code,
			Message: message,
			Details: details,
		},
		CorrelationID: correlationID,
	})
}
