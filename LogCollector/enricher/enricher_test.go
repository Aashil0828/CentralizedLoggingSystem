package enricher

import (
	"testing"
	"time"

	"CentralizedLoggingSystem/config"
	"CentralizedLoggingSystem/models"
)

func createTestConfig(blacklistedUsernames, blacklistedIPs []string) *config.Config {
	cfg := &config.Config{
		WorkerCount:       4,
		ChannelBufferSize: 1000,
		TCPPort:           5514,
		UDPPort:           5515,
		CentralLoggingURL: "http://localhost:8085",
	}
	// Use AddBlacklistedUsername/IP which now initializes maps if nil
	for _, username := range blacklistedUsernames {
		cfg.AddBlacklistedUsername(username)
	}
	for _, ip := range blacklistedIPs {
		cfg.AddBlacklistedIP(ip)
	}
	return cfg
}

func TestNewBlacklistEnricher(t *testing.T) {
	cfg := createTestConfig([]string{"admin"}, []string{"192.168.1.100"})
	enricher := NewBlacklistEnricher(cfg)

	if enricher == nil {
		t.Fatal("NewBlacklistEnricher returned nil")
	}
}

func TestBlacklistEnricherEnrichNilEntry(t *testing.T) {
	cfg := createTestConfig([]string{"admin"}, []string{"192.168.1.100"})
	enricher := NewBlacklistEnricher(cfg)

	result := enricher.Enrich(nil)
	if result != nil {
		t.Error("Expected nil result for nil input")
	}
}

func TestBlacklistEnricherEnrichBlacklistedUsername(t *testing.T) {
	cfg := createTestConfig([]string{"admin", "root"}, []string{})
	enricher := NewBlacklistEnricher(cfg)

	logEntry := &models.LogEntry{
		Timestamp: time.Now(),
		Username:  "admin",
	}

	result := enricher.Enrich(logEntry)

	if !result.IsBlacklisted {
		t.Error("Expected IsBlacklisted to be true for blacklisted username")
	}
}

func TestBlacklistEnricherEnrichBlacklistedIP(t *testing.T) {
	cfg := createTestConfig([]string{}, []string{"192.168.1.100", "10.0.0.50"})
	enricher := NewBlacklistEnricher(cfg)

	logEntry := &models.LogEntry{
		Timestamp: time.Now(),
		SourceIP:  "192.168.1.100",
	}

	result := enricher.Enrich(logEntry)

	if !result.IsBlacklisted {
		t.Error("Expected IsBlacklisted to be true for blacklisted IP")
	}
}

func TestBlacklistEnricherEnrichNotBlacklisted(t *testing.T) {
	cfg := createTestConfig([]string{"admin"}, []string{"192.168.1.100"})
	enricher := NewBlacklistEnricher(cfg)

	logEntry := &models.LogEntry{
		Timestamp: time.Now(),
		Username:  "normaluser",
		SourceIP:  "10.0.0.1",
	}

	result := enricher.Enrich(logEntry)

	if result.IsBlacklisted {
		t.Error("Expected IsBlacklisted to be false for non-blacklisted entry")
	}
}

func TestBlacklistEnricherEnrichEmptyUsername(t *testing.T) {
	cfg := createTestConfig([]string{"admin"}, []string{})
	enricher := NewBlacklistEnricher(cfg)

	logEntry := &models.LogEntry{
		Timestamp: time.Now(),
		Username:  "",
	}

	result := enricher.Enrich(logEntry)

	if result.IsBlacklisted {
		t.Error("Expected IsBlacklisted to be false for empty username")
	}
}

func TestBlacklistEnricherEnrichEmptyIP(t *testing.T) {
	cfg := createTestConfig([]string{}, []string{"192.168.1.100"})
	enricher := NewBlacklistEnricher(cfg)

	logEntry := &models.LogEntry{
		Timestamp: time.Now(),
		SourceIP:  "",
	}

	result := enricher.Enrich(logEntry)

	if result.IsBlacklisted {
		t.Error("Expected IsBlacklisted to be false for empty IP")
	}
}

func TestBlacklistEnricherEnrichUsernameCheckFirst(t *testing.T) {
	cfg := createTestConfig([]string{"admin"}, []string{"192.168.1.100"})
	enricher := NewBlacklistEnricher(cfg)

	logEntry := &models.LogEntry{
		Timestamp: time.Now(),
		Username:  "admin",
		SourceIP:  "192.168.1.100",
	}

	result := enricher.Enrich(logEntry)

	if !result.IsBlacklisted {
		t.Error("Expected IsBlacklisted to be true")
	}
}

func TestBlacklistEnricherEnrichPreservesOtherFields(t *testing.T) {
	cfg := createTestConfig([]string{"admin"}, []string{})
	enricher := NewBlacklistEnricher(cfg)

	originalTime := time.Date(2025, 1, 15, 10, 30, 0, 0, time.UTC)
	logEntry := &models.LogEntry{
		Timestamp:       originalTime,
		EventCategory:   "login.audit",
		EventSourceType: "sshd",
		Username:        "admin",
		Hostname:        "server01",
		Severity:        "INFO",
		Message:         "User logged in",
		SourceIP:        "10.0.0.1",
	}

	result := enricher.Enrich(logEntry)

	if !result.Timestamp.Equal(originalTime) {
		t.Errorf("Timestamp was modified")
	}
	if result.EventCategory != "login.audit" {
		t.Errorf("EventCategory was modified")
	}
	if result.EventSourceType != "sshd" {
		t.Errorf("EventSourceType was modified")
	}
	if result.Username != "admin" {
		t.Errorf("Username was modified")
	}
	if result.Hostname != "server01" {
		t.Errorf("Hostname was modified")
	}
	if result.Severity != "INFO" {
		t.Errorf("Severity was modified")
	}
	if result.Message != "User logged in" {
		t.Errorf("Message was modified")
	}
	if result.SourceIP != "10.0.0.1" {
		t.Errorf("SourceIP was modified")
	}
}

func TestBlacklistEnricherEnrichNoBlacklists(t *testing.T) {
	cfg := createTestConfig([]string{}, []string{})
	enricher := NewBlacklistEnricher(cfg)

	logEntry := &models.LogEntry{
		Timestamp: time.Now(),
		Username:  "anyuser",
		SourceIP:  "1.2.3.4",
	}

	result := enricher.Enrich(logEntry)

	if result.IsBlacklisted {
		t.Error("Expected IsBlacklisted to be false when no blacklists configured")
	}
}

func TestBlacklistEnricherEnrichMultipleBlacklistedUsernames(t *testing.T) {
	cfg := createTestConfig([]string{"admin", "root", "test", "guest"}, []string{})
	enricher := NewBlacklistEnricher(cfg)

	testCases := []struct {
		username  string
		blacklist bool
	}{
		{"admin", true},
		{"root", true},
		{"test", true},
		{"guest", true},
		{"user", false},
	}

	for _, testCase := range testCases {
		logEntry := &models.LogEntry{
			Timestamp: time.Now(),
			Username:  testCase.username,
		}

		result := enricher.Enrich(logEntry)

		if result.IsBlacklisted != testCase.blacklist {
			t.Errorf("Username %q: expected IsBlacklisted=%v, got %v", testCase.username, testCase.blacklist, result.IsBlacklisted)
		}
	}
}

func TestBlacklistEnricherEnrichMultipleBlacklistedIPs(t *testing.T) {
	cfg := createTestConfig([]string{}, []string{"192.168.1.100", "10.0.0.50", "172.16.0.1"})
	enricher := NewBlacklistEnricher(cfg)

	testCases := []struct {
		ip        string
		blacklist bool
	}{
		{"192.168.1.100", true},
		{"10.0.0.50", true},
		{"172.16.0.1", true},
		{"8.8.8.8", false},
	}

	for _, testCase := range testCases {
		logEntry := &models.LogEntry{
			Timestamp: time.Now(),
			SourceIP:  testCase.ip,
		}

		result := enricher.Enrich(logEntry)

		if result.IsBlacklisted != testCase.blacklist {
			t.Errorf("IP %q: expected IsBlacklisted=%v, got %v", testCase.ip, testCase.blacklist, result.IsBlacklisted)
		}
	}
}
