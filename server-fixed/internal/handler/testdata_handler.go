package handler

import (
	"net/http"

	"bank-bug-server-fixed/internal/model"
	"bank-bug-server-fixed/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type TestDataHandler struct {
	service service.TestDataService
	logger  *logrus.Logger
}

// NewTestDataHandler creates a new test data handler
func NewTestDataHandler(testDataService service.TestDataService, logger *logrus.Logger) *TestDataHandler {
	return &TestDataHandler{
		service: testDataService,
		logger:  logger,
	}
}

// GenerateTestData handles POST /api/generate-test-data
// @Summary Generate test data
// @Description Generates sample users, accounts, and cards for testing purposes
// @Tags test-data
// @Accept json
// @Produce json
// @Param data body model.GenerateTestDataRequest false "Test data parameters"
// @Success 200 {object} model.GenerateTestDataResponse "Test data generated successfully"
// @Failure 500 {object} model.ErrorResponse "Failed to generate test data"
// @Router /generate-test-data [post]
func (h *TestDataHandler) GenerateTestData(c *gin.Context) {
	ctx, cancel := getContextWithTimeout(c)
	defer cancel()

	var req model.GenerateTestDataRequest
	if c.Request.ContentLength > 0 {
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: "Invalid request"})
			return
		}
	}

	err := h.service.GenerateTestData(ctx, req)
	if err != nil {
		handleError(c, err, h.logger)
		return
	}

	numberOfUsers := req.NumberOfUsers
	if numberOfUsers == 0 {
		numberOfUsers = 5
	}
	accountsPerUser := req.AccountsPerUser
	if accountsPerUser == 0 {
		accountsPerUser = 2
	}

	c.JSON(http.StatusOK, model.GenerateTestDataResponse{
		Message: "Test data generated successfully",
	})
}
