package config

import (
	"os"
	"testing"
)

func TestLoadConfiguration_WithDefaults(t *testing.T) {
	// Clear all environment variables
	clearEnvVars()

	config, err := LoadConfiguration()
	if err != nil {
		t.Fatalf("LoadConfiguration failed: %v", err)
	}

	// Test default server configuration
	if config.Server.Port != "8085" {
		t.Errorf("Default port mismatch: got %v, want %v", config.Server.Port, "8080")
	}

	if config.Server.Host != "0.0.0.0" {
		t.Errorf("Default host mismatch: got %v, want %v", config.Server.Host, "0.0.0.0")
	}

	// Test default database configuration
	if config.Database.MongoURI != "mongodb://localhost:27017" {
		t.Errorf("Default MongoURI mismatch: got %v, want %v",
			config.Database.MongoURI, "mongodb://localhost:27017")
	}

	if config.Database.DatabaseName != "logserver" {
		t.Errorf("Default DatabaseName mismatch: got %v, want %v",
			config.Database.DatabaseName, "logserver")
	}

	if config.Database.CollectionName != "logs" {
		t.Errorf("Default CollectionName mismatch: got %v, want %v",
			config.Database.CollectionName, "logs")
	}

	if config.Database.Timeout != 10 {
		t.Errorf("Default Timeout mismatch: got %v, want %v",
			config.Database.Timeout, 10)
	}
}

func TestLoadConfiguration_WithCustomValues(t *testing.T) {
	// Set custom environment variables
	os.Setenv("SERVER_PORT", "9090")
	os.Setenv("SERVER_HOST", "127.0.0.1")
	os.Setenv("MONGO_URI", "mongodb://custom:27017")
	os.Setenv("MONGO_DATABASE", "customdb")
	os.Setenv("MONGO_COLLECTION", "customlogs")
	os.Setenv("MONGO_TIMEOUT", "30")

	defer clearEnvVars()

	config, err := LoadConfiguration()
	if err != nil {
		t.Fatalf("LoadConfiguration failed: %v", err)
	}

	// Test custom server configuration
	if config.Server.Port != "9090" {
		t.Errorf("Custom port mismatch: got %v, want %v", config.Server.Port, "9090")
	}

	if config.Server.Host != "127.0.0.1" {
		t.Errorf("Custom host mismatch: got %v, want %v", config.Server.Host, "127.0.0.1")
	}

	// Test custom database configuration
	if config.Database.MongoURI != "mongodb://custom:27017" {
		t.Errorf("Custom MongoURI mismatch: got %v, want %v",
			config.Database.MongoURI, "mongodb://custom:27017")
	}

	if config.Database.DatabaseName != "customdb" {
		t.Errorf("Custom DatabaseName mismatch: got %v, want %v",
			config.Database.DatabaseName, "customdb")
	}

	if config.Database.CollectionName != "customlogs" {
		t.Errorf("Custom CollectionName mismatch: got %v, want %v",
			config.Database.CollectionName, "customlogs")
	}

	if config.Database.Timeout != 30 {
		t.Errorf("Custom Timeout mismatch: got %v, want %v",
			config.Database.Timeout, 30)
	}
}

func TestGetServerAddress(t *testing.T) {
	tests := []struct {
		name     string
		host     string
		port     string
		expected string
	}{
		{
			name:     "Default configuration",
			host:     "0.0.0.0",
			port:     "8080",
			expected: "0.0.0.0:8080",
		},
		{
			name:     "Localhost configuration",
			host:     "127.0.0.1",
			port:     "9090",
			expected: "127.0.0.1:9090",
		},
		{
			name:     "Custom host and port",
			host:     "192.168.1.100",
			port:     "3000",
			expected: "192.168.1.100:3000",
		},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			config := &Configuration{
				Server: ServerConfiguration{
					Host: testCase.host,
					Port: testCase.port,
				},
			}

			address := config.GetServerAddress()
			if address != testCase.expected {
				t.Errorf("GetServerAddress mismatch: got %v, want %v",
					address, testCase.expected)
			}
		})
	}
}

func TestGetEnvWithDefault(t *testing.T) {
	tests := []struct {
		name         string
		key          string
		defaultValue string
		envValue     string
		expected     string
	}{
		{
			name:         "Environment variable set",
			key:          "TEST_VAR",
			defaultValue: "default",
			envValue:     "custom",
			expected:     "custom",
		},
		{
			name:         "Environment variable not set",
			key:          "UNSET_VAR",
			defaultValue: "default",
			envValue:     "",
			expected:     "default",
		},
		{
			name:         "Empty default value",
			key:          "ANOTHER_VAR",
			defaultValue: "",
			envValue:     "",
			expected:     "",
		},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			if testCase.envValue != "" {
				os.Setenv(testCase.key, testCase.envValue)
				defer os.Unsetenv(testCase.key)
			} else {
				os.Unsetenv(testCase.key)
			}

			result := getEnvWithDefault(testCase.key, testCase.defaultValue)
			if result != testCase.expected {
				t.Errorf("getEnvWithDefault mismatch: got %v, want %v",
					result, testCase.expected)
			}
		})
	}
}

func TestGetEnvAsIntWithDefault(t *testing.T) {
	tests := []struct {
		name         string
		key          string
		defaultValue int
		envValue     string
		expected     int
	}{
		{
			name:         "Valid integer environment variable",
			key:          "INT_VAR",
			defaultValue: 10,
			envValue:     "25",
			expected:     25,
		},
		{
			name:         "Environment variable not set",
			key:          "UNSET_INT_VAR",
			defaultValue: 100,
			envValue:     "",
			expected:     100,
		},
		{
			name:         "Invalid integer value",
			key:          "INVALID_INT_VAR",
			defaultValue: 50,
			envValue:     "not_a_number",
			expected:     50,
		},
		{
			name:         "Zero value",
			key:          "ZERO_VAR",
			defaultValue: 10,
			envValue:     "0",
			expected:     0,
		},
		{
			name:         "Negative value",
			key:          "NEGATIVE_VAR",
			defaultValue: 10,
			envValue:     "-5",
			expected:     -5,
		},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			if testCase.envValue != "" {
				os.Setenv(testCase.key, testCase.envValue)
				defer os.Unsetenv(testCase.key)
			} else {
				os.Unsetenv(testCase.key)
			}

			result := getEnvAsIntWithDefault(testCase.key, testCase.defaultValue)
			if result != testCase.expected {
				t.Errorf("getEnvAsIntWithDefault mismatch: got %v, want %v",
					result, testCase.expected)
			}
		})
	}
}

func TestLoadConfiguration_PartialCustomValues(t *testing.T) {
	// Set only some environment variables
	os.Setenv("SERVER_PORT", "7070")
	os.Setenv("MONGO_DATABASE", "partialdb")

	defer clearEnvVars()

	config, err := LoadConfiguration()
	if err != nil {
		t.Fatalf("LoadConfiguration failed: %v", err)
	}

	// Custom values should be set
	if config.Server.Port != "7070" {
		t.Errorf("Port mismatch: got %v, want %v", config.Server.Port, "7070")
	}

	if config.Database.DatabaseName != "partialdb" {
		t.Errorf("DatabaseName mismatch: got %v, want %v",
			config.Database.DatabaseName, "partialdb")
	}

	// Default values should be used for unset variables
	if config.Server.Host != "0.0.0.0" {
		t.Errorf("Host should use default: got %v, want %v",
			config.Server.Host, "0.0.0.0")
	}

	if config.Database.MongoURI != "mongodb://localhost:27017" {
		t.Errorf("MongoURI should use default: got %v, want %v",
			config.Database.MongoURI, "mongodb://localhost:27017")
	}
}

// Helper function to clear all test environment variables
func clearEnvVars() {
	os.Unsetenv("SERVER_PORT")
	os.Unsetenv("SERVER_HOST")
	os.Unsetenv("MONGO_URI")
	os.Unsetenv("MONGO_DATABASE")
	os.Unsetenv("MONGO_COLLECTION")
	os.Unsetenv("MONGO_TIMEOUT")
}
