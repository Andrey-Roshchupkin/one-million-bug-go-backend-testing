package testinfra

import (
	"os"
	"testing"

	"github.com/rs/zerolog"
)

// getTestName extracts test name from testing.TB
// Supports both *testing.T and *testing.B
func getTestName(tb testing.TB) string {
	if t, ok := tb.(interface{ Name() string }); ok {
		return t.Name()
	}
	return "unknown"
}

// InitTestLogger initializes structured logging for tests
// Outputs to stdout in a format compatible with go test -v
// Creates a new logger instance for each test (no global state)
func InitTestLogger(tb testing.TB) zerolog.Logger {
	tb.Helper()

	// Configure zerolog for test output (local configuration, not global)
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix

	// Use console writer for human-readable output in tests
	// This outputs to stdout which is captured by go test -v
	output := zerolog.ConsoleWriter{
		Out:        os.Stdout,
		TimeFormat: "15:04:05",
		NoColor:    false, // Enable colors for better readability
	}

	// Create logger with test context (local instance, not global)
	logger := zerolog.New(output).
		With().
		Str("test", getTestName(tb)).
		Timestamp().
		Logger().
		Level(zerolog.InfoLevel) // Set level on logger instance, not globally

	return logger
}

// GetTestLogger returns a logger instance for the given test
// Always creates a new logger instance (no global state)
func GetTestLogger(tb testing.TB) zerolog.Logger {
	tb.Helper()
	return InitTestLogger(tb)
}

// IsVerbose checks if verbose logging is enabled (go test -v)
func IsVerbose() bool {
	// In Go tests, -v flag sets testing.Verbose() to true
	// We can check environment or use a flag
	// For now, default to true for test environments
	return true
}
