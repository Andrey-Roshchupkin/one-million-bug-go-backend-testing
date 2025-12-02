package service

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"bank-bug-server-fixed/internal/model"
	"bank-bug-server-fixed/internal/repository"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

type TestDataService interface {
	GenerateTestData(ctx context.Context, req model.GenerateTestDataRequest) error
}

type testDataService struct {
	repo   *repository.Repository
	logger *logrus.Logger
}

// NewTestDataService creates a new test data service
func NewTestDataService(repo *repository.Repository, logger *logrus.Logger) TestDataService {
	return &testDataService{
		repo:   repo,
		logger: logger,
	}
}

func (s *testDataService) GenerateTestData(ctx context.Context, req model.GenerateTestDataRequest) error {
	numberOfUsers := req.NumberOfUsers
	if numberOfUsers == 0 {
		numberOfUsers = 5
	}
	accountsPerUser := req.AccountsPerUser
	if accountsPerUser == 0 {
		accountsPerUser = 2
	}
	// Parse balance min/max from decimal strings
	balanceMinMoney, err := model.NewMoneyFromString(req.BalanceMin, 2)
	if err != nil || balanceMinMoney.IsZero() {
		balanceMinMoney = model.NewMoney(10, 0) // Default: 10.00
	}
	balanceMaxMoney, err := model.NewMoneyFromString(req.BalanceMax, 2)
	if err != nil || balanceMaxMoney.IsZero() {
		balanceMaxMoney = model.NewMoney(100, 0) // Default: 100.00
	}

	// Convert to int64 for random generation
	balanceMinCents := int64(balanceMinMoney)
	balanceMaxCents := int64(balanceMaxMoney)

	s.logger.WithFields(logrus.Fields{
		"number_of_users":   numberOfUsers,
		"accounts_per_user": accountsPerUser,
	}).Info("Generating test data")

	rand.Seed(time.Now().UnixNano())

	for i := 0; i < numberOfUsers; i++ {
		username := "user_" + uuid.New().String()[:8]

		userID, err := s.repo.User.Create(ctx, username)
		if err != nil {
			s.logger.WithError(err).Error("Failed to create user")
			return fmt.Errorf("failed to create user: %w", err)
		}

		s.logger.WithFields(logrus.Fields{
			"user_id":  userID,
			"username": username,
		}).Debug("Created user")

		for j := 0; j < accountsPerUser; j++ {
			accountType := "debit"
			if j%2 == 1 {
				accountType = "investment"
			}

			// Generate random balance in cents (integer)
			balanceRange := balanceMaxCents - balanceMinCents
			if balanceRange < 0 {
				balanceRange = 0
			}
			randomCents := balanceMinCents + rand.Int63n(balanceRange+1)
			initialBalance := model.Money(randomCents)

			accountStatus := "active"
			if i == 0 && j == 1 {
				accountStatus = "blocked"
			}

			account := &model.Account{
				UserID:      int(userID),
				AccountType: accountType,
				Balance:     initialBalance,
				Status:      accountStatus,
			}

			accountID, err := s.repo.Account.Create(ctx, account)
			if err != nil {
				s.logger.WithError(err).Error("Failed to create account")
				return fmt.Errorf("failed to create account: %w", err)
			}

			cardNumber := fmt.Sprintf("%016d", rand.Int63n(10000000000000000))

			card := &model.Card{
				AccountID:  int(accountID),
				CardNumber: cardNumber,
				Status:     accountStatus,
			}

			if err := s.repo.Card.Create(ctx, card); err != nil {
				s.logger.WithError(err).Error("Failed to create card")
				return fmt.Errorf("failed to create card: %w", err)
			}

			s.logger.WithFields(logrus.Fields{
				"account_id":   accountID,
				"account_type": accountType,
				"balance":      initialBalance.ToDecimalString(2),
				"status":       accountStatus,
				"card_number":  cardNumber,
			}).Debug("Created account and card")
		}
	}

	s.logger.Info("Test data generation completed successfully")
	return nil
}
