package handler

import (
	"bank-bug-server-fixed/internal/model"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type HealthHandler struct {
	logger    *logrus.Logger
	startTime time.Time
}

// NewHealthHandler creates a new health handler
func NewHealthHandler(logger *logrus.Logger) *HealthHandler {
	return &HealthHandler{
		logger:    logger,
		startTime: time.Now(),
	}
}

// SetStartTime sets the server start time
func (h *HealthHandler) SetStartTime(t time.Time) {
	h.startTime = t
}

// Health handles GET /api/health
// @Summary Health check
// @Description Returns the health status of the application
// @Tags health
// @Produce json
// @Success 200 {object} model.HealthResponse "Application is healthy"
// @Router /health [get]
func (h *HealthHandler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, model.HealthResponse{
		Status:    "ok",
		Timestamp: time.Now().Format(time.RFC3339),
		Uptime:    int(time.Since(h.startTime).Seconds()),
	})
}
