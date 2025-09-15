// Package config provides configuration management for the Storyblok Go HTMX application.
// It handles loading environment variables, validation, and type conversion for all
// application settings including Storyblok API credentials, server configuration,
// and feature flags.
package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

// Config holds all configuration for the application
type Config struct {
	// Application settings
	Env  string
	Port string
	Host string

	// Server timeouts
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	IdleTimeout  time.Duration

	// Storyblok settings
	Storyblok StoryblokConfig

	// Logging
	LogLevel  string
	LogFormat string

	// Development
	HotReload bool
	Debug     bool

	// Security
	CSRFSecret    string
	SessionSecret string

	// Cache
	Cache CacheConfig

	// Content sync
	SyncOnStartup bool
	SyncInterval  time.Duration
}

// StoryblokConfig holds Storyblok-specific configuration
type StoryblokConfig struct {
	APIToken      string
	WebhookSecret string
	SpaceID       string
	APIVersion    string
	CacheVersion  string
}

// CacheConfig holds cache-related configuration
type CacheConfig struct {
	Type     string
	TTL      time.Duration
	RedisURL string
	RedisDB  int
}

// Load reads configuration from environment variables
func Load() (*Config, error) {
	// Load .env file if it exists
	if err := godotenv.Load(); err != nil {
		// Don't fail if .env doesn't exist
		fmt.Println("No .env file found, using environment variables")
	}

	config := &Config{
		Env:  getEnv("ENV", "development"),
		Port: getEnv("PORT", "8080"),
		Host: getEnv("HOST", "0.0.0.0"),

		ReadTimeout:  getDurationEnv("READ_TIMEOUT", 10*time.Second),
		WriteTimeout: getDurationEnv("WRITE_TIMEOUT", 10*time.Second),
		IdleTimeout:  getDurationEnv("IDLE_TIMEOUT", 120*time.Second),

		Storyblok: StoryblokConfig{
			APIToken:      getEnv("STORYBLOK_API_TOKEN", ""),
			WebhookSecret: getEnv("STORYBLOK_WEBHOOK_SECRET", ""),
			SpaceID:       getEnv("STORYBLOK_SPACE_ID", ""),
			APIVersion:    getEnv("STORYBLOK_API_VERSION", "v2"),
			CacheVersion:  getEnv("STORYBLOK_CACHE_VERSION", "published"),
		},

		LogLevel:  getEnv("LOG_LEVEL", "info"),
		LogFormat: getEnv("LOG_FORMAT", "json"),

		HotReload: getBoolEnv("HOT_RELOAD", false),
		Debug:     getBoolEnv("DEBUG", false),

		CSRFSecret:    getEnv("CSRF_SECRET", ""),
		SessionSecret: getEnv("SESSION_SECRET", ""),

		Cache: CacheConfig{
			Type:     getEnv("CACHE_TYPE", "memory"),
			TTL:      getDurationEnv("CACHE_TTL", 300*time.Second),
			RedisURL: getEnv("REDIS_URL", ""),
			RedisDB:  getIntEnv("REDIS_DB", 0),
		},

		SyncOnStartup: getBoolEnv("SYNC_ON_STARTUP", true),
		SyncInterval:  getDurationEnv("SYNC_INTERVAL", 300*time.Second),
	}

	// Validate required fields
	if err := config.validate(); err != nil {
		return nil, fmt.Errorf("configuration validation failed: %w", err)
	}

	return config, nil
}

// validate checks that required configuration values are set
func (c *Config) validate() error {
	if c.Storyblok.APIToken == "" {
		return fmt.Errorf("STORYBLOK_API_TOKEN is required")
	}
	if c.Storyblok.SpaceID == "" {
		return fmt.Errorf("STORYBLOK_SPACE_ID is required")
	}
	return nil
}

// IsProduction returns true if the environment is production
func (c *Config) IsProduction() bool {
	return c.Env == "production"
}

// IsDevelopment returns true if the environment is development
func (c *Config) IsDevelopment() bool {
	return c.Env == "development"
}

// Helper functions for environment variable parsing

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getBoolEnv(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if parsed, err := strconv.ParseBool(value); err == nil {
			return parsed
		}
	}
	return defaultValue
}

func getIntEnv(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if parsed, err := strconv.Atoi(value); err == nil {
			return parsed
		}
	}
	return defaultValue
}

func getDurationEnv(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if parsed, err := time.ParseDuration(value); err == nil {
			return parsed
		}
	}
	return defaultValue
}
