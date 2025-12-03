package testinfra

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"testing"

	_ "github.com/lib/pq"
)

// Database wraps database connection for tests
type Database struct {
	db        *sql.DB
	container *PostgreSQLContainer
}

// NewDatabase creates a new database connection for testing
// Always uses testcontainers for isolation
func NewDatabase(tb testing.TB, cfg Config) (*Database, error) {
	tb.Helper()

	ctx := context.Background()
	pgContainer, err := StartPostgreSQLContainer(ctx, tb)
	if err != nil {
		return nil, fmt.Errorf("failed to start PostgreSQL container: %w", err)
	}

	connStr := pgContainer.ConnectionString()

	// Register cleanup (only works with *testing.T, not *testing.B)
	if t, ok := tb.(interface{ Cleanup(func()) }); ok {
		t.Cleanup(func() {
			logger := GetTestLogger(tb)
			cleanupCtx := context.Background()
			if err := pgContainer.Terminate(cleanupCtx); err != nil {
				logger.Warn().Err(err).Msg("Failed to terminate PostgreSQL container")
				tb.Logf("failed to terminate PostgreSQL container: %v", err)
			} else {
				logger.Debug().Msg("PostgreSQL container terminated")
			}
		})
	}

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		_ = pgContainer.Terminate(context.Background())
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		db.Close()
		_ = pgContainer.Terminate(context.Background())
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return &Database{
		db:        db,
		container: pgContainer,
	}, nil
}

// DB returns the underlying *sql.DB connection
func (d *Database) DB() *sql.DB {
	return d.db
}

// Close closes the database connection and terminates container if used
func (d *Database) Close() error {
	var err error
	if d.db != nil {
		err = d.db.Close()
	}
	// Container cleanup is handled by t.Cleanup, but we can close connection here
	return err
}

// DBConfig returns database configuration for server connection
func (d *Database) DBConfig() (host string, port int, user string, password string, dbName string, sslMode string) {
	portInt, _ := strconv.Atoi(d.container.Port())
	return d.container.Host(), portInt, "postgres", "postgres", "bank_bug", "disable"
}

// WithTx executes a function within a transaction that is rolled back
func (d *Database) WithTx(tb testing.TB, fn func(tx *sql.Tx)) {
	tb.Helper()

	tx, err := d.db.Begin()
	if err != nil {
		tb.Fatalf("failed to begin transaction: %v", err)
	}

	defer func() {
		if err := tx.Rollback(); err != nil {
			logger := GetTestLogger(tb)
			logger.Warn().Err(err).Msg("Failed to rollback transaction")
			tb.Logf("failed to rollback transaction: %v", err)
		}
	}()

	fn(tx)
}
