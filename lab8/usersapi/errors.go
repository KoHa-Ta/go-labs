package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
)

var (
	ErrNotFound   = errors.New("user not found")
	ErrEmailTaken = errors.New("email already in use")
)

// ValidationError — ошибка валидации с описанием по полям.
type ValidationError struct {
	Fields map[string]string
}

func (e *ValidationError) Error() string { return "validation failed" }

// APIError — ошибка с готовым HTTP-статусом.
type APIError struct {
	Status  int
	Code    string
	Message string
}

func (e *APIError) Error() string { return e.Message }

type errorBody struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields,omitempty"`
}

type errorResponse struct {
	Error errorBody `json:"error"`
}

// writeError — ЕДИНСТВЕННОЕ место, где ошибки превращаются в HTTP-ответ.
func writeError(w http.ResponseWriter, r *http.Request, err error) {
	var (
		ae *APIError
		ve *ValidationError
	)
	status, body := http.StatusInternalServerError, errorBody{
		Code: "internal_error", Message: "internal server error",
	}

	switch {
	case errors.As(err, &ae):
		status, body = ae.Status, errorBody{Code: ae.Code, Message: ae.Message}
	case errors.As(err, &ve):
		status, body = http.StatusUnprocessableEntity,
			errorBody{Code: "validation_error", Message: ve.Error(), Fields: ve.Fields}
	case errors.Is(err, ErrNotFound):
		status, body = http.StatusNotFound, errorBody{Code: "not_found", Message: err.Error()}
	case errors.Is(err, ErrEmailTaken):
		status, body = http.StatusConflict, errorBody{Code: "email_taken", Message: err.Error()}
	default:
		// Детали внутренней ошибки только в лог, клиенту — общее сообщение.
		log.Printf("ERROR %s %s: %v", r.Method, r.URL.Path, err)
	}

	writeJSON(w, status, errorResponse{Error: body})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if v != nil {
		_ = json.NewEncoder(w).Encode(v)
	}
}

func badRequest(code, msg string) *APIError {
	return &APIError{Status: http.StatusBadRequest, Code: code, Message: msg}
}
