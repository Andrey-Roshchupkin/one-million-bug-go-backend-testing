package repository

import (
	"context"
	"database/sql"
	"fmt"

	"bank-bug-server/internal/model"
)

type accountRepository struct {
	db *sql.DB
}

// NewAccountRepository creates a new account repository
func NewAccountRepository(db *sql.DB) AccountRepository {
	return &accountRepository{db: db}
}

func (r *accountRepository) Create(ctx context.Context, account *model.Account) (int64, error) {
	var accountID int64
	// Convert Money (cents) to float64 for DECIMAL(10,2) storage
	err := r.db.QueryRowContext(ctx,
		"INSERT INTO accounts (user_id, account_type, balance, status) VALUES ($1, $2, $3, $4) RETURNING account_id",
		account.UserID, account.AccountType, account.Balance.ToFloat(), account.Status,
	).Scan(&accountID)
	if err != nil {
		return 0, fmt.Errorf("failed to create account: %w", err)
	}

	return accountID, nil
}

func (r *accountRepository) CreateTx(ctx context.Context, tx *sql.Tx, account *model.Account) (int64, error) {
	var accountID int64
	// Convert Money (cents) to float64 for DECIMAL(10,2) storage
	err := tx.QueryRowContext(ctx,
		"INSERT INTO accounts (user_id, account_type, balance, status) VALUES ($1, $2, $3, $4) RETURNING account_id",
		account.UserID, account.AccountType, account.Balance.ToFloat(), account.Status,
	).Scan(&accountID)
	if err != nil {
		return 0, fmt.Errorf("failed to create account: %w", err)
	}

	return accountID, nil
}

func (r *accountRepository) FindByID(ctx context.Context, accountID int) (*model.Account, error) {
	var account model.Account
	var balanceFloat float64 // Temporary variable for scanning
	err := r.db.QueryRowContext(ctx,
		"SELECT account_id, user_id, account_type, balance, status FROM accounts WHERE account_id = $1",
		accountID,
	).Scan(&account.AccountID, &account.UserID, &account.AccountType, &balanceFloat, &account.Status)
	if err == sql.ErrNoRows {
		return nil, model.ErrAccountNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get account: %w", err)
	}
	account.Balance = model.NewMoneyFromFloat(balanceFloat) // Convert to Money after scanning
	return &account, nil
}

func (r *accountRepository) FindByUserID(ctx context.Context, userID int) ([]model.Account, error) {
	rows, err := r.db.QueryContext(ctx,
		"SELECT account_id, user_id, account_type, balance, status FROM accounts WHERE user_id = $1",
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get accounts: %w", err)
	}
	defer rows.Close()

	var accounts []model.Account
	for rows.Next() {
		var account model.Account
		var balanceFloat float64 // Temporary variable for scanning
		if err := rows.Scan(&account.AccountID, &account.UserID, &account.AccountType, &balanceFloat, &account.Status); err != nil {
			continue
		}
		account.Balance = model.NewMoneyFromFloat(balanceFloat) // Convert to Money after scanning
		accounts = append(accounts, account)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating accounts: %w", err)
	}

	return accounts, nil
}

func (r *accountRepository) UpdateBalance(ctx context.Context, accountID int, amount model.Money) error {
	// Convert Money (cents) to float64 for DECIMAL(10,2) storage
	_, err := r.db.ExecContext(ctx,
		"UPDATE accounts SET balance = balance + $1 WHERE account_id = $2",
		amount.ToFloat(), accountID,
	)
	if err != nil {
		return fmt.Errorf("failed to update balance: %w", err)
	}
	return nil
}

func (r *accountRepository) UpdateBalanceTx(ctx context.Context, tx *sql.Tx, accountID int, amount model.Money) error {
	// Convert Money (cents) to float64 for DECIMAL(10,2) storage
	_, err := tx.ExecContext(ctx,
		"UPDATE accounts SET balance = balance + $1 WHERE account_id = $2",
		amount.ToFloat(), accountID,
	)
	if err != nil {
		return fmt.Errorf("failed to update balance: %w", err)
	}
	return nil
}
