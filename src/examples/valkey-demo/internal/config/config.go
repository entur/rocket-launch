// Package config loads application configuration from environment variables.
package config

import "os"

// Config holds valkey-demo configuration loaded from environment variables.
type Config struct {
	Port       string
	GCPProject string

	// Valkey configuration.
	ValkeyHost              string
	ValkeyPort              string
	ValkeyCA                string
	ValkeyIAMServiceAccount string
}

// Load reads configuration from environment variables with sensible defaults.
func Load() *Config {
	return &Config{
		Port:                    getEnvOrDefault("PORT", "8080"),
		GCPProject:              os.Getenv("GCP_PROJECT"),
		ValkeyHost:              os.Getenv("VALKEY_HOST"),
		ValkeyPort:              getEnvOrDefault("VALKEY_PORT", "6379"),
		ValkeyCA:                os.Getenv("CA"),
		ValkeyIAMServiceAccount: os.Getenv("VALKEY_IAM_SERVICE_ACCOUNT"),
	}
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
