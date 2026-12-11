package handler

import (
	"encoding/json"
	"net/http"
)

// Error codes returned in ErrorResponse.Code.
const (
	codeInvalidRequest          = "INVALID_REQUEST"
	codeInvalidID               = "INVALID_ID"
	codeValidationError         = "VALIDATION_ERROR"
	codeInvalidStatus           = "INVALID_STATUS"
	codeOrderNotFound           = "ORDER_NOT_FOUND"
	codeInvalidStatusTransition = "INVALID_STATUS_TRANSITION"
	codeInternalError           = "INTERNAL_ERROR"
)

// ErrorResponse is the unified error format of the API.
type ErrorResponse struct {
	Error string `json:"error" example:"status transition is not allowed"`
	Code  string `json:"code" example:"INVALID_STATUS_TRANSITION"`
}

// HealthResponse is the body of GET /health.
type HealthResponse struct {
	Status string `json:"status" example:"ok"`
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, ErrorResponse{Error: message, Code: code})
}
