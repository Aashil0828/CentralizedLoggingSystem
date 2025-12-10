package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Configuration represents the application configuration
type Configuration struct {
	Service ServiceConfig `yaml:"service"`
	Network NetworkConfig `yaml:"network"`
}

// ServiceConfig contains service-specific configuration
type ServiceConfig struct {
	Hostname string `yaml:"hostname"`
	Type     string `yaml:"type"` // "linux" or "windows"
}

// NetworkConfig contains network-related configuration
type NetworkConfig struct {
	TCPAddress string `yaml:"tcp_address"`
	TCPPort    int    `yaml:"tcp_port"`
}

// LoadConfiguration loads configuration from a YAML file
func LoadConfiguration(configFilePath string) (*Configuration, error) {
	fileData, err := os.ReadFile(configFilePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read configuration file: %w", err)
	}

	var configuration Configuration
	err = yaml.Unmarshal(fileData, &configuration)
	if err != nil {
		return nil, fmt.Errorf("failed to parse configuration file: %w", err)
	}

	// Validate configuration
	err = configuration.Validate()
	if err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return &configuration, nil
}

// Validate validates the configuration values
func (configuration *Configuration) Validate() error {
	if configuration.Service.Hostname == "" {
		return fmt.Errorf("service hostname cannot be empty")
	}

	if configuration.Service.Type == "" {
		return fmt.Errorf("service type cannot be empty")
	}

	if configuration.Service.Type != "linux" && configuration.Service.Type != "windows" {
		return fmt.Errorf("service type must be either 'linux' or 'windows'")
	}

	if configuration.Network.TCPAddress == "" {
		return fmt.Errorf("network tcp_address cannot be empty")
	}

	if configuration.Network.TCPPort <= 0 || configuration.Network.TCPPort > 65535 {
		return fmt.Errorf("network tcp_port must be between 1 and 65535")
	}

	return nil
}

// GetFullTCPAddress returns the complete TCP address (host:port)
func (configuration *Configuration) GetFullTCPAddress() string {
	return fmt.Sprintf("%s:%d", configuration.Network.TCPAddress, configuration.Network.TCPPort)
}

