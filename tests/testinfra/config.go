package testinfra

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/joho/godotenv"
)

// Config holds test infrastructure configuration
type Config struct {
	ServerType string
	BaseURL    string
	ServerPort int // Port for the server (0 means use default)
	// Database configuration is provided by testcontainers
	DBHost     string
	DBPort     int
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string
}

// LoadTestConfig loads configuration from environment variables
// First tries to load .env file, then falls back to environment variables
func LoadTestConfig(tb testing.TB) Config {
	tb.Helper()

	// Try to load .env file (ignore errors if file doesn't exist)
	// Look for .env in tests directory or parent directory
	envPaths := []string{
		".env",
		"../.env",
		"../../.env",
		"/app/tests/.env",
		"/app/.env",
	}

	for _, envPath := range envPaths {
		if err := godotenv.Load(envPath); err == nil {
			// Successfully loaded .env file
			break
		}
		// Try to resolve absolute path
		if absPath, err := filepath.Abs(envPath); err == nil {
			if err := godotenv.Load(absPath); err == nil {
				break
			}
		}
	}

	serverType := getEnv("SERVER_TYPE", "fixed")

	return Config{
		ServerType: serverType,
		BaseURL:    "http://localhost:3000", // Default, will be overridden with free port
		ServerPort: 0,                       // 0 means not set, will be set by NewEnvironment
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
