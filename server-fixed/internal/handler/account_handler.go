package handler

import (
	"net/http"
	"strconv"

	"bank-bug-server-fixed/internal/model"
	"bank-bug-server-fixed/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type AccountHandler struct {
	service service.AccountService
	logger  *logrus.Logger
}

// NewAccountHandler creates a new account handler
func NewAccountHandler(accountService service.AccountService, logger *logrus.Logger) *AccountHandler {
	return &AccountHandler{
		service: accountService,
		logger:  logger,
	}
}

// CreateAccount handles POST /api/accounts
// @Summary Create a new account and card
// @Description Creates a new account for a user with an associated card
// @Tags accounts
// @Accept json
// @Produce json
// @Param account body model.CreateAccountRequest true "Account data"
// @Success 201 {object} model.CreateAccountResponse "Account and card created successfully"
// @Failure 400 {object} model.ErrorResponse "Invalid input"
// @Failure 404 {object} model.ErrorResponse "User not found"
// @Failure 409 {object} model.ErrorResponse "Card number already exists"
// @Failure 500 {object} model.ErrorResponse "Failed to create account/card"
// @Router /accounts [post]
func (h *AccountHandler) CreateAccount(c *gin.Context) {
	ctx, cancel := getContextWithTimeout(c)
	defer cancel()

	var req model.CreateAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: "userId, accountType, and cardNumber are required"})
		return
	}

	resp, err := h.service.CreateAccount(ctx, req)
	if err != nil {
		handleError(c, err, h.logger)
		return
	}

	c.JSON(http.StatusCreated, resp)
}

// GetAccountByID handles GET /api/accounts/:accountId
// @Summary Get account by ID
// @Description Retrieves detailed information about a specific account
// @Tags accounts
// @Produce json
// @Param accountId path int true "Account ID"
// @Success 200 {object} model.AccountWithCards "Account details with cards"
// @Failure 404 {object} model.ErrorResponse "Account not found"
// @Failure 500 {object} model.ErrorResponse "Failed to get account"
// @Router /accounts/{accountId} [get]
func (h *AccountHandler) GetAccountByID(c *gin.Context) {
	ctx, cancel := getContextWithTimeout(c)
	defer cancel()

	accountIDStr := c.Param("accountId")
	accountID, err := strconv.Atoi(accountIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: "Invalid account ID"})
		return
	}

	account, err := h.service.GetAccountByID(ctx, accountID)
	if err != nil {
		handleError(c, err, h.logger)
		return
	}

	c.JSON(http.StatusOK, account)
}

// GetAccountByCardNumber handles GET /api/accounts/card/:cardNumber
// @Summary Get account by card number
// @Description Retrieves account information using a card number
// @Tags accounts
// @Produce json
// @Param cardNumber path string true "Card number"
// @Success 200 {object} model.AccountWithCards "Account details with cards"
// @Failure 404 {object} model.ErrorResponse "Card not found"
// @Failure 500 {object} model.ErrorResponse "Failed to get account by card"
// @Router /accounts/card/{cardNumber} [get]
func (h *AccountHandler) GetAccountByCardNumber(c *gin.Context) {
	ctx, cancel := getContextWithTimeout(c)
	defer cancel()

	cardNumber := c.Param("cardNumber")

	account, err := h.service.GetAccountByCardNumber(ctx, cardNumber)
	if err != nil {
		handleError(c, err, h.logger)
		return
	}

	c.JSON(http.StatusOK, account)
}
