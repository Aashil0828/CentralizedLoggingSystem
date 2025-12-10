package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// Configuration holds all application configuration
type Configuration struct {
	Server   ServerConfiguration
	Database DatabaseConfiguration
}

// ServerConfiguration holds server-related configuration
type ServerConfiguration struct {
	Port string
	Host string
}

// DatabaseConfiguration holds database-related configuration
type DatabaseConfiguration struct {
	MongoURI       string
	DatabaseName   string
	CollectionName string
	Timeout        int
}

// LoadConfiguration loads configuration from environment variables
func LoadConfiguration() (*Configuration, error) {
	// Load .env file if it exists (optional)
	_ = godotenv.Load()

	configuration := &Configuration{
		Server: ServerConfiguration{
			Port: getEnvWithDefault("SERVER_PORT", "8085"),
			Host: getEnvWithDefault("SERVER_HOST", "0.0.0.0"),
		},
		Database: DatabaseConfiguration{
			MongoURI:       getEnvWithDefault("MONGO_URI", "mongodb://localhost:27017"),
			DatabaseName:   getEnvWithDefault("MONGO_DATABASE", "logserver"),
			CollectionName: getEnvWithDefault("MONGO_COLLECTION", "logs"),
			Timeout:        getEnvAsIntWithDefault("MONGO_TIMEOUT", 10),
		},
	}

	return configuration, nil
}

// GetServerAddress returns the full server address
func (configuration *Configuration) GetServerAddress() string {
	return fmt.Sprintf("%s:%s", configuration.Server.Host, configuration.Server.Port)
}

// getEnvWithDefault retrieves an environment variable or returns a default value
func getEnvWithDefault(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

// getEnvAsIntWithDefault retrieves an environment variable as int or returns a default value
func getEnvAsIntWithDefault(key string, defaultValue int) int {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		return defaultValue
	}
	value, err := strconv.Atoi(valueStr)
	if err != nil {
		return defaultValue
	}
	return value
}
