package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"forum/backend/internal/dto"
	"forum/backend/internal/services"
)

// writeJSON encodes v as JSON and writes it with the given HTTP status code.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// writeError writes a JSON error response using a standardized status DTO.
func writeError(w http.ResponseWriter, message string, status int) {
	writeJSON(w, status, dto.StatusResponse{Status: "error", Message: message})
}

// writeSuccess writes a standardized success response with optional data.
func writeSuccess(w http.ResponseWriter, status int, message string, data any) {
	writeJSON(w, status, dto.StatusResponse{Status: "success", Message: message, Data: data})
}

func statusCodeFromServiceError(err error) int {
	var validationErr *services.ValidationError
	var conflictErr *services.ConflictError
	var notFoundErr *services.NotFoundError
	var internalErr *services.InternalError

	if errors.As(err, &validationErr) {
		return http.StatusBadRequest
	}
	if errors.As(err, &conflictErr) {
		return http.StatusConflict
	}
	if errors.As(err, &notFoundErr) {
		return http.StatusNotFound
	}
	if errors.As(err, &internalErr) {
		return http.StatusInternalServerError
	}
	return http.StatusInternalServerError
}
