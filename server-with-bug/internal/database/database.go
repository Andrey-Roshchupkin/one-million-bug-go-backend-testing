package database

import (
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"
)

type Database struct {
	db *sql.DB
}

// NewDatabase creates a new database connection
func NewDatabase(connString string) (*Database, error) {
	db, err := sql.Open("postgres", connString)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	database := &Database{db: db}
	if err := database.initialize(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to initialize database: %w", err)
	}

	return database, nil
}

// GetSchema returns the database schema SQL
// This is exported so tests can use the same schema as the server
func GetSchema() string {
	return `
		CREATE TABLE IF NOT EXISTS users (
			user_id SERIAL PRIMARY KEY,
			username VARCHAR(255) UNIQUE NOT NULL,
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
		);

		CREATE TABLE IF NOT EXISTS accounts (
			account_id SERIAL PRIMARY KEY,
			user_id INTEGER NOT NULL,
			account_type VARCHAR(50) NOT NULL CHECK(account_type IN ('debit', 'investment')),
			balance BIGINT NOT NULL DEFAULT 0,
			status VARCHAR(50) NOT NULL CHECK(status IN ('active', 'blocked')) DEFAULT 'active',
			FOREIGN KEY(user_id) REFERENCES users(user_id) ON DELETE CASCADE
		);

		CREATE TABLE IF NOT EXISTS cards (
			card_id SERIAL PRIMARY KEY,
			account_id INTEGER NOT NULL,
			card_number VARCHAR(255) UNIQUE NOT NULL,
			status VARCHAR(50) NOT NULL CHECK(status IN ('active', 'blocked')) DEFAULT 'active',
			FOREIGN KEY(account_id) REFERENCES accounts(account_id) ON DELETE CASCADE
		);

		CREATE TABLE IF NOT EXISTS transactions (
			transaction_id SERIAL PRIMARY KEY,
			source_account_id INTEGER NOT NULL,
			destination_account_id INTEGER NOT NULL,
			amount BIGINT NOT NULL,
			status VARCHAR(50) NOT NULL CHECK(status IN ('pending', 'completed', 'failed', 'returned')),
			timestamp TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY(source_account_id) REFERENCES accounts(account_id) ON DELETE CASCADE,
			FOREIGN KEY(destination_account_id) REFERENCES accounts(account_id) ON DELETE CASCADE
		);
	`
}

// initialize creates all necessary tables
func (d *Database) initialize() error {
	schema := GetSchema()

	if _, err := d.db.Exec(schema); err != nil {
		return fmt.Errorf("failed to create tables: %w", err)
	}

	return nil
}

// GetDB returns the underlying database connection
func (d *Database) GetDB() *sql.DB {
	return d.db
}

// Close closes the database connection
func (d *Database) Close() error {
	return d.db.Close()
}
