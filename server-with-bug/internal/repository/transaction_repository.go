package repository

import (
	"context"
	"database/sql"
	"fmt"

	"bank-bug-server/internal/model"
)

type transactionRepository struct {
	db *sql.DB
}

// NewTransactionRepository creates a new transaction repository
func NewTransactionRepository(db *sql.DB) TransactionRepository {
	return &transactionRepository{db: db}
}

func (r *transactionRepository) Create(ctx context.Context, tx *sql.Tx, transaction *model.Transaction) error {
	// Convert Money (cents) to float64 for DECIMAL(10,2) storage
	_, err := tx.ExecContext(ctx,
		"INSERT INTO transactions (source_account_id, destination_account_id, amount, status) VALUES ($1, $2, $3, $4)",
		transaction.SourceAccountID, transaction.DestinationAccountID, transaction.Amount.ToFloat(), transaction.Status,
	)
	if err != nil {
		return fmt.Errorf("failed to create transaction: %w", err)
	}
	return nil
}
