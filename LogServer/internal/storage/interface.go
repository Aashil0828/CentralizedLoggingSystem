package storage

import (
	"LogServer/internal/models"
	"context"
)

// LogStorage defines the interface for log storage operations
type LogStorage interface {
	// StoreLog stores a single log entry
	StoreLog(ctx context.Context, log *models.Log) error

	// QueryLogs retrieves logs based on filters and options
	QueryLogs(ctx context.Context, filter *models.LogQueryFilter, options *models.LogQueryOptions) ([]*models.Log, error)

	// Close closes the storage connection
	Close(ctx context.Context) error

	// Ping checks if the storage is accessible
	Ping(ctx context.Context) error
}

