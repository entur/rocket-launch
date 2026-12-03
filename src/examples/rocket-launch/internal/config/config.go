// Package config loads application configuration from environment variables.
package config

import (
	"os"
)

// Config holds application configuration loaded from environment variables.
type Config struct {
	Port       string
	BucketName string
	GCPProject string

	// Main PostgreSQL instance (connects to localhost:5432).
	PGUser     string
	PGPassword string

	// MAI PostgreSQL instance (connects to localhost:MAI_PGPORT).
	MAIPGPort     string
	MAIPGUser     string
	MAIPGPassword string

	// Valkey configuration.
	CA                      string
	ValkeyHost              string
	ValkeyPort              string
	ValkeyIAMServiceAccount string
}

// Load reads configuration from environment variables with sensible defaults.
func Load() *Config {
	return &Config{
		Port:       getEnvOrDefault("PORT", "8080"),
		BucketName: os.Getenv("BUCKET_NAME"),
		GCPProject: os.Getenv("GCP_PROJECT"),

		PGUser:     os.Getenv("PGUSER"),
		PGPassword: os.Getenv("PGPASSWORD"),

		MAIPGPort:     getEnvOrDefault("MAI_PGPORT", "5433"),
		MAIPGUser:     os.Getenv("MAI_PGUSER"),
		MAIPGPassword: os.Getenv("MAI_PGPASSWORD"),

		CA:                      os.Getenv("CA"),
		ValkeyHost:              os.Getenv("VALKEY_HOST"),
		ValkeyPort:              getEnvOrDefault("VALKEY_PORT", "6379"),
		ValkeyIAMServiceAccount: os.Getenv("VALKEY_IAM_SERVICE_ACCOUNT"),
	}
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
