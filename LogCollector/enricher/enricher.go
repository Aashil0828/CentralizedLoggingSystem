package enricher

import (
	"CentralizedLoggingSystem/config"
	"CentralizedLoggingSystem/models"
)

// Enricher defines the interface for log enrichment
type Enricher interface {
	Enrich(logEntry *models.LogEntry) *models.LogEntry
}

// BlacklistEnricher enriches logs with blacklist information
type BlacklistEnricher struct {
	configuration *config.Config
}

// NewBlacklistEnricher creates a new BlacklistEnricher instance
func NewBlacklistEnricher(configuration *config.Config) *BlacklistEnricher {
	return &BlacklistEnricher{
		configuration: configuration,
	}
}

// Enrich checks if the log entry matches any blacklist criteria
// and sets the IsBlacklisted field accordingly
func (blacklistEnricher *BlacklistEnricher) Enrich(logEntry *models.LogEntry) *models.LogEntry {
	if logEntry == nil {
		return logEntry
	}

	// Check username against blacklist
	if logEntry.Username != "" && blacklistEnricher.configuration.IsUsernameBlacklisted(logEntry.Username) {
		logEntry.IsBlacklisted = true
		return logEntry
	}

	// Check source IP against blacklist
	if logEntry.SourceIP != "" && blacklistEnricher.configuration.IsIPBlacklisted(logEntry.SourceIP) {
		logEntry.IsBlacklisted = true
		return logEntry
	}

	return logEntry
}
