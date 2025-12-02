package service

import (
	"context"
	"fmt"

	"bank-bug-server-fixed/internal/model"
	"bank-bug-server-fixed/internal/repository"

	"github.com/sirupsen/logrus"
)

type TransactionService interface {
	Transfer(ctx context.Context, req model.TransferRequest) error
}

type transactionService struct {
	repo   *repository.Repository
	logger *logrus.Logger
}

// NewTransactionService creates a new transaction service
func NewTransactionService(repo *repository.Repository, logger *logrus.Logger) TransactionService {
	return &transactionService{
		repo:   repo,
		logger: logger,
	}
}

func (s *transactionService) Transfer(ctx context.Context, req model.TransferRequest) error {
	// Convert decimal string from API to Money (cents)
	amount, err := model.NewMoneyFromString(req.Amount, 2)
	if err != nil {
		return fmt.Errorf("invalid amount format: %w", err)
	}

	// Minimum amount is 1 cent (0.01 dollars)
	minAmount := model.NewMoney(0, 1)
	if amount.Compare(minAmount) < 0 {
		return model.ErrInvalidAmount
	}

	s.logger.WithFields(logrus.Fields{
		"source_card":      req.SourceCardNumber,
		"destination_card": req.DestinationCardNumber,
		"amount":           amount.ToDecimalString(2),
	}).Info("Initiating transfer")

	// Get source card and account
	sourceCard, err := s.repo.Card.FindByNumber(ctx, req.SourceCardNumber)
	if err != nil {
		if err == model.ErrCardNotFound {
			return fmt.Errorf("source card not found: %w", err)
		}
		s.logger.WithError(err).Error("Failed to get source card")
		return fmt.Errorf("failed to get source card: %w", err)
	}

	sourceAccount, err := s.repo.Account.FindByID(ctx, sourceCard.AccountID)
	if err != nil {
		s.logger.WithError(err).Error("Failed to get source account")
		return fmt.Errorf("failed to get source account: %w", err)
	}

	// Get destination card and account
	destCard, err := s.repo.Card.FindByNumber(ctx, req.DestinationCardNumber)
	if err != nil {
		if err == model.ErrCardNotFound {
			return fmt.Errorf("destination card not found: %w", err)
		}
		s.logger.WithError(err).Error("Failed to get destination card")
		return fmt.Errorf("failed to get destination card: %w", err)
	}

	destAccount, err := s.repo.Account.FindByID(ctx, destCard.AccountID)
	if err != nil {
		s.logger.WithError(err).Error("Failed to get destination account")
		return fmt.Errorf("failed to get destination account: %w", err)
	}

	// Validate accounts
	if sourceAccount.Status == "blocked" {
		s.logger.WithFields(logrus.Fields{
			"account_id": sourceAccount.AccountID,
		}).Warn("Source account is blocked")
		return model.ErrAccountBlocked
	}

	if sourceAccount.Balance.Compare(amount) < 0 {
		s.logger.WithFields(logrus.Fields{
			"account_id": sourceAccount.AccountID,
			"balance":    sourceAccount.Balance.ToDecimalString(2),
			"amount":     amount.ToDecimalString(2),
		}).Warn("Insufficient funds")
		return model.ErrInsufficientFunds
	}

	if sourceAccount.AccountID == destAccount.AccountID {
		return model.ErrSameAccount
	}

	// Start transaction
	tx, err := s.repo.BeginTx(ctx)
	if err != nil {
		s.logger.WithError(err).Error("Failed to begin transaction")
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Debit source account (subtract amount)
	negativeAmount := amount.Negate()
	s.logger.WithFields(logrus.Fields{
		"account_id": sourceAccount.AccountID,
		"amount":     amount.ToDecimalString(2),
	}).Info("Debiting source account")

	if err := s.repo.Account.UpdateBalanceTx(ctx, tx, sourceAccount.AccountID, negativeAmount); err != nil {
		s.logger.WithError(err).Error("Failed to debit source account")
		return fmt.Errorf("failed to debit source account: %w", err)
	}

	// Check if destination account is blocked
	if destAccount.Status == "blocked" {
		s.logger.WithFields(logrus.Fields{
			"account_id": destAccount.AccountID,
		}).Warn("Destination account is blocked, rolling back transaction")

		// Rollback transaction - no changes to database
		// Transaction will be rolled back by defer, but we return error explicitly
		return model.ErrAccountBlocked
	}

	// Credit destination account (add amount)
	s.logger.WithFields(logrus.Fields{
		"account_id": destAccount.AccountID,
		"amount":     amount.ToDecimalString(2),
	}).Info("Crediting destination account")

	if err := s.repo.Account.UpdateBalanceTx(ctx, tx, destAccount.AccountID, amount); err != nil {
		s.logger.WithError(err).Error("Failed to credit destination account")
		return fmt.Errorf("failed to credit destination account: %w", err)
	}

	// Record completed transaction
	transaction := &model.Transaction{
		SourceAccountID:      sourceAccount.AccountID,
		DestinationAccountID: destAccount.AccountID,
		Amount:               amount,
		Status:               "completed",
	}

	if err := s.repo.Transaction.Create(ctx, tx, transaction); err != nil {
		s.logger.WithError(err).Error("Failed to record transaction")
		return fmt.Errorf("failed to record transaction: %w", err)
	}

	if err := tx.Commit(); err != nil {
		s.logger.WithError(err).Error("Failed to commit transaction")
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	s.logger.WithFields(logrus.Fields{
		"source_account_id":      sourceAccount.AccountID,
		"destination_account_id": destAccount.AccountID,
		"amount":                 amount.ToDecimalString(2),
	}).Info("Transfer completed successfully")

	return nil
}
