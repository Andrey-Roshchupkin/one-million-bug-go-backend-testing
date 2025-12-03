package testinfra

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// Server wraps server process management for tests
type Server struct {
	cmd        *exec.Cmd
	baseURL    string
	serverType string
	ctx        context.Context
	cancel     context.CancelFunc
}

// NewServer starts a new server instance for testing
func NewServer(tb testing.TB, cfg Config) (*Server, error) {
	tb.Helper()

	ctx, cancel := context.WithCancel(context.Background())

	// Determine server path
	// In Docker container, servers are in /app/server-{type}/server
	// On host, servers are in ../server-{type}/server
	var serverPath string
	if _, err := os.Stat("/app/server-fixed/server"); err == nil {
		// Running in Docker container
		serverPath = fmt.Sprintf("/app/server-%s/server", cfg.ServerType)
	} else {
		// Running on host
		serverPath = filepath.Join("..", "..", fmt.Sprintf("server-%s", cfg.ServerType), "server")
	}
	absPath, err := filepath.Abs(serverPath)
	if err != nil {
		// If absolute path fails, try direct path
		absPath = serverPath
	}
	if err != nil {
		cancel()
		return nil, fmt.Errorf("failed to get absolute path: %w", err)
	}

	// Check if server binary exists
	if _, err := os.Stat(absPath); os.IsNotExist(err) {
		cancel()
		return nil, fmt.Errorf("server binary not found: %s", absPath)
	}

	// Create command
	cmd := exec.CommandContext(ctx, absPath)
	cmd.Env = os.Environ()
	cmd.Env = append(cmd.Env,
		fmt.Sprintf("DB_HOST=%s", cfg.DBHost),
		fmt.Sprintf("DB_PORT=%d", cfg.DBPort),
		fmt.Sprintf("DB_USER=%s", cfg.DBUser),
		fmt.Sprintf("DB_PASSWORD=%s", cfg.DBPassword),
		fmt.Sprintf("DB_NAME=%s", cfg.DBName),
		fmt.Sprintf("DB_SSLMODE=%s", cfg.DBSSLMode),
	)
	// Set server port if specified (use free port found by NewEnvironment)
	if cfg.ServerPort > 0 {
		cmd.Env = append(cmd.Env, fmt.Sprintf("PORT=:%d", cfg.ServerPort))
	}

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Start(); err != nil {
		cancel()
		return nil, fmt.Errorf("failed to start server: %w", err)
	}

	server := &Server{
		cmd:        cmd,
		baseURL:    cfg.BaseURL,
		serverType: cfg.ServerType,
		ctx:        ctx,
		cancel:     cancel,
	}

	// Wait for server to be ready
	if err := server.waitForReady(tb); err != nil {
		server.Stop()
		return nil, fmt.Errorf("server failed to become ready: %w", err)
	}

	return server, nil
}

// waitForReady waits for the server to respond to health checks
func (s *Server) waitForReady(tb testing.TB) error {
	tb.Helper()

	logger := GetTestLogger(tb)
	logger.Debug().Str("health_url", fmt.Sprintf("%s/api/health", s.baseURL)).Msg("Waiting for server to be ready")

	client := &http.Client{
		Timeout: 1 * time.Second,
	}

	healthURL := fmt.Sprintf("%s/api/health", s.baseURL)

	maxAttempts := 30
	for i := 0; i < maxAttempts; i++ {
		resp, err := client.Get(healthURL)
		if err == nil && resp.StatusCode == http.StatusOK {
			resp.Body.Close()
			logger.Info().Int("attempt", i+1).Msg("Server is ready")
			return nil
		}
		if resp != nil {
			resp.Body.Close()
		}
		if i%5 == 0 && i > 0 {
			logger.Debug().Int("attempt", i+1).Int("max_attempts", maxAttempts).Msg("Still waiting for server")
		}
		time.Sleep(100 * time.Millisecond)
	}

	logger.Error().Int("attempts", maxAttempts).Msg("Server did not become ready")
	return fmt.Errorf("server did not become ready after %d attempts", maxAttempts)
}

// BaseURL returns the server base URL
func (s *Server) BaseURL() string {
	return s.baseURL
}

// Stop stops the server process
func (s *Server) Stop() error {
	if s.cancel != nil {
		s.cancel()
	}

	if s.cmd != nil && s.cmd.Process != nil {
		// Try graceful shutdown first
		if err := s.cmd.Process.Signal(os.Interrupt); err != nil {
			// If interrupt fails, try kill
			_ = s.cmd.Process.Kill()
		}

		// Wait for process to exit
		_ = s.cmd.Wait()
	}

	return nil
}
