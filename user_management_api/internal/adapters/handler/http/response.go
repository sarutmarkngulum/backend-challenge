package http

import (
	"encoding/json"
	"net/http"

	"backend-challenge/internal/core/apperrors"
)

type apiResponse struct {
	Success bool      `json:"success"`
	Message string    `json:"message"`
	Data    any       `json:"data,omitempty"`
	Error   *apiError `json:"error,omitempty"`
}

type apiError struct {
	Message string `json:"message"`
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	writeSuccess(w, status, http.StatusText(status), data)
}

func writeSuccess(w http.ResponseWriter, status int, message string, data any) {
	if message == "" {
		message = http.StatusText(status)
	}

	response := apiResponse{
		Success: true,
		Message: message,
		Data:    data,
	}

	writeResponse(w, status, response)
}

func writeError(w http.ResponseWriter, status int, message string) {
	if message == "" {
		message = http.StatusText(status)
	}

	response := apiResponse{
		Success: false,
		Message: http.StatusText(status),
		Error: &apiError{
			Message: message,
		},
	}

	writeResponse(w, status, response)
}

func writeResponse(w http.ResponseWriter, status int, response apiResponse) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, apperrors.ErrEncodeResponse.Error(), http.StatusInternalServerError)
	}
}

func decodeJSON(r *http.Request, dst any) error {
	defer r.Body.Close()
	return json.NewDecoder(r.Body).Decode(dst)
}

func pathParam(r *http.Request, key string) (string, error) {
	value := r.PathValue(key)
	if value == "" {
		return "", apperrors.ErrInvalidIDFormat
	}
	return value, nil
}
