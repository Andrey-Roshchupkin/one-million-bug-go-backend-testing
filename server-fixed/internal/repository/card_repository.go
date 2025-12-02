package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"bank-bug-server-fixed/internal/model"

	"github.com/lib/pq"
)

type cardRepository struct {
	db *sql.DB
}

// NewCardRepository creates a new card repository
func NewCardRepository(db *sql.DB) CardRepository {
	return &cardRepository{db: db}
}

func (r *cardRepository) Create(ctx context.Context, card *model.Card) error {
	_, err := r.db.ExecContext(ctx,
		"INSERT INTO cards (account_id, card_number, status) VALUES ($1, $2, $3)",
		card.AccountID, card.CardNumber, card.Status,
	)
	if err != nil {
		var pgErr *pq.Error
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return model.ErrCardExists
		}
		return fmt.Errorf("failed to create card: %w", err)
	}
	return nil
}

func (r *cardRepository) CreateTx(ctx context.Context, tx *sql.Tx, card *model.Card) error {
	_, err := tx.ExecContext(ctx,
		"INSERT INTO cards (account_id, card_number, status) VALUES ($1, $2, $3)",
		card.AccountID, card.CardNumber, card.Status,
	)
	if err != nil {
		var pgErr *pq.Error
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return model.ErrCardExists
		}
		return fmt.Errorf("failed to create card: %w", err)
	}
	return nil
}

func (r *cardRepository) FindByNumber(ctx context.Context, cardNumber string) (*model.Card, error) {
	var card model.Card
	err := r.db.QueryRowContext(ctx,
		"SELECT card_id, account_id, card_number, status FROM cards WHERE card_number = $1",
		cardNumber,
	).Scan(&card.CardID, &card.AccountID, &card.CardNumber, &card.Status)
	if err == sql.ErrNoRows {
		return nil, model.ErrCardNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get card: %w", err)
	}
	return &card, nil
}

func (r *cardRepository) FindByAccountID(ctx context.Context, accountID int) ([]model.Card, error) {
	rows, err := r.db.QueryContext(ctx,
		"SELECT card_id, account_id, card_number, status FROM cards WHERE account_id = $1",
		accountID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get cards: %w", err)
	}
	defer rows.Close()

	var cards []model.Card
	for rows.Next() {
		var card model.Card
		if err := rows.Scan(&card.CardID, &card.AccountID, &card.CardNumber, &card.Status); err != nil {
			continue
		}
		cards = append(cards, card)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating cards: %w", err)
	}

	return cards, nil
}
