package handler

import (
	"errors"
	"log"
	"net/http"

	"iam/apperrors"

	"github.com/gin-gonic/gin"
)

type ErrorResponse struct {
	Error string `json:"error"`
}

func WriteError(c *gin.Context, err error) {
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

	c.JSON(status, ErrorResponse{Error: message})
}
