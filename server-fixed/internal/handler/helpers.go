package handler

import (
	"context"
	"errors"
	"net/http"
	"time"

	"bank-bug-server-fixed/internal/model"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

// getContextWithTimeout creates a context with timeout
func getContextWithTimeout(c *gin.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(c.Request.Context(), 10*time.Second)
}

// handleError handles errors and returns appropriate HTTP response
// Uses errors.Is() to check wrapped errors
func handleError(c *gin.Context, err error, logger *logrus.Logger) {
	logger.WithError(err).Error("Handler error")

	// Check for wrapped errors using errors.Is()
	if errors.Is(err, model.ErrUserNotFound) || errors.Is(err, model.ErrAccountNotFound) || errors.Is(err, model.ErrCardNotFound) {
		c.JSON(http.StatusNotFound, model.ErrorResponse{Error: err.Error()})
		return
	}
	if errors.Is(err, model.ErrUserExists) || errors.Is(err, model.ErrCardExists) {
		c.JSON(http.StatusConflict, model.ErrorResponse{Error: err.Error()})
		return
	}
	if errors.Is(err, model.ErrInvalidInput) || errors.Is(err, model.ErrInvalidUsername) || errors.Is(err, model.ErrInvalidAmount) || errors.Is(err, model.ErrInvalidAccountType) {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: err.Error()})
		return
	}
	if errors.Is(err, model.ErrAccountBlocked) || errors.Is(err, model.ErrInsufficientFunds) || errors.Is(err, model.ErrSameAccount) {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: err.Error()})
		return
	}

	// Default to 500 for unknown errors
	c.JSON(http.StatusInternalServerError, model.ErrorResponse{
		Error:   "Internal server error",
		Details: err.Error(),
	})
}
