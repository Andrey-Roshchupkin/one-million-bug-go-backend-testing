package repository

import (
	"context"
	"database/sql"

	"bank-bug-server-fixed/internal/model"
)

// UserRepository defines methods for user data access
type UserRepository interface {
	Create(ctx context.Context, username string) (int64, error)
	FindByID(ctx context.Context, userID int) (*model.User, error)
	FindAll(ctx context.Context) ([]model.User, error)
	Exists(ctx context.Context, username string) (bool, error)
}

// AccountRepository defines methods for account data access
type AccountRepository interface {
	Create(ctx context.Context, account *model.Account) (int64, error)
	CreateTx(ctx context.Context, tx *sql.Tx, account *model.Account) (int64, error)
	FindByID(ctx context.Context, accountID int) (*model.Account, error)
	FindByUserID(ctx context.Context, userID int) ([]model.Account, error)
	UpdateBalance(ctx context.Context, accountID int, amount model.Money) error
	UpdateBalanceTx(ctx context.Context, tx *sql.Tx, accountID int, amount model.Money) error
}

// CardRepository defines methods for card data access
type CardRepository interface {
	Create(ctx context.Context, card *model.Card) error
	CreateTx(ctx context.Context, tx *sql.Tx, card *model.Card) error
	FindByNumber(ctx context.Context, cardNumber string) (*model.Card, error)
	FindByAccountID(ctx context.Context, accountID int) ([]model.Card, error)
}

// TransactionRepository defines methods for transaction data access
type TransactionRepository interface {
	Create(ctx context.Context, tx *sql.Tx, transaction *model.Transaction) error
}

// Repository holds all repositories
type Repository struct {
	User        UserRepository
	Account     AccountRepository
	Card        CardRepository
	Transaction TransactionRepository
	DB          *sql.DB
}

// NewRepository creates a new repository instance
func NewRepository(db *sql.DB) *Repository {
	return &Repository{
		User:        NewUserRepository(db),
		Account:     NewAccountRepository(db),
		Card:        NewCardRepository(db),
		Transaction: NewTransactionRepository(db),
		DB:          db,
	}
}

// BeginTx starts a new transaction
func (r *Repository) BeginTx(ctx context.Context) (*sql.Tx, error) {
	return r.DB.BeginTx(ctx, nil)
}
