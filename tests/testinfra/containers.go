package testinfra

import (
	"context"
	"database/sql"
	"fmt"
	"testing"
	"time"

	_ "github.com/lib/pq"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

// PostgreSQLContainer wraps a testcontainers PostgreSQL container
type PostgreSQLContainer struct {
	container *postgres.PostgresContainer
	connStr   string
	host      string
	port      string
}

// StartPostgreSQLContainer starts a PostgreSQL container using testcontainers
func StartPostgreSQLContainer(ctx context.Context, tb testing.TB) (*PostgreSQLContainer, error) {
	tb.Helper()

	pgContainer, err := postgres.RunContainer(ctx,
		testcontainers.WithImage("postgres:15-alpine"),
		postgres.WithDatabase("bank_bug"),
		postgres.WithUsername("postgres"),
		postgres.WithPassword("postgres"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(30*time.Second),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to start PostgreSQL container: %w", err)
	}

	// Get connection string
	connStr, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		_ = pgContainer.Terminate(ctx)
		return nil, fmt.Errorf("failed to get connection string: %w", err)
	}

	// Get host and port for server configuration
	host, err := pgContainer.Host(ctx)
	if err != nil {
		_ = pgContainer.Terminate(ctx)
		return nil, fmt.Errorf("failed to get host: %w", err)
	}

	mappedPort, err := pgContainer.MappedPort(ctx, "5432")
	if err != nil {
		_ = pgContainer.Terminate(ctx)
		return nil, fmt.Errorf("failed to get mapped port: %w", err)
	}

	// Verify schema sync before initializing
	if err := VerifySchemaSync(); err != nil {
		_ = pgContainer.Terminate(ctx)
		return nil, fmt.Errorf("schema verification failed: %w", err)
	}

	// Initialize database schema
	if err := initializeSchema(connStr); err != nil {
		_ = pgContainer.Terminate(ctx)
		return nil, fmt.Errorf("failed to initialize schema: %w", err)
	}

	return &PostgreSQLContainer{
		container: pgContainer,
		connStr:   connStr,
		host:      host,
		port:      mappedPort.Port(),
	}, nil
}

// testDatabaseSchema is the database schema used in tests
// IMPORTANT: This schema MUST match the schema in server-fixed/internal/database/database.go:GetSchema()
// When the server schema changes, this schema must be updated accordingly.
// The VerifySchemaSync() function will catch any mismatches before tests run.
const testDatabaseSchema = `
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

// initializeSchema creates all necessary tables in the database
func initializeSchema(connStr string) error {
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}
	defer db.Close()

	if _, err := db.Exec(testDatabaseSchema); err != nil {
		return fmt.Errorf("failed to create tables: %w", err)
	}

	return nil
}

// ConnectionString returns the PostgreSQL connection string
func (c *PostgreSQLContainer) ConnectionString() string {
	return c.connStr
}

// Host returns the database host
func (c *PostgreSQLContainer) Host() string {
	return c.host
}

// Port returns the database port
func (c *PostgreSQLContainer) Port() string {
	return c.port
}

// Terminate stops and removes the container
func (c *PostgreSQLContainer) Terminate(ctx context.Context) error {
	if c.container != nil {
		return c.container.Terminate(ctx)
	}
	return nil
}
