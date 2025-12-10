package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Log represents a log entry in the system
type Log struct {
	ID            primitive.ObjectID     `json:"id" bson:"_id,omitempty"`
	Timestamp     time.Time              `json:"timestamp" bson:"timestamp"`
	Service       string                 `json:"service" bson:"service"`
	Level         string                 `json:"level" bson:"level"`
	Username      string                 `json:"username" bson:"username"`
	Message       string                 `json:"message" bson:"message"`
	IsBlacklisted bool                   `json:"is_blacklisted" bson:"is_blacklisted"`
	Metadata      map[string]interface{} `json:"metadata,omitempty" bson:"metadata,omitempty"`
}

// IngestRequest represents the request body for log ingestion
type IngestRequest struct {
	Service       string                 `json:"service"`
	Level         string                 `json:"level"`
	Username      string                 `json:"username"`
	Message       string                 `json:"message"`
	IsBlacklisted bool                   `json:"is_blacklisted"`
	Metadata      map[string]interface{} `json:"metadata,omitempty"`
}

// ToLog converts IngestRequest to Log model
func (request *IngestRequest) ToLog() *Log {
	return &Log{
		Timestamp:     time.Now(),
		Service:       request.Service,
		Level:         request.Level,
		Username:      request.Username,
		Message:       request.Message,
		IsBlacklisted: request.IsBlacklisted,
		Metadata:      request.Metadata,
	}
}

// LogQueryFilter represents filters for querying logs
type LogQueryFilter struct {
	Service       string
	Level         string
	Username      string
	IsBlacklisted *bool
}

// LogQueryOptions represents options for querying logs
type LogQueryOptions struct {
	Limit int64
	Sort  string
	Skip  int64
}
