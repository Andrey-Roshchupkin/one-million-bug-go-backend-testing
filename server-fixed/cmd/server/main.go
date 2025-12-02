package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "bank-bug-server-fixed/docs"
	"bank-bug-server-fixed/config"
	"bank-bug-server-fixed/internal/database"
	"bank-bug-server-fixed/internal/handler"
	"bank-bug-server-fixed/internal/middleware"
	"bank-bug-server-fixed/internal/repository"
	"bank-bug-server-fixed/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title Bank Vulnerability Model API
// @version 1.0.0
// @description API for simulating a bank transaction bug to demonstrate a logical vulnerability.
// @host localhost:3000
// @BasePath /api
func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		logrus.Fatalf("Failed to load configuration: %v", err)
	}

	// Setup logger
	logger := logrus.New()
	logger.SetFormatter(&logrus.JSONFormatter{})
	logger.SetLevel(logrus.InfoLevel)

	// Initialize database
	db, err := database.NewDatabase(cfg.Database.ConnectionString())
	if err != nil {
		logger.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// Set database connection pool settings
	db.GetDB().SetMaxOpenConns(cfg.Database.MaxOpenConns)
	db.GetDB().SetMaxIdleConns(cfg.Database.MaxIdleConns)

	// Generate test data if needed
	if cfg.App.GenerateTestData {
		logger.Info("Generating test data...")
		// Test data generation will be handled via API endpoint
	}

	// Initialize repository
	repo := repository.NewRepository(db.GetDB())

	// Initialize service
	svc := service.NewService(repo, logger)

	// Initialize handlers
	handlers := handler.NewHandler(svc, logger)

	// Setup router
	router := setupRouter(handlers, logger, cfg)

	// Create HTTP server
	srv := &http.Server{
		Addr:         cfg.Server.Port,
		Handler:      router,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}

	// Start server in goroutine
	go func() {
		logger.WithFields(logrus.Fields{
			"port": cfg.Server.Port,
		}).Info("Starting server")

		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatalf("Failed to start server: %v", err)
		}
	}()

	logger.Info("Server is running")
	logger.Infof("Swagger docs available at http://localhost%s/swagger/index.html", cfg.Server.Port)

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logrus.Fatalf("Server forced to shutdown: %v", err)
	}

	logger.Info("Server exited")
}

func setupRouter(handlers *handler.Handler, logger *logrus.Logger, cfg *config.Config) *gin.Engine {
	router := gin.New()

	// Middleware
	router.Use(middleware.LoggingMiddleware(logger))
	router.Use(middleware.RecoveryMiddleware(logger))

	// Register routes
	handlers.RegisterRoutes(router)

	// Swagger documentation
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	return router
}
