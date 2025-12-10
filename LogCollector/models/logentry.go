package models

import (
	"encoding/json"
	"time"
)

// LogEntry represents a parsed and enriched log entry
type LogEntry struct {
	Timestamp       time.Time `json:"timestamp"`
	EventCategory   string    `json:"event.category"`
	EventSourceType string    `json:"event.source.type"`
	Username        string    `json:"username"`
	Hostname        string    `json:"hostname"`
	Severity        string    `json:"severity"`
	Message         string    `json:"message"`
	IsBlacklisted   bool      `json:"is.blacklisted"`
	SourceIP        string    `json:"source.ip,omitempty"`
	Service         string    `json:"service,omitempty"`
	Type            string    `json:"level,omitempty"`
}

// RawLog represents an incoming raw log message in JSON format
type RawLog struct {
	JSONData []byte
}

// IncomingLogMessage represents the JSON structure of incoming log messages
type IncomingLogMessage struct {
	Timestamp       string `json:"timestamp"`
	EventCategory   string `json:"event.category"`
	EventSourceType string `json:"event.source.type"`
	Username        string `json:"username"`
	Hostname        string `json:"hostname"`
	Severity        string `json:"severity"`
	SourceIP        string `json:"source.ip"`
	Message         string `json:"message"`
	Service         string `json:"service"`
	Type            string `json:"level"`
}

// ToJSON serializes the LogEntry to JSON bytes
func (l *LogEntry) ToJSON() ([]byte, error) {
	return json.Marshal(l)
}

// NewLogEntry creates a new LogEntry with default values
func NewLogEntry() *LogEntry {
	return &LogEntry{
		Timestamp:     time.Now().UTC(),
		IsBlacklisted: false,
	}
}
