package handler

import (
	"bank-bug-server-fixed/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

// Handler holds all handlers
type Handler struct {
	userHandler        *UserHandler
	accountHandler     *AccountHandler
	transactionHandler *TransactionHandler
	testDataHandler    *TestDataHandler
	healthHandler      *HealthHandler
}

// NewHandler creates a new handler instance
func NewHandler(service *service.Service, logger *logrus.Logger) *Handler {
	return &Handler{
		userHandler:        NewUserHandler(service.User, logger),
		accountHandler:     NewAccountHandler(service.Account, logger),
		transactionHandler: NewTransactionHandler(service.Transaction, logger),
		testDataHandler:    NewTestDataHandler(service.TestData, logger),
		healthHandler:      NewHealthHandler(logger),
	}
}

// RegisterRoutes registers all routes
func (h *Handler) RegisterRoutes(router *gin.Engine) {
	api := router.Group("/api")
	{
		// Health
		api.GET("/health", h.healthHandler.Health)

		// Users
		api.POST("/users", h.userHandler.CreateUser)
		api.GET("/users", h.userHandler.GetUsers)
		api.GET("/users/:userId", h.userHandler.GetUserByID)

		// Accounts
		api.POST("/accounts", h.accountHandler.CreateAccount)
		api.GET("/accounts/:accountId", h.accountHandler.GetAccountByID)
		api.GET("/accounts/card/:cardNumber", h.accountHandler.GetAccountByCardNumber)

		// Transactions
		api.POST("/transactions/transfer", h.transactionHandler.Transfer)

		// Test data
		api.POST("/generate-test-data", h.testDataHandler.GenerateTestData)
	}
}

