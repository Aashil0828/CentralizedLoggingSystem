package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfiguration_Success(t *testing.T) {
	// Create a temporary config file
	tempDir := t.TempDir()
	configFilePath := filepath.Join(tempDir, "test-config.yaml")

	configContent := `service:
  hostname: "test-host"
  type: "linux"

network:
  tcp_address: "192.168.1.100"
  tcp_port: 8514
`

	err := os.WriteFile(configFilePath, []byte(configContent), 0644)
	if err != nil {
		t.Fatalf("Failed to create test config file: %v", err)
	}

	// Load configuration
	configuration, err := LoadConfiguration(configFilePath)
	if err != nil {
		t.Fatalf("LoadConfiguration failed: %v", err)
	}

	// Verify configuration values
	if configuration.Service.Hostname != "test-host" {
		t.Errorf("Expected hostname 'test-host', got '%s'", configuration.Service.Hostname)
	}

	if configuration.Service.Type != "linux" {
		t.Errorf("Expected type 'linux', got '%s'", configuration.Service.Type)
	}

	if configuration.Network.TCPAddress != "192.168.1.100" {
		t.Errorf("Expected tcp_address '192.168.1.100', got '%s'", configuration.Network.TCPAddress)
	}

	if configuration.Network.TCPPort != 8514 {
		t.Errorf("Expected tcp_port 8514, got %d", configuration.Network.TCPPort)
	}
}

func TestLoadConfiguration_FileNotFound(t *testing.T) {
	_, err := LoadConfiguration("/nonexistent/path/config.yaml")
	if err == nil {
		t.Error("Expected error for nonexistent file, got nil")
	}
}

func TestLoadConfiguration_InvalidYAML(t *testing.T) {
	tempDir := t.TempDir()
	configFilePath := filepath.Join(tempDir, "invalid.yaml")

	invalidContent := `this is not: valid: yaml: content:`
	err := os.WriteFile(configFilePath, []byte(invalidContent), 0644)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	_, err = LoadConfiguration(configFilePath)
	if err == nil {
		t.Error("Expected error for invalid YAML, got nil")
	}
}

func TestLoadConfiguration_InvalidConfiguration(t *testing.T) {
	tempDir := t.TempDir()
	configFilePath := filepath.Join(tempDir, "invalid-config.yaml")

	// Missing hostname
	invalidContent := `service:
  hostname: ""
  type: "linux"

network:
  tcp_address: "localhost"
  tcp_port: 5140
`

	err := os.WriteFile(configFilePath, []byte(invalidContent), 0644)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	_, err = LoadConfiguration(configFilePath)
	if err == nil {
		t.Error("Expected validation error for empty hostname, got nil")
	}
}

func TestValidate_EmptyHostname(t *testing.T) {
	configuration := &Configuration{
		Service: ServiceConfig{
			Hostname: "",
			Type:     "linux",
		},
		Network: NetworkConfig{
			TCPAddress: "localhost",
			TCPPort:    5140,
		},
	}

	err := configuration.Validate()
	if err == nil {
		t.Error("Expected error for empty hostname, got nil")
	}
}

func TestValidate_EmptyType(t *testing.T) {
	configuration := &Configuration{
		Service: ServiceConfig{
			Hostname: "test-host",
			Type:     "",
		},
		Network: NetworkConfig{
			TCPAddress: "localhost",
			TCPPort:    5140,
		},
	}

	err := configuration.Validate()
	if err == nil {
		t.Error("Expected error for empty type, got nil")
	}
}

func TestValidate_InvalidType(t *testing.T) {
	configuration := &Configuration{
		Service: ServiceConfig{
			Hostname: "test-host",
			Type:     "invalid-type",
		},
		Network: NetworkConfig{
			TCPAddress: "localhost",
			TCPPort:    5140,
		},
	}

	err := configuration.Validate()
	if err == nil {
		t.Error("Expected error for invalid type, got nil")
	}
}

func TestValidate_ValidLinuxType(t *testing.T) {
	configuration := &Configuration{
		Service: ServiceConfig{
			Hostname: "test-host",
			Type:     "linux",
		},
		Network: NetworkConfig{
			TCPAddress: "localhost",
			TCPPort:    5140,
		},
	}

	err := configuration.Validate()
	if err != nil {
		t.Errorf("Expected no error for valid linux type, got: %v", err)
	}
}

func TestValidate_ValidWindowsType(t *testing.T) {
	configuration := &Configuration{
		Service: ServiceConfig{
			Hostname: "test-host",
			Type:     "windows",
		},
		Network: NetworkConfig{
			TCPAddress: "localhost",
			TCPPort:    5140,
		},
	}

	err := configuration.Validate()
	if err != nil {
		t.Errorf("Expected no error for valid windows type, got: %v", err)
	}
}

func TestValidate_EmptyTCPAddress(t *testing.T) {
	configuration := &Configuration{
		Service: ServiceConfig{
			Hostname: "test-host",
			Type:     "linux",
		},
		Network: NetworkConfig{
			TCPAddress: "",
			TCPPort:    5140,
		},
	}

	err := configuration.Validate()
	if err == nil {
		t.Error("Expected error for empty tcp_address, got nil")
	}
}

func TestValidate_InvalidPortZero(t *testing.T) {
	configuration := &Configuration{
		Service: ServiceConfig{
			Hostname: "test-host",
			Type:     "linux",
		},
		Network: NetworkConfig{
			TCPAddress: "localhost",
			TCPPort:    0,
		},
	}

	err := configuration.Validate()
	if err == nil {
		t.Error("Expected error for port 0, got nil")
	}
}

func TestValidate_InvalidPortNegative(t *testing.T) {
	configuration := &Configuration{
		Service: ServiceConfig{
			Hostname: "test-host",
			Type:     "linux",
		},
		Network: NetworkConfig{
			TCPAddress: "localhost",
			TCPPort:    -1,
		},
	}

	err := configuration.Validate()
	if err == nil {
		t.Error("Expected error for negative port, got nil")
	}
}

func TestValidate_InvalidPortTooHigh(t *testing.T) {
	configuration := &Configuration{
		Service: ServiceConfig{
			Hostname: "test-host",
			Type:     "linux",
		},
		Network: NetworkConfig{
			TCPAddress: "localhost",
			TCPPort:    65536,
		},
	}

	err := configuration.Validate()
	if err == nil {
		t.Error("Expected error for port > 65535, got nil")
	}
}

func TestValidate_ValidPortBoundaries(t *testing.T) {
	testCases := []int{1, 80, 443, 5140, 8080, 65535}

	for _, port := range testCases {
		configuration := &Configuration{
			Service: ServiceConfig{
				Hostname: "test-host",
				Type:     "linux",
			},
			Network: NetworkConfig{
				TCPAddress: "localhost",
				TCPPort:    port,
			},
		}

		err := configuration.Validate()
		if err != nil {
			t.Errorf("Expected no error for valid port %d, got: %v", port, err)
		}
	}
}

func TestGetFullTCPAddress(t *testing.T) {
	testCases := []struct {
		name           string
		tcpAddress     string
		tcpPort        int
		expectedResult string
	}{
		{
			name:           "localhost with standard port",
			tcpAddress:     "localhost",
			tcpPort:        5140,
			expectedResult: "localhost:5140",
		},
		{
			name:           "IP address with custom port",
			tcpAddress:     "192.168.1.100",
			tcpPort:        8514,
			expectedResult: "192.168.1.100:8514",
		},
		{
			name:           "hostname with port 80",
			tcpAddress:     "example.com",
			tcpPort:        80,
			expectedResult: "example.com:80",
		},
		{
			name:           "IPv6 localhost",
			tcpAddress:     "::1",
			tcpPort:        9000,
			expectedResult: "::1:9000",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			configuration := &Configuration{
				Service: ServiceConfig{
					Hostname: "test-host",
					Type:     "linux",
				},
				Network: NetworkConfig{
					TCPAddress: testCase.tcpAddress,
					TCPPort:    testCase.tcpPort,
				},
			}

			result := configuration.GetFullTCPAddress()
			if result != testCase.expectedResult {
				t.Errorf("Expected '%s', got '%s'", testCase.expectedResult, result)
			}
		})
	}
}

