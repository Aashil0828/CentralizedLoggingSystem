package models

import (
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

func TestIngestRequest_ToLog(t *testing.T) {
	tests := []struct {
		name    string
		request *IngestRequest
	}{
		{
			name: "Complete request with all fields",
			request: &IngestRequest{
				Service:       "linux_login",
				Level:         "info",
				Username:      "root",
				Message:       "SSH login successful",
				IsBlacklisted: false,
				Metadata: map[string]interface{}{
					"ip":   "192.168.1.100",
					"port": 22,
				},
			},
		},
		{
			name: "Request without metadata",
			request: &IngestRequest{
				Service:       "windows_logout",
				Level:         "warn",
				Username:      "admin",
				Message:       "User logged out",
				IsBlacklisted: true,
			},
		},
		{
			name: "Request with empty username",
			request: &IngestRequest{
				Service:       "system_event",
				Level:         "error",
				Username:      "",
				Message:       "System error occurred",
				IsBlacklisted: false,
			},
		},
		{
			name: "Request with blacklisted flag true",
			request: &IngestRequest{
				Service:       "linux_login",
				Level:         "error",
				Username:      "hacker",
				Message:       "Failed login attempt",
				IsBlacklisted: true,
				Metadata: map[string]interface{}{
					"attempts": 5,
				},
			},
		},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			beforeTime := time.Now()
			log := testCase.request.ToLog()
			afterTime := time.Now()

			// Verify all fields are correctly mapped
			if log.Service != testCase.request.Service {
				t.Errorf("Service mismatch: got %v, want %v", log.Service, testCase.request.Service)
			}

			if log.Level != testCase.request.Level {
				t.Errorf("Level mismatch: got %v, want %v", log.Level, testCase.request.Level)
			}

			if log.Username != testCase.request.Username {
				t.Errorf("Username mismatch: got %v, want %v", log.Username, testCase.request.Username)
			}

			if log.Message != testCase.request.Message {
				t.Errorf("Message mismatch: got %v, want %v", log.Message, testCase.request.Message)
			}

			if log.IsBlacklisted != testCase.request.IsBlacklisted {
				t.Errorf("IsBlacklisted mismatch: got %v, want %v", log.IsBlacklisted, testCase.request.IsBlacklisted)
			}

			// Verify timestamp is set and within reasonable range
			if log.Timestamp.Before(beforeTime) || log.Timestamp.After(afterTime) {
				t.Errorf("Timestamp not set correctly: got %v, expected between %v and %v",
					log.Timestamp, beforeTime, afterTime)
			}

			// Verify metadata
			if testCase.request.Metadata != nil {
				if log.Metadata == nil {
					t.Error("Metadata is nil but should be set")
				} else {
					for key, value := range testCase.request.Metadata {
						if log.Metadata[key] != value {
							t.Errorf("Metadata[%s] mismatch: got %v, want %v",
								key, log.Metadata[key], value)
						}
					}
				}
			}
		})
	}
}

func TestLog_StructFields(t *testing.T) {
	// Test that Log struct can be created and all fields are accessible
	objectID := primitive.NewObjectID()
	timestamp := time.Now()
	metadata := map[string]interface{}{
		"key1": "value1",
		"key2": 123,
	}

	log := &Log{
		ID:            objectID,
		Timestamp:     timestamp,
		Service:       "test_service",
		Level:         "debug",
		Username:      "testuser",
		Message:       "Test message",
		IsBlacklisted: true,
		Metadata:      metadata,
	}

	// Verify all fields
	if log.ID != objectID {
		t.Errorf("ID mismatch: got %v, want %v", log.ID, objectID)
	}

	if log.Timestamp != timestamp {
		t.Errorf("Timestamp mismatch: got %v, want %v", log.Timestamp, timestamp)
	}

	if log.Service != "test_service" {
		t.Errorf("Service mismatch: got %v, want %v", log.Service, "test_service")
	}

	if log.Level != "debug" {
		t.Errorf("Level mismatch: got %v, want %v", log.Level, "debug")
	}

	if log.Username != "testuser" {
		t.Errorf("Username mismatch: got %v, want %v", log.Username, "testuser")
	}

	if log.Message != "Test message" {
		t.Errorf("Message mismatch: got %v, want %v", log.Message, "Test message")
	}

	if !log.IsBlacklisted {
		t.Error("IsBlacklisted should be true")
	}

	if log.Metadata["key1"] != "value1" {
		t.Errorf("Metadata[key1] mismatch: got %v, want %v", log.Metadata["key1"], "value1")
	}
}

func TestLogQueryFilter_AllFields(t *testing.T) {
	blacklisted := true
	filter := &LogQueryFilter{
		Service:       "linux_login",
		Level:         "error",
		Username:      "root",
		IsBlacklisted: &blacklisted,
	}

	if filter.Service != "linux_login" {
		t.Errorf("Service mismatch: got %v, want %v", filter.Service, "linux_login")
	}

	if filter.Level != "error" {
		t.Errorf("Level mismatch: got %v, want %v", filter.Level, "error")
	}

	if filter.Username != "root" {
		t.Errorf("Username mismatch: got %v, want %v", filter.Username, "root")
	}

	if filter.IsBlacklisted == nil || *filter.IsBlacklisted != true {
		t.Error("IsBlacklisted should be true")
	}
}

func TestLogQueryOptions_AllFields(t *testing.T) {
	options := &LogQueryOptions{
		Limit: 100,
		Sort:  "-timestamp",
		Skip:  50,
	}

	if options.Limit != 100 {
		t.Errorf("Limit mismatch: got %v, want %v", options.Limit, 100)
	}

	if options.Sort != "-timestamp" {
		t.Errorf("Sort mismatch: got %v, want %v", options.Sort, "-timestamp")
	}

	if options.Skip != 50 {
		t.Errorf("Skip mismatch: got %v, want %v", options.Skip, 50)
	}
}

func TestIngestRequest_EmptyMetadata(t *testing.T) {
	request := &IngestRequest{
		Service:  "test_service",
		Level:    "info",
		Username: "user",
		Message:  "test message",
	}

	log := request.ToLog()

	if log.Metadata != nil {
		t.Errorf("Expected nil metadata, got %v", log.Metadata)
	}
}

func TestLogQueryFilter_NilBlacklisted(t *testing.T) {
	filter := &LogQueryFilter{
		Service:       "test",
		Level:         "info",
		Username:      "user",
		IsBlacklisted: nil,
	}

	if filter.IsBlacklisted != nil {
		t.Error("IsBlacklisted should be nil")
	}
}

func TestLogQueryFilter_EmptyFields(t *testing.T) {
	filter := &LogQueryFilter{}

	if filter.Service != "" {
		t.Errorf("Service should be empty, got %v", filter.Service)
	}

	if filter.Level != "" {
		t.Errorf("Level should be empty, got %v", filter.Level)
	}

	if filter.Username != "" {
		t.Errorf("Username should be empty, got %v", filter.Username)
	}

	if filter.IsBlacklisted != nil {
		t.Error("IsBlacklisted should be nil")
	}
}

func TestLogQueryOptions_ZeroValues(t *testing.T) {
	options := &LogQueryOptions{}

	if options.Limit != 0 {
		t.Errorf("Limit should be 0, got %v", options.Limit)
	}

	if options.Sort != "" {
		t.Errorf("Sort should be empty, got %v", options.Sort)
	}

	if options.Skip != 0 {
		t.Errorf("Skip should be 0, got %v", options.Skip)
	}
}

