package service

import (
	"bank-bug-server-fixed/internal/repository"
	"github.com/sirupsen/logrus"
)

// Service holds all services
type Service struct {
	User        UserService
	Account     AccountService
	Transaction TransactionService
	TestData    TestDataService
}

// NewService creates a new service instance
func NewService(repo *repository.Repository, logger *logrus.Logger) *Service {
	return &Service{
		User:        NewUserService(repo, logger),
		Account:     NewAccountService(repo, logger),
		Transaction: NewTransactionService(repo, logger),
		TestData:    NewTestDataService(repo, logger),
	}
}

