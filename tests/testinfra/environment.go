package testinfra

import (
	"fmt"
	"net"
	"testing"
)

// Environment holds all test infrastructure components
type Environment struct {
	Config   Config
	Database *Database
	Server   *Server
	BaseURL  string
}

// NewEnvironment creates a complete test environment
// Always uses testcontainers for database isolation and starts server automatically
func NewEnvironment(tb testing.TB) *Environment {
	tb.Helper()

	// Initialize structured logging for this test
	logger := InitTestLogger(tb)
	logger.Info().Msg("Initializing test environment")

	cfg := LoadTestConfig(tb)

	// Create database connection (always uses testcontainers)
	logger.Debug().Msg("Creating database connection")
	db, err := NewDatabase(tb, cfg)
	if err != nil {
		logger.Error().Err(err).Msg("Failed to create database")
		tb.Fatalf("failed to create database: %v", err)
	}
	logger.Info().Msg("Database connection established")

	// Get database configuration for server
	dbHost, dbPort, dbUser, dbPassword, dbName, dbSSLMode := db.DBConfig()

	// Find a free port for the server (each test gets its own port to avoid conflicts)
	serverPort, err := findFreePort()
	if err != nil {
		db.Close()
		tb.Fatalf("failed to find free port: %v", err)
	}
	baseURL := fmt.Sprintf("http://localhost:%d", serverPort)

	// Create server configuration with testcontainers database parameters
	serverCfg := Config{
		ServerType: cfg.ServerType,
		BaseURL:    baseURL,
		ServerPort: serverPort,
		DBHost:     dbHost,
		DBPort:     dbPort,
		DBUser:     dbUser,
		DBPassword: dbPassword,
		DBName:     dbName,
		DBSSLMode:  dbSSLMode,
	}

	// Start server with testcontainers database
	logger.Debug().Str("base_url", baseURL).Msg("Starting server")
	server, err := NewServer(tb, serverCfg)
	if err != nil {
		logger.Error().Err(err).Msg("Failed to start server")
		db.Close()
		tb.Fatalf("failed to start server: %v", err)
	}
	logger.Info().Str("base_url", baseURL).Msg("Server started successfully")

	env := &Environment{
		Config:   cfg,
		Database: db,
		Server:   server,
		BaseURL:  serverCfg.BaseURL,
	}

	// Register cleanup (only works with *testing.T, not *testing.B)
	if t, ok := tb.(interface{ Cleanup(func()) }); ok {
		t.Cleanup(func() {
			env.Cleanup(tb)
		})
	}

	return env
}

// Cleanup cleans up all resources
func (e *Environment) Cleanup(tb testing.TB) {
	tb.Helper()

	logger := GetTestLogger(tb)
	logger.Debug().Msg("Cleaning up test environment")

	if e.Server != nil {
		if err := e.Server.Stop(); err != nil {
			logger.Warn().Err(err).Msg("Failed to stop server")
			tb.Logf("failed to stop server: %v", err)
		} else {
			logger.Debug().Msg("Server stopped")
		}
	}

	if e.Database != nil {
		if err := e.Database.Close(); err != nil {
			logger.Warn().Err(err).Msg("Failed to close database")
			tb.Logf("failed to close database: %v", err)
		} else {
			logger.Debug().Msg("Database connection closed")
		}
	}

	logger.Info().Msg("Test environment cleanup completed")
}

// findFreePort finds a free TCP port for the server
func findFreePort() (int, error) {
	// Listen on port 0 to get a free port assigned by the OS
	listener, err := net.Listen("tcp", ":0")
	if err != nil {
		return 0, fmt.Errorf("failed to listen on port 0: %w", err)
	}
	defer listener.Close()

	addr := listener.Addr().(*net.TCPAddr)
	return addr.Port, nil
}
