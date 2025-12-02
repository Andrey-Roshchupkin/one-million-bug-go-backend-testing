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
func NewEnvironment(t *testing.T) *Environment {
	t.Helper()

	cfg := LoadTestConfig(t)

	// Create database connection (always uses testcontainers)
	db, err := NewDatabase(t, cfg)
	if err != nil {
		t.Fatalf("failed to create database: %v", err)
	}

	// Get database configuration for server
	dbHost, dbPort, dbUser, dbPassword, dbName, dbSSLMode := db.DBConfig()

	// Find a free port for the server (each test gets its own port to avoid conflicts)
	serverPort, err := findFreePort()
	if err != nil {
		db.Close()
		t.Fatalf("failed to find free port: %v", err)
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
	server, err := NewServer(t, serverCfg)
	if err != nil {
		db.Close()
		t.Fatalf("failed to start server: %v", err)
	}

	env := &Environment{
		Config:   cfg,
		Database: db,
		Server:   server,
		BaseURL:  serverCfg.BaseURL,
	}

	// Register cleanup
	t.Cleanup(func() {
		env.Cleanup(t)
	})

	return env
}

// Cleanup cleans up all resources
func (e *Environment) Cleanup(t *testing.T) {
	t.Helper()

	if e.Server != nil {
		if err := e.Server.Stop(); err != nil {
			t.Logf("failed to stop server: %v", err)
		}
	}

	if e.Database != nil {
		if err := e.Database.Close(); err != nil {
			t.Logf("failed to close database: %v", err)
		}
	}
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
