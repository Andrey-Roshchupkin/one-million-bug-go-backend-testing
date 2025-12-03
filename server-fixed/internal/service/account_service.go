package service

import (
	"context"
	"fmt"

	"bank-bug-server-fixed/internal/model"
	"bank-bug-server-fixed/internal/repository"

	"github.com/sirupsen/logrus"
)

type AccountService interface {
	CreateAccount(ctx context.Context, req model.CreateAccountRequest) (*model.CreateAccountResponse, error)
	GetAccountByID(ctx context.Context, accountID int) (*model.AccountWithCards, error)
	GetAccountByCardNumber(ctx context.Context, cardNumber string) (*model.AccountWithCards, error)
}

type accountService struct {
	repo   *repository.Repository
	logger *logrus.Logger
}

// NewAccountService creates a new account service
func NewAccountService(repo *repository.Repository, logger *logrus.Logger) AccountService {
	return &accountService{
		repo:   repo,
		logger: logger,
	}
}

func (s *accountService) CreateAccount(ctx context.Context, req model.CreateAccountRequest) (*model.CreateAccountResponse, error) {
	// Validate user exists
	_, err := s.repo.User.FindByID(ctx, req.UserID)
	if err != nil {
		if err == model.ErrUserNotFound {
			return nil, err
		}
		s.logger.WithError(err).Error("Failed to validate user")
		return nil, fmt.Errorf("failed to validate user: %w", err)
	}

	// Validate account type
	if req.AccountType != "debit" && req.AccountType != "investment" {
		return nil, model.ErrInvalidAccountType
	}

	// Validate status
	status := req.Status
	if status == "" {
		status = "active"
	} else if status != "active" && status != "blocked" {
		return nil, model.ErrInvalidInput
	}

	s.logger.WithFields(logrus.Fields{
		"user_id":      req.UserID,
		"account_type": req.AccountType,
	}).Info("Creating account")

	// Use transaction to ensure atomicity
	tx, err := s.repo.BeginTx(ctx)
	if err != nil {
		s.logger.WithError(err).Error("Failed to begin transaction")
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Convert decimal string from API to Money (cents)
	initialBalance, err := model.NewMoneyFromString(req.InitialBalance, 2)
	if err != nil {
		return nil, fmt.Errorf("invalid initialBalance format: %w", err)
	}

	account := &model.Account{
		UserID:      req.UserID,
		AccountType: req.AccountType,
		Balance:     initialBalance,
		Status:      status,
	}

	accountID, err := s.repo.Account.CreateTx(ctx, tx, account)
	if err != nil {
		s.logger.WithError(err).Error("Failed to create account")
		return nil, fmt.Errorf("failed to create account: %w", err)
	}

	card := &model.Card{
		AccountID:  int(accountID),
		CardNumber: req.CardNumber,
		Status:     status,
	}

	if err := s.repo.Card.CreateTx(ctx, tx, card); err != nil {
		s.logger.WithError(err).Error("Failed to create card")
		return nil, err // Return error directly (could be ErrCardExists)
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		s.logger.WithError(err).Error("Failed to commit transaction")
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	s.logger.WithFields(logrus.Fields{
		"account_id":  accountID,
		"card_number": req.CardNumber,
	}).Info("Account and card created successfully")

	return &model.CreateAccountResponse{
		Message:    "Account and card created successfully",
		AccountID:  accountID,
		CardNumber: req.CardNumber,
	}, nil
}

func (s *accountService) GetAccountByID(ctx context.Context, accountID int) (*model.AccountWithCards, error) {
	s.logger.WithFields(logrus.Fields{
		"account_id": accountID,
	}).Debug("Getting account by ID")

	account, err := s.repo.Account.FindByID(ctx, accountID)
	if err != nil {
		if err == model.ErrAccountNotFound {
			return nil, err
		}
		s.logger.WithError(err).Error("Failed to get account")
		return nil, fmt.Errorf("failed to get account: %w", err)
	}

	cards, err := s.repo.Card.FindByAccountID(ctx, accountID)
	if err != nil {
		s.logger.WithError(err).Error("Failed to get account cards")
		return nil, fmt.Errorf("failed to get account cards: %w", err)
	}

	return &model.AccountWithCards{
		Account: *account,
		Cards:   cards,
	}, nil
}

func (s *accountService) GetAccountByCardNumber(ctx context.Context, cardNumber string) (*model.AccountWithCards, error) {
	s.logger.WithFields(logrus.Fields{
		"card_number": cardNumber,
	}).Debug("Getting account by card number")

	card, err := s.repo.Card.FindByNumber(ctx, cardNumber)
	if err != nil {
		if err == model.ErrCardNotFound {
			return nil, err
		}
		s.logger.WithError(err).Error("Failed to get card")
		return nil, fmt.Errorf("failed to get card: %w", err)
	}

	account, err := s.repo.Account.FindByID(ctx, card.AccountID)
	if err != nil {
		s.logger.WithError(err).Error("Failed to get account")
		return nil, fmt.Errorf("failed to get account: %w", err)
	}

	cards, err := s.repo.Card.FindByAccountID(ctx, card.AccountID)
	if err != nil {
		s.logger.WithError(err).Error("Failed to get account cards")
		return nil, fmt.Errorf("failed to get account cards: %w", err)
	}

	return &model.AccountWithCards{
		Account: *account,
		Cards:   cards,
	}, nil
}
