package parser

import (
	"encoding/json"
	"testing"
	"time"

	"CentralizedLoggingSystem/models"
)

func TestNewJSONLogParser(t *testing.T) {
	parser := NewJSONLogParser()
	if parser == nil {
		t.Fatal("NewJSONLogParser returned nil")
	}
}

func TestJSONLogParserParseValidMessage(t *testing.T) {
	parser := NewJSONLogParser()

	incomingMessage := models.IncomingLogMessage{
		Timestamp:       "2025-01-15T10:30:00Z",
		EventCategory:   "login.audit",
		EventSourceType: "sshd",
		Username:        "testuser",
		Hostname:        "server01",
		Severity:        "INFO",
		SourceIP:        "192.168.1.100",
		Message:         "User logged in",
	}

	jsonData, _ := json.Marshal(incomingMessage)
	rawLog := &models.RawLog{JSONData: jsonData}

	logEntry, err := parser.Parse(rawLog)
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}

	if logEntry.EventCategory != "login.audit" {
		t.Errorf("Expected EventCategory 'login.audit', got %q", logEntry.EventCategory)
	}
	if logEntry.EventSourceType != "sshd" {
		t.Errorf("Expected EventSourceType 'sshd', got %q", logEntry.EventSourceType)
	}
	if logEntry.Username != "testuser" {
		t.Errorf("Expected Username 'testuser', got %q", logEntry.Username)
	}
	if logEntry.Hostname != "server01" {
		t.Errorf("Expected Hostname 'server01', got %q", logEntry.Hostname)
	}
	if logEntry.Severity != "INFO" {
		t.Errorf("Expected Severity 'INFO', got %q", logEntry.Severity)
	}
	if logEntry.SourceIP != "192.168.1.100" {
		t.Errorf("Expected SourceIP '192.168.1.100', got %q", logEntry.SourceIP)
	}
	if logEntry.Message != "User logged in" {
		t.Errorf("Expected Message 'User logged in', got %q", logEntry.Message)
	}
}

func TestJSONLogParserParseNilRawLog(t *testing.T) {
	parser := NewJSONLogParser()

	_, err := parser.Parse(nil)
	if err == nil {
		t.Error("Expected error for nil raw log")
	}
}

func TestJSONLogParserParseEmptyJSONData(t *testing.T) {
	parser := NewJSONLogParser()

	rawLog := &models.RawLog{JSONData: []byte{}}

	_, err := parser.Parse(rawLog)
	if err == nil {
		t.Error("Expected error for empty JSON data")
	}
}

func TestJSONLogParserParseInvalidJSON(t *testing.T) {
	parser := NewJSONLogParser()

	rawLog := &models.RawLog{JSONData: []byte("not valid json")}

	_, err := parser.Parse(rawLog)
	if err == nil {
		t.Error("Expected error for invalid JSON")
	}
}

func TestJSONLogParserParseDefaultSeverity(t *testing.T) {
	parser := NewJSONLogParser()

	incomingMessage := models.IncomingLogMessage{
		Username: "testuser",
	}

	jsonData, _ := json.Marshal(incomingMessage)
	rawLog := &models.RawLog{JSONData: jsonData}

	logEntry, err := parser.Parse(rawLog)
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}

	if logEntry.Severity != "INFO" {
		t.Errorf("Expected default Severity 'INFO', got %q", logEntry.Severity)
	}
}

func TestJSONLogParserParseDefaultEventCategory(t *testing.T) {
	parser := NewJSONLogParser()

	incomingMessage := models.IncomingLogMessage{
		Username: "testuser",
	}

	jsonData, _ := json.Marshal(incomingMessage)
	rawLog := &models.RawLog{JSONData: jsonData}

	logEntry, err := parser.Parse(rawLog)
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}

	if logEntry.EventCategory != "unknown" {
		t.Errorf("Expected default EventCategory 'unknown', got %q", logEntry.EventCategory)
	}
}

func TestJSONLogParserParseDefaultEventSourceType(t *testing.T) {
	parser := NewJSONLogParser()

	incomingMessage := models.IncomingLogMessage{
		Username: "testuser",
	}

	jsonData, _ := json.Marshal(incomingMessage)
	rawLog := &models.RawLog{JSONData: jsonData}

	logEntry, err := parser.Parse(rawLog)
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}

	if logEntry.EventSourceType != "json" {
		t.Errorf("Expected default EventSourceType 'json', got %q", logEntry.EventSourceType)
	}
}

func TestJSONLogParserParseTimestampRFC3339(t *testing.T) {
	parser := NewJSONLogParser()

	incomingMessage := models.IncomingLogMessage{
		Timestamp: "2025-01-15T10:30:00Z",
		Username:  "testuser",
	}

	jsonData, _ := json.Marshal(incomingMessage)
	rawLog := &models.RawLog{JSONData: jsonData}

	logEntry, err := parser.Parse(rawLog)
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}

	expectedTime := time.Date(2025, 1, 15, 10, 30, 0, 0, time.UTC)
	if !logEntry.Timestamp.Equal(expectedTime) {
		t.Errorf("Expected timestamp %v, got %v", expectedTime, logEntry.Timestamp)
	}
}

func TestJSONLogParserParseTimestampRFC3339Nano(t *testing.T) {
	parser := NewJSONLogParser()

	incomingMessage := models.IncomingLogMessage{
		Timestamp: "2025-01-15T10:30:00.123456789Z",
		Username:  "testuser",
	}

	jsonData, _ := json.Marshal(incomingMessage)
	rawLog := &models.RawLog{JSONData: jsonData}

	logEntry, err := parser.Parse(rawLog)
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}

	if logEntry.Timestamp.IsZero() {
		t.Error("Expected non-zero timestamp")
	}
}

func TestJSONLogParserParseTimestampDateTime(t *testing.T) {
	parser := NewJSONLogParser()

	incomingMessage := models.IncomingLogMessage{
		Timestamp: "2025-01-15 10:30:00",
		Username:  "testuser",
	}

	jsonData, _ := json.Marshal(incomingMessage)
	rawLog := &models.RawLog{JSONData: jsonData}

	logEntry, err := parser.Parse(rawLog)
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}

	if logEntry.Timestamp.IsZero() {
		t.Error("Expected non-zero timestamp")
	}
}

func TestJSONLogParserParseTimestampSyslog(t *testing.T) {
	parser := NewJSONLogParser()

	incomingMessage := models.IncomingLogMessage{
		Timestamp: "Jan 15 10:30:00",
		Username:  "testuser",
	}

	jsonData, _ := json.Marshal(incomingMessage)
	rawLog := &models.RawLog{JSONData: jsonData}

	logEntry, err := parser.Parse(rawLog)
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}

	if logEntry.Timestamp.IsZero() {
		t.Error("Expected non-zero timestamp")
	}
}

func TestJSONLogParserParseTimestampSyslogPadded(t *testing.T) {
	parser := NewJSONLogParser()

	incomingMessage := models.IncomingLogMessage{
		Timestamp: "Jan  5 10:30:00",
		Username:  "testuser",
	}

	jsonData, _ := json.Marshal(incomingMessage)
	rawLog := &models.RawLog{JSONData: jsonData}

	logEntry, err := parser.Parse(rawLog)
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}

	if logEntry.Timestamp.IsZero() {
		t.Error("Expected non-zero timestamp")
	}
}

func TestJSONLogParserParseEmptyTimestamp(t *testing.T) {
	parser := NewJSONLogParser()

	incomingMessage := models.IncomingLogMessage{
		Timestamp: "",
		Username:  "testuser",
	}

	jsonData, _ := json.Marshal(incomingMessage)
	rawLog := &models.RawLog{JSONData: jsonData}

	logEntry, err := parser.Parse(rawLog)
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}

	timeDifference := time.Since(logEntry.Timestamp)
	if timeDifference > time.Second {
		t.Errorf("Expected timestamp to be within 1 second of now, got difference of %v", timeDifference)
	}
}

func TestJSONLogParserParseInvalidTimestamp(t *testing.T) {
	parser := NewJSONLogParser()

	incomingMessage := models.IncomingLogMessage{
		Timestamp: "not-a-valid-timestamp",
		Username:  "testuser",
	}

	jsonData, _ := json.Marshal(incomingMessage)
	rawLog := &models.RawLog{JSONData: jsonData}

	logEntry, err := parser.Parse(rawLog)
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}

	timeDifference := time.Since(logEntry.Timestamp)
	if timeDifference > time.Second {
		t.Errorf("Expected timestamp to be within 1 second of now for invalid timestamp, got difference of %v", timeDifference)
	}
}

func TestJSONLogParserParseAllFieldsEmpty(t *testing.T) {
	parser := NewJSONLogParser()

	incomingMessage := models.IncomingLogMessage{}

	jsonData, _ := json.Marshal(incomingMessage)
	rawLog := &models.RawLog{JSONData: jsonData}

	logEntry, err := parser.Parse(rawLog)
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}

	if logEntry.Severity != "INFO" {
		t.Errorf("Expected default Severity 'INFO', got %q", logEntry.Severity)
	}
	if logEntry.EventCategory != "unknown" {
		t.Errorf("Expected default EventCategory 'unknown', got %q", logEntry.EventCategory)
	}
	if logEntry.EventSourceType != "json" {
		t.Errorf("Expected default EventSourceType 'json', got %q", logEntry.EventSourceType)
	}
}
