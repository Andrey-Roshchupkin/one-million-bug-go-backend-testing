package handler

import (
	"context"
	"net/http"
	"strings"
	"time"

	"bank-bug-server/internal/model"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

// getContextWithTimeout creates a context with timeout
func getContextWithTimeout(c *gin.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(c.Request.Context(), 10*time.Second)
}

// contains checks if string contains substring
func contains(s, substr string) bool {
	return strings.Contains(s, substr)
}

// handleError handles errors and returns appropriate HTTP response
func handleError(c *gin.Context, err error, logger *logrus.Logger) {
	logger.WithError(err).Error("Handler error")

	switch err {
	case model.ErrUserNotFound, model.ErrAccountNotFound, model.ErrCardNotFound:
		c.JSON(http.StatusNotFound, model.ErrorResponse{Error: err.Error()})
	case model.ErrUserExists, model.ErrCardExists:
		c.JSON(http.StatusConflict, model.ErrorResponse{Error: err.Error()})
	case model.ErrInvalidInput, model.ErrInvalidUsername, model.ErrInvalidAmount, model.ErrInvalidAccountType:
		c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: err.Error()})
	case model.ErrAccountBlocked, model.ErrInsufficientFunds, model.ErrSameAccount:
		c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, model.ErrorResponse{
			Error:   "Internal server error",
			Details: err.Error(),
		})
	}
}
