package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

// CustomHTTPErrorHandler handles Echo errors and returns consistent JSON responses.
func CustomHTTPErrorHandler(err error, c echo.Context) {
	if c.Response().Committed {
		return
	}

	he, ok := err.(*echo.HTTPError)
	if ok {
		msg := "unknown error"
		if m, isStr := he.Message.(string); isStr {
			msg = m
		}
		_ = c.JSON(he.Code, ErrorResponse{
			Code:    "HTTP_ERROR",
			Message: msg,
		})
		return
	}

	_ = c.JSON(http.StatusInternalServerError, ErrorResponse{
		Code:    "INTERNAL_ERROR",
		Message: err.Error(),
	})
}
