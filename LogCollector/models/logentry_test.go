package models

import (
	"encoding/json"
	"testing"
	"time"
)

func TestNewLogEntry(t *testing.T) {
	logEntry := NewLogEntry()

	if logEntry == nil {
		t.Fatal("NewLogEntry returned nil")
	}

	if logEntry.IsBlacklisted != false {
		t.Errorf("Expected IsBlacklisted to be false, got %v", logEntry.IsBlacklisted)
	}

	timeDifference := time.Since(logEntry.Timestamp)
	if timeDifference > time.Second {
		t.Errorf("Expected Timestamp to be within 1 second of now, got difference of %v", timeDifference)
	}
}

func TestLogEntryToJSONFullEntry(t *testing.T) {
	logEntry := &LogEntry{
		Timestamp:       time.Date(2025, 1, 15, 10, 30, 0, 0, time.UTC),
		EventCategory:   "login.audit",
		EventSourceType: "sshd",
		Username:        "testuser",
		Hostname:        "server01",
		Severity:        "INFO",
		Message:         "User logged in",
		IsBlacklisted:   false,
		SourceIP:        "192.168.1.100",
	}

	jsonData, err := logEntry.ToJSON()
	if err != nil {
		t.Fatalf("ToJSON returned error: %v", err)
	}

	if len(jsonData) == 0 {
		t.Fatal("ToJSON returned empty data")
	}

	var unmarshaled map[string]interface{}
	if err := json.Unmarshal(jsonData, &unmarshaled); err != nil {
		t.Fatalf("ToJSON produced invalid JSON: %v", err)
	}
}

func TestLogEntryToJSONMinimalEntry(t *testing.T) {
	logEntry := &LogEntry{
		Timestamp: time.Date(2025, 1, 15, 10, 30, 0, 0, time.UTC),
	}

	jsonData, err := logEntry.ToJSON()
	if err != nil {
		t.Fatalf("ToJSON returned error: %v", err)
	}

	if len(jsonData) == 0 {
		t.Fatal("ToJSON returned empty data")
	}
}

func TestLogEntryToJSONBlacklistedEntry(t *testing.T) {
	logEntry := &LogEntry{
		Timestamp:     time.Date(2025, 1, 15, 10, 30, 0, 0, time.UTC),
		Username:      "admin",
		IsBlacklisted: true,
	}

	jsonData, err := logEntry.ToJSON()
	if err != nil {
		t.Fatalf("ToJSON returned error: %v", err)
	}

	var unmarshaled map[string]interface{}
	if err := json.Unmarshal(jsonData, &unmarshaled); err != nil {
		t.Fatalf("ToJSON produced invalid JSON: %v", err)
	}

	if unmarshaled["is.blacklisted"] != true {
		t.Error("Expected is.blacklisted to be true")
	}
}

func TestLogEntryToJSONFieldMapping(t *testing.T) {
	logEntry := &LogEntry{
		Timestamp:       time.Date(2025, 1, 15, 10, 30, 0, 0, time.UTC),
		EventCategory:   "login.audit",
		EventSourceType: "sshd",
		Username:        "testuser",
		Hostname:        "server01",
		Severity:        "INFO",
		Message:         "User logged in",
		IsBlacklisted:   true,
		SourceIP:        "192.168.1.100",
	}

	jsonData, err := logEntry.ToJSON()
	if err != nil {
		t.Fatalf("ToJSON returned error: %v", err)
	}

	var unmarshaled map[string]interface{}
	if err := json.Unmarshal(jsonData, &unmarshaled); err != nil {
		t.Fatalf("Failed to unmarshal JSON: %v", err)
	}

	expectedFields := []string{
		"timestamp",
		"event.category",
		"event.source.type",
		"username",
		"hostname",
		"severity",
		"raw.message",
		"is.blacklisted",
		"source.ip",
	}

	for _, field := range expectedFields {
		if _, exists := unmarshaled[field]; !exists {
			t.Errorf("Expected field %q not found in JSON output", field)
		}
	}
}

func TestLogEntryToJSONOmitEmptySourceIP(t *testing.T) {
	logEntry := &LogEntry{
		Timestamp: time.Date(2025, 1, 15, 10, 30, 0, 0, time.UTC),
		SourceIP:  "",
	}

	jsonData, err := logEntry.ToJSON()
	if err != nil {
		t.Fatalf("ToJSON returned error: %v", err)
	}

	var unmarshaled map[string]interface{}
	if err := json.Unmarshal(jsonData, &unmarshaled); err != nil {
		t.Fatalf("Failed to unmarshal JSON: %v", err)
	}

	if _, exists := unmarshaled["source.ip"]; exists {
		t.Error("Expected source.ip to be omitted when empty")
	}
}

func TestRawLogJSONData(t *testing.T) {
	testData := []byte(`{"message": "test"}`)
	rawLog := &RawLog{
		JSONData: testData,
	}

	if string(rawLog.JSONData) != string(testData) {
		t.Errorf("Expected JSONData to be %s, got %s", testData, rawLog.JSONData)
	}
}

func TestIncomingLogMessageUnmarshal(t *testing.T) {
	jsonData := `{
		"timestamp": "2025-01-15T10:30:00Z",
		"event.category": "login.audit",
		"event.source.type": "sshd",
		"username": "testuser",
		"hostname": "server01",
		"severity": "INFO",
		"source.ip": "192.168.1.100",
		"message": "User logged in"
	}`

	var incomingMessage IncomingLogMessage
	if err := json.Unmarshal([]byte(jsonData), &incomingMessage); err != nil {
		t.Fatalf("Failed to unmarshal IncomingLogMessage: %v", err)
	}

	if incomingMessage.Timestamp != "2025-01-15T10:30:00Z" {
		t.Errorf("Expected Timestamp '2025-01-15T10:30:00Z', got %q", incomingMessage.Timestamp)
	}
	if incomingMessage.EventCategory != "login.audit" {
		t.Errorf("Expected EventCategory 'login.audit', got %q", incomingMessage.EventCategory)
	}
	if incomingMessage.EventSourceType != "sshd" {
		t.Errorf("Expected EventSourceType 'sshd', got %q", incomingMessage.EventSourceType)
	}
	if incomingMessage.Username != "testuser" {
		t.Errorf("Expected Username 'testuser', got %q", incomingMessage.Username)
	}
	if incomingMessage.Hostname != "server01" {
		t.Errorf("Expected Hostname 'server01', got %q", incomingMessage.Hostname)
	}
	if incomingMessage.Severity != "INFO" {
		t.Errorf("Expected Severity 'INFO', got %q", incomingMessage.Severity)
	}
	if incomingMessage.SourceIP != "192.168.1.100" {
		t.Errorf("Expected SourceIP '192.168.1.100', got %q", incomingMessage.SourceIP)
	}
	if incomingMessage.Message != "User logged in" {
		t.Errorf("Expected Message 'User logged in', got %q", incomingMessage.Message)
	}
}

func TestIncomingLogMessageEmptyFields(t *testing.T) {
	jsonData := `{}`

	var incomingMessage IncomingLogMessage
	if err := json.Unmarshal([]byte(jsonData), &incomingMessage); err != nil {
		t.Fatalf("Failed to unmarshal empty IncomingLogMessage: %v", err)
	}

	if incomingMessage.Timestamp != "" {
		t.Errorf("Expected empty Timestamp, got %q", incomingMessage.Timestamp)
	}
	if incomingMessage.Username != "" {
		t.Errorf("Expected empty Username, got %q", incomingMessage.Username)
	}
}
