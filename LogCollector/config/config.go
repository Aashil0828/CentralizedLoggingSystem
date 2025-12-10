package config

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"
)

// Config holds all configuration for the log collector service
type Config struct {
	mutex sync.RWMutex

	// Worker pool settings
	WorkerCount       int `json:"worker_count"`
	ChannelBufferSize int `json:"channel_buffer_size"`

	// Network settings
	BindAddress string `json:"bind_address"`
	TCPPort     int    `json:"tcp_port"`
	UDPPort     int    `json:"udp_port"`

	// Central logging settings
	CentralLoggingURL string `json:"central_logging_url"`
	ForwardTimeout    int    `json:"forward_timeout_ms"`

	// Submit timeout - how long to wait before dropping a log message
	SubmitTimeoutMs int `json:"submit_timeout_ms"`

	// Batch forwarder settings
	BatchSize           int `json:"batch_size"`
	BatchFlushTimeoutMs int `json:"batch_flush_timeout_ms"`

	// Blacklist settings
	BlacklistedUsernames []string `json:"blacklisted_usernames"`
	BlacklistedIPs       []string `json:"blacklisted_ips"`

	// Internal lookup maps for O(1) blacklist checks
	blacklistedUsernameMap map[string]struct{}
	blacklistedIPMap       map[string]struct{}
}

var (
	configInstance *Config
	loadOnce       sync.Once
)

// Load reads configuration from a JSON file and returns a Config instance
func Load(configFilePath string) (*Config, error) {
	var loadError error

	loadOnce.Do(func() {
		fileData, readError := os.ReadFile(configFilePath)
		if readError != nil {
			loadError = fmt.Errorf("failed to read config file: %w", readError)
			return
		}

		configInstance = &Config{}
		if unmarshalError := json.Unmarshal(fileData, configInstance); unmarshalError != nil {
			loadError = fmt.Errorf("failed to parse config file: %w", unmarshalError)
			configInstance = nil
			return
		}

		// Build lookup maps for blacklists
		configInstance.buildBlacklistMaps()

		// Validate configuration
		if validationError := configInstance.validate(); validationError != nil {
			loadError = validationError
			configInstance = nil
			return
		}
	})

	if loadError != nil {
		return nil, loadError
	}

	return configInstance, nil
}

// Get returns the singleton config instance
func Get() *Config {
	return configInstance
}

// buildBlacklistMaps creates O(1) lookup maps from blacklist slices
func (configuration *Config) buildBlacklistMaps() {
	configuration.mutex.Lock()
	defer configuration.mutex.Unlock()

	configuration.blacklistedUsernameMap = make(map[string]struct{}, len(configuration.BlacklistedUsernames))
	for _, username := range configuration.BlacklistedUsernames {
		configuration.blacklistedUsernameMap[username] = struct{}{}
	}

	configuration.blacklistedIPMap = make(map[string]struct{}, len(configuration.BlacklistedIPs))
	for _, ipAddress := range configuration.BlacklistedIPs {
		configuration.blacklistedIPMap[ipAddress] = struct{}{}
	}
}

// validate checks that all required configuration values are set
func (configuration *Config) validate() error {
	// Set defaults for all parameters
	if configuration.WorkerCount <= 0 {
		configuration.WorkerCount = 4 // Default 4 workers
	}
	if configuration.ChannelBufferSize <= 0 {
		configuration.ChannelBufferSize = 1000 // Default buffer size of 1000
	}
	if configuration.BindAddress == "" {
		configuration.BindAddress = "0.0.0.0" // Default bind to all interfaces
	}
	if configuration.TCPPort <= 0 {
		configuration.TCPPort = 5514 // Default TCP port
	}
	if configuration.UDPPort <= 0 {
		configuration.UDPPort = 5515 // Default UDP port
	}
	if configuration.CentralLoggingURL == "" {
		configuration.CentralLoggingURL = "http://localhost:8085" // Default central logging URL
	}
	if configuration.ForwardTimeout <= 0 {
		configuration.ForwardTimeout = 5000 // Default 5 seconds
	}
	if configuration.SubmitTimeoutMs <= 0 {
		configuration.SubmitTimeoutMs = 100 // Default 100 milliseconds
	}
	if configuration.BatchSize <= 0 {
		configuration.BatchSize = 100 // Default batch size of 100
	}
	if configuration.BatchFlushTimeoutMs <= 0 {
		configuration.BatchFlushTimeoutMs = 5000 // Default 5 seconds
	}
	return nil
}

// IsUsernameBlacklisted checks if a username is in the blacklist
func (configuration *Config) IsUsernameBlacklisted(username string) bool {
	configuration.mutex.RLock()
	defer configuration.mutex.RUnlock()
	_, exists := configuration.blacklistedUsernameMap[username]
	return exists
}

// IsIPBlacklisted checks if an IP is in the blacklist
func (configuration *Config) IsIPBlacklisted(ipAddress string) bool {
	configuration.mutex.RLock()
	defer configuration.mutex.RUnlock()
	_, exists := configuration.blacklistedIPMap[ipAddress]
	return exists
}

// AddBlacklistedUsername adds a username to the blacklist at runtime
func (configuration *Config) AddBlacklistedUsername(username string) {
	configuration.mutex.Lock()
	defer configuration.mutex.Unlock()
	if configuration.blacklistedUsernameMap == nil {
		configuration.blacklistedUsernameMap = make(map[string]struct{})
	}
	configuration.BlacklistedUsernames = append(configuration.BlacklistedUsernames, username)
	configuration.blacklistedUsernameMap[username] = struct{}{}
}

// AddBlacklistedIP adds an IP to the blacklist at runtime
func (configuration *Config) AddBlacklistedIP(ipAddress string) {
	configuration.mutex.Lock()
	defer configuration.mutex.Unlock()
	if configuration.blacklistedIPMap == nil {
		configuration.blacklistedIPMap = make(map[string]struct{})
	}
	configuration.BlacklistedIPs = append(configuration.BlacklistedIPs, ipAddress)
	configuration.blacklistedIPMap[ipAddress] = struct{}{}
}

// Save persists the current configuration to a JSON file
func (configuration *Config) Save(configFilePath string) error {
	configuration.mutex.RLock()
	defer configuration.mutex.RUnlock()

	jsonData, marshalError := json.MarshalIndent(configuration, "", "  ")
	if marshalError != nil {
		return fmt.Errorf("failed to marshal config: %w", marshalError)
	}

	if writeError := os.WriteFile(configFilePath, jsonData, 0644); writeError != nil {
		return fmt.Errorf("failed to write config file: %w", writeError)
	}

	return nil
}

