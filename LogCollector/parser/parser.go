package parser

import (
	"encoding/json"
	"fmt"
	"time"

	"CentralizedLoggingSystem/models"
)

// Parser defines the interface for log parsing
type Parser interface {
	Parse(rawLogMessage *models.RawLog) (*models.LogEntry, error)
}

// JSONLogParser implements Parser for JSON format messages
type JSONLogParser struct{}

// NewJSONLogParser creates a new JSONLogParser instance
func NewJSONLogParser() *JSONLogParser {
	return &JSONLogParser{}
}

// Parse parses a raw JSON log message into a LogEntry
func (jsonParser *JSONLogParser) Parse(rawLogMessage *models.RawLog) (*models.LogEntry, error) {
	if rawLogMessage == nil || len(rawLogMessage.JSONData) == 0 {
		return nil, fmt.Errorf("empty or nil raw log message")
	}

	// Unmarshal the incoming JSON message
	var incomingMessage models.IncomingLogMessage
	if unmarshalError := json.Unmarshal(rawLogMessage.JSONData, &incomingMessage); unmarshalError != nil {
		return nil, fmt.Errorf("failed to unmarshal JSON log message: %w", unmarshalError)
	}

	// Create the log entry
	logEntry := models.NewLogEntry()

	// Parse timestamp if provided, otherwise use current time
	if incomingMessage.Timestamp != "" {
		parsedTimestamp, timestampError := parseTimestamp(incomingMessage.Timestamp)
		if timestampError == nil {
			logEntry.Timestamp = parsedTimestamp
		}
	}

	fmt.Println(incomingMessage.Message)

	// Map fields from incoming message to log entry
	logEntry.EventCategory = incomingMessage.EventCategory
	logEntry.EventSourceType = incomingMessage.EventSourceType
	logEntry.Username = incomingMessage.Username
	logEntry.Hostname = incomingMessage.Hostname
	logEntry.Severity = incomingMessage.Severity
	logEntry.SourceIP = incomingMessage.SourceIP
	logEntry.Message = incomingMessage.Message
	logEntry.Service = incomingMessage.Service
	logEntry.Type = incomingMessage.Type

	// Set defaults for empty fields
	if logEntry.Severity == "" {
		logEntry.Severity = "INFO"
	}
	if logEntry.EventCategory == "" {
		logEntry.EventCategory = "unknown"
	}
	if logEntry.EventSourceType == "" {
		logEntry.EventSourceType = "json"
	}

	return logEntry, nil
}

// parseTimestamp attempts to parse various timestamp formats
func parseTimestamp(timestampString string) (time.Time, error) {
	timestampFormats := []string{
		time.RFC3339,
		time.RFC3339Nano,
		"2006-01-02T15:04:05Z",
		"2006-01-02 15:04:05",
		"Jan 2 15:04:05",
		"Jan  2 15:04:05",
	}

	for _, format := range timestampFormats {
		if parsedTime, parseError := time.Parse(format, timestampString); parseError == nil {
			// If year is missing, use current year
			if parsedTime.Year() == 0 {
				parsedTime = parsedTime.AddDate(time.Now().Year(), 0, 0)
			}
			return parsedTime.UTC(), nil
		}
	}

	// Return current time if parsing fails
	return time.Now().UTC(), nil
}
