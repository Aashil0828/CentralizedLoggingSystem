package main

import (
	"LogServer/internal/config"
	"LogServer/internal/handlers"
	"LogServer/internal/storage"
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	configuration, err := config.LoadConfiguration()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Initialize MongoDB storage
	mongoStorage, err := storage.NewMongoDBStorage(&configuration.Database)
	if err != nil {
		log.Fatalf("Failed to initialize MongoDB storage: %v", err)
	}

	// Ensure storage is closed on exit
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := mongoStorage.Close(ctx); err != nil {
			log.Printf("Error closing storage: %v", err)
		}
	}()

	// Initialize handlers
	logHandler := handlers.NewLogHandler(mongoStorage)

	// Setup Gin router
	router := setupRouter(logHandler)

	// Create HTTP server
	server := &http.Server{
		Addr:         configuration.GetServerAddress(),
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in a goroutine
	go func() {
		fmt.Printf("Starting Log Server on %s\n", configuration.GetServerAddress())
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	fmt.Println("\nShutting down server...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	fmt.Println("Server stopped gracefully")
}

// setupRouter configures the Gin router with all routes and middleware
func setupRouter(logHandler *handlers.LogHandler) *gin.Engine {
	// Set Gin mode based on environment
	if os.Getenv("GIN_MODE") == "" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()

	// Middleware
	router.Use(gin.Logger())
	router.Use(gin.Recovery())
	router.Use(corsMiddleware())

	// Health check endpoint
	router.GET("/health", logHandler.HealthCheck)

	// API routes
	apiRoutes := router.Group("/api/v1")
	{
		// Log ingestion endpoint
		apiRoutes.POST("/ingest", logHandler.IngestLog)

		// Log query endpoint
		apiRoutes.GET("/logs", logHandler.QueryLogs)
	}

	// Root endpoint
	router.GET("/", func(ginContext *gin.Context) {
		ginContext.JSON(http.StatusOK, gin.H{
			"service": "Log Server",
			"version": "1.0.0",
			"endpoints": gin.H{
				"health":      "GET /health",
				"ingest":      "POST /api/v1/ingest",
				"query_logs":  "GET /api/v1/logs",
			},
		})
	})

	return router
}

// corsMiddleware adds CORS headers to responses
func corsMiddleware() gin.HandlerFunc {
	return func(ginContext *gin.Context) {
		ginContext.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		ginContext.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		ginContext.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		ginContext.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if ginContext.Request.Method == "OPTIONS" {
			ginContext.AbortWithStatus(http.StatusNoContent)
			return
		}

		ginContext.Next()
	}
}

