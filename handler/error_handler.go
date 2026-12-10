package handler

import (
	"errors"
	"net/http"

	"iam/apperrors"

	"github.com/labstack/echo/v5"
)

type ErrorResponse struct {
	Error string `json:"error"`
}

func EchoErrorHandler(c *echo.Context, err error) {
	if resp, uErr := echo.UnwrapResponse(c.Response()); uErr == nil {
		if resp.Committed {
			return
		}
	}

	status := http.StatusInternalServerError
	message := "internal server error"
	var httpErr *echo.HTTPError

	switch {
	case errors.As(err, &httpErr):
		status = httpErr.Code
		if status < http.StatusInternalServerError {
			message = httpErr.Message
		} else {
			c.Logger().Error("request failed", "error", err)
		}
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
		c.Logger().Error("request failed", "error", err)
	default:
		c.Logger().Error("unhandled request error", "error", err)
	}

	if writeErr := c.JSON(status, ErrorResponse{Error: message}); writeErr != nil {
		c.Logger().Error("failed to write error response", "error", writeErr)
	}
}
