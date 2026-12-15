package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"iam/apperrors"
)

type ErrorResponse struct {
	Error string `json:"error"`
}

func WriteError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	message := "internal server error"

	switch {
	case errors.Is(err, apperrors.ErrInvalidInput):
		status = http.StatusBadRequest
		message = err.Error()
	case errors.Is(err, apperrors.ErrTenantNotFound):
		status = http.StatusNotFound
		message = err.Error()
	case errors.Is(err, apperrors.ErrTenantAlreadyExists):
		status = http.StatusConflict
		message = err.Error()
	case errors.Is(err, apperrors.ErrDBExecution),
		errors.Is(err, apperrors.ErrDBConnection),
		errors.Is(err, apperrors.ErrParseTime):
		log.Println("request failed", "error", err)
	default:
		log.Println("unhandled request error", "error", err)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(ErrorResponse{
		Error: message,
	})
}

func WriteJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(body)
}
