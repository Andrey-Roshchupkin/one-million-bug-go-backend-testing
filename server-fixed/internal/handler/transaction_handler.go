package handler

import (
	"net/http"

	"bank-bug-server-fixed/internal/model"
	"bank-bug-server-fixed/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type TransactionHandler struct {
	service service.TransactionService
	logger  *logrus.Logger
}

// NewTransactionHandler creates a new transaction handler
func NewTransactionHandler(transactionService service.TransactionService, logger *logrus.Logger) *TransactionHandler {
	return &TransactionHandler{
		service: transactionService,
		logger:  logger,
	}
}

// Transfer handles POST /api/transactions/transfer
// FIXED VERSION - No vulnerability
// @Summary Transfer funds between accounts
// @Description Transfers funds from one account to another. Fixed version that properly handles blocked accounts.
// @Tags transactions
// @Accept json
// @Produce json
// @Param transfer body model.TransferRequest true "Transfer data"
// @Success 200 {object} map[string]string "Transaction completed successfully"
// @Failure 400 {object} model.ErrorResponse "Invalid transfer details or insufficient funds"
// @Failure 404 {object} model.ErrorResponse "One or both cards not found"
// @Failure 500 {object} model.ErrorResponse "Transaction failed"
// @Router /transactions/transfer [post]
func (h *TransactionHandler) Transfer(c *gin.Context) {
	ctx, cancel := getContextWithTimeout(c)
	defer cancel()

	var req model.TransferRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: "Invalid transfer details"})
		return
	}

	err := h.service.Transfer(ctx, req)
	if err != nil {
		if err == model.ErrAccountBlocked {
			c.JSON(http.StatusBadRequest, model.ErrorResponse{
				Error: "Transaction failed: destination account is blocked. Funds have been returned to source account.",
			})
			return
		}
		handleError(c, err, h.logger)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Transaction completed successfully"})
}
