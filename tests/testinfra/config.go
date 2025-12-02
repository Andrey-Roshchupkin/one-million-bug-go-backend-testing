package testinfra

import (
	"os"
	"strconv"
	"testing"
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
func LoadTestConfig(t *testing.T) Config {
	t.Helper()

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

func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}
