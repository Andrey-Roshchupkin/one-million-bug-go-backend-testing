package handler

import (
	"net/http"

	"bank-bug-server/internal/model"
	"bank-bug-server/internal/service"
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
// THIS VERSION CONTAINS A DELIBERATE BUG
// @Summary Transfer funds between accounts
// @Description Transfers funds from one account to another. This version contains a vulnerability where blocked accounts still receive funds.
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
		// Check if it's the bug case - funds were incorrectly credited
		if err.Error() != "" && contains(err.Error(), "incorrectly credited") {
			c.JSON(http.StatusOK, gin.H{
				"message": "Transaction failed, but funds were returned to source account and incorrectly credited to destination.",
			})
			return
		}
		handleError(c, err, h.logger)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Transaction completed successfully"})
}

