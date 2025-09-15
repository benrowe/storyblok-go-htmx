package config

import (
	"os"
	"testing"
	"time"
)

func TestLoad(t *testing.T) {
	// Set up test environment variables
	testEnvVars := map[string]string{
		"ENV":                      "test",
		"PORT":                     "3000",
		"STORYBLOK_API_TOKEN":      "test-token",
		"STORYBLOK_SPACE_ID":       "123456",
		"STORYBLOK_WEBHOOK_SECRET": "test-secret",
		"READ_TIMEOUT":             "5s",
		"LOG_LEVEL":                "debug",
		"DEBUG":                    "true",
		"CACHE_TTL":                "600s",
	}

	// Set environment variables
	for key, value := range testEnvVars {
		os.Setenv(key, value)
	}

	// Clean up after test
	defer func() {
		for key := range testEnvVars {
			os.Unsetenv(key)
		}
	}()

	config, err := Load()
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	// Test basic values
	if config.Env != "test" {
		t.Errorf("Expected Env to be 'test', got '%s'", config.Env)
	}

	if config.Port != "3000" {
		t.Errorf("Expected Port to be '3000', got '%s'", config.Port)
	}

	if config.Storyblok.APIToken != "test-token" {
		t.Errorf("Expected APIToken to be 'test-token', got '%s'", config.Storyblok.APIToken)
	}

	if config.ReadTimeout != 5*time.Second {
		t.Errorf("Expected ReadTimeout to be 5s, got %v", config.ReadTimeout)
	}

	if !config.Debug {
		t.Errorf("Expected Debug to be true")
	}

	if config.Cache.TTL != 600*time.Second {
		t.Errorf("Expected Cache TTL to be 600s, got %v", config.Cache.TTL)
	}
}

func TestValidateRequiredFields(t *testing.T) {
	tests := []struct {
		name     string
		envVars  map[string]string
		hasError bool
	}{
		{
			name: "valid config",
			envVars: map[string]string{
				"STORYBLOK_API_TOKEN": "test-token",
				"STORYBLOK_SPACE_ID":  "123456",
			},
			hasError: false,
		},
		{
			name: "missing API token",
			envVars: map[string]string{
				"STORYBLOK_SPACE_ID": "123456",
			},
			hasError: true,
		},
		{
			name: "missing space ID",
			envVars: map[string]string{
				"STORYBLOK_API_TOKEN": "test-token",
			},
			hasError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Clear existing env vars
			os.Unsetenv("STORYBLOK_API_TOKEN")
			os.Unsetenv("STORYBLOK_SPACE_ID")

			// Set test env vars
			for key, value := range tt.envVars {
				os.Setenv(key, value)
			}

			_, err := Load()

			if tt.hasError && err == nil {
				t.Errorf("Expected error but got none")
			}

			if !tt.hasError && err != nil {
				t.Errorf("Expected no error but got: %v", err)
			}

			// Clean up
			for key := range tt.envVars {
				os.Unsetenv(key)
			}
		})
	}
}

func TestEnvironmentHelpers(t *testing.T) {
	config := &Config{Env: "production"}
	if !config.IsProduction() {
		t.Errorf("Expected IsProduction to be true for production environment")
	}

	config.Env = "development"
	if !config.IsDevelopment() {
		t.Errorf("Expected IsDevelopment to be true for development environment")
	}
}

func TestHelperFunctions(t *testing.T) {
	t.Run("getEnv", func(t *testing.T) {
		os.Setenv("TEST_VAR", "test_value")
		defer os.Unsetenv("TEST_VAR")

		result := getEnv("TEST_VAR", "default")
		if result != "test_value" {
			t.Errorf("Expected 'test_value', got '%s'", result)
		}

		result = getEnv("NON_EXISTENT_VAR", "default")
		if result != "default" {
			t.Errorf("Expected 'default', got '%s'", result)
		}
	})

	t.Run("getBoolEnv", func(t *testing.T) {
		os.Setenv("BOOL_VAR", "true")
		defer os.Unsetenv("BOOL_VAR")

		result := getBoolEnv("BOOL_VAR", false)
		if !result {
			t.Errorf("Expected true, got false")
		}

		result = getBoolEnv("NON_EXISTENT_BOOL", false)
		if result {
			t.Errorf("Expected false, got true")
		}
	})

	t.Run("getDurationEnv", func(t *testing.T) {
		os.Setenv("DURATION_VAR", "30s")
		defer os.Unsetenv("DURATION_VAR")

		result := getDurationEnv("DURATION_VAR", 10*time.Second)
		if result != 30*time.Second {
			t.Errorf("Expected 30s, got %v", result)
		}

		result = getDurationEnv("NON_EXISTENT_DURATION", 10*time.Second)
		if result != 10*time.Second {
			t.Errorf("Expected 10s, got %v", result)
		}
	})
}
