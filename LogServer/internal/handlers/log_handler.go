package handlers

import (
	"LogServer/internal/models"
	"LogServer/internal/storage"
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// LogHandler handles log-related HTTP requests
type LogHandler struct {
	storage storage.LogStorage
}

// NewLogHandler creates a new LogHandler instance
func NewLogHandler(logStorage storage.LogStorage) *LogHandler {
	return &LogHandler{
		storage: logStorage,
	}
}

// IngestLog handles POST /ingest endpoint
func (handler *LogHandler) IngestLog(ginContext *gin.Context) {
	var request models.IngestRequest

	// Bind and validate JSON request
	if err := ginContext.BindJSON(&request); err != nil {
		ginContext.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request body",
			"details": err.Error(),
		})
		return
	}

	// Convert request to log model
	log := request.ToLog()

	// Store log in database
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err := handler.storage.StoreLog(ctx, log)
	if err != nil {
		ginContext.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to store log",
			"details": err.Error(),
		})
		return
	}

	// Return success response
	ginContext.JSON(http.StatusCreated, gin.H{
		"message": "Log ingested successfully",
		"id":      log.ID.Hex(),
	})
}

// QueryLogs handles GET /logs endpoint
func (handler *LogHandler) QueryLogs(ginContext *gin.Context) {
	// Parse query filters
	filter := &models.LogQueryFilter{
		Service:  ginContext.Query("service"),
		Level:    ginContext.Query("level"),
		Username: ginContext.Query("username"),
	}

	// Handle is.blacklisted filter
	if blacklistedStr := ginContext.Query("is.blacklisted"); blacklistedStr != "" {
		blacklisted, err := strconv.ParseBool(blacklistedStr)
		if err != nil {
			ginContext.JSON(http.StatusBadRequest, gin.H{
				"error":   "Invalid is.blacklisted value",
				"details": "is.blacklisted must be true or false",
			})
			return
		}
		filter.IsBlacklisted = &blacklisted
	}

	// Parse query options
	queryOptions := &models.LogQueryOptions{
		Limit: 100, // Default limit
		Sort:  ginContext.Query("sort"),
	}

	// Parse limit parameter
	if limitStr := ginContext.Query("limit"); limitStr != "" {
		limit, err := strconv.ParseInt(limitStr, 10, 64)
		if err != nil || limit < 0 {
			ginContext.JSON(http.StatusBadRequest, gin.H{
				"error":   "Invalid limit value",
				"details": "limit must be a positive integer",
			})
			return
		}
		queryOptions.Limit = limit
	}

	// Parse skip parameter (for pagination)
	if skipStr := ginContext.Query("skip"); skipStr != "" {
		skip, err := strconv.ParseInt(skipStr, 10, 64)
		if err != nil || skip < 0 {
			ginContext.JSON(http.StatusBadRequest, gin.H{
				"error":   "Invalid skip value",
				"details": "skip must be a positive integer",
			})
			return
		}
		queryOptions.Skip = skip
	}

	// Query logs from storage
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	logs, err := handler.storage.QueryLogs(ctx, filter, queryOptions)
	if err != nil {
		ginContext.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to query logs",
			"details": err.Error(),
		})
		return
	}

	// Return logs
	ginContext.JSON(http.StatusOK, gin.H{
		"count": len(logs),
		"logs":  logs,
	})
}

// HealthCheck handles GET /health endpoint
func (handler *LogHandler) HealthCheck(ginContext *gin.Context) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	err := handler.storage.Ping(ctx)
	if err != nil {
		ginContext.JSON(http.StatusServiceUnavailable, gin.H{
			"status":  "unhealthy",
			"storage": "disconnected",
			"error":   err.Error(),
		})
		return
	}

	ginContext.JSON(http.StatusOK, gin.H{
		"status":  "healthy",
		"storage": "connected",
	})
}
