// Package testhelpers provides common utilities and patterns for testing
// across the Storyblok Go HTMX application. It includes test environment setup,
// mock configurations, HTTP test helpers, and assertion utilities.
package testhelpers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/benrowe/storyblok-go-htmx/internal/config"
)

// TestConfig returns a test configuration with safe defaults
func TestConfig() *config.Config {
	return &config.Config{
		Env:  "test",
		Port: "8080",
		Host: "localhost",

		Storyblok: config.StoryblokConfig{
			APIToken:      "test_token_12345",
			WebhookSecret: "test_webhook_secret",
			SpaceID:       "123456",
			APIVersion:    "v2",
			CacheVersion:  "published",
		},

		LogLevel:  "info",
		LogFormat: "json",
		Debug:     true,

		CSRFSecret:    "test_csrf_secret",
		SessionSecret: "test_session_secret",

		Cache: config.CacheConfig{
			Type: "memory",
		},

		SyncOnStartup: false, // Disable for tests
	}
}

// SetTestEnv sets up test environment variables
func SetTestEnv(t *testing.T) func() {
	t.Helper()

	originalEnv := map[string]string{
		"ENV":                      os.Getenv("ENV"),
		"STORYBLOK_API_TOKEN":      os.Getenv("STORYBLOK_API_TOKEN"),
		"STORYBLOK_SPACE_ID":       os.Getenv("STORYBLOK_SPACE_ID"),
		"STORYBLOK_WEBHOOK_SECRET": os.Getenv("STORYBLOK_WEBHOOK_SECRET"),
	}

	// Set test values
	envVars := map[string]string{
		"ENV":                      "test",
		"STORYBLOK_API_TOKEN":      "test_token_12345",
		"STORYBLOK_SPACE_ID":       "123456",
		"STORYBLOK_WEBHOOK_SECRET": "test_webhook_secret",
	}

	for key, value := range envVars {
		if err := os.Setenv(key, value); err != nil {
			t.Fatalf("Failed to set env var %s: %v", key, err)
		}
	}

	// Return cleanup function
	return func() {
		for key, value := range originalEnv {
			if value == "" {
				if err := os.Unsetenv(key); err != nil {
					// Log error but don't fail cleanup
					t.Logf("Failed to unset env var %s: %v", key, err)
				}
			} else {
				if err := os.Setenv(key, value); err != nil {
					// Log error but don't fail cleanup
					t.Logf("Failed to restore env var %s: %v", key, err)
				}
			}
		}
	}
}

// HTTPTestHelper provides utilities for HTTP testing
type HTTPTestHelper struct {
	*testing.T
	Server *httptest.Server
}

// NewHTTPTestHelper creates a new HTTP test helper
func NewHTTPTestHelper(t *testing.T, handler http.Handler) *HTTPTestHelper {
	server := httptest.NewServer(handler)
	return &HTTPTestHelper{
		T:      t,
		Server: server,
	}
}

// Close closes the test server
func (h *HTTPTestHelper) Close() {
	h.Server.Close()
}

// Get performs a GET request and returns the response
func (h *HTTPTestHelper) Get(path string) *http.Response {
	h.Helper()

	resp, err := http.Get(h.Server.URL + path)
	if err != nil {
		h.Fatalf("GET request failed: %v", err)
	}
	return resp
}

// Post performs a POST request with JSON payload
func (h *HTTPTestHelper) Post(path string, payload interface{}) *http.Response {
	h.Helper()

	jsonData, err := json.Marshal(payload)
	if err != nil {
		h.Fatalf("Failed to marshal JSON: %v", err)
	}

	resp, err := http.Post(
		h.Server.URL+path,
		"application/json",
		bytes.NewBuffer(jsonData),
	)
	if err != nil {
		h.Fatalf("POST request failed: %v", err)
	}
	return resp
}

// AssertStatusCode asserts that the response has the expected status code
func (h *HTTPTestHelper) AssertStatusCode(resp *http.Response, expected int) {
	h.Helper()

	if resp.StatusCode != expected {
		h.Errorf("Expected status code %d, got %d", expected, resp.StatusCode)
	}
}

// AssertHeader asserts that the response has the expected header value
func (h *HTTPTestHelper) AssertHeader(resp *http.Response, key, expected string) {
	h.Helper()

	actual := resp.Header.Get(key)
	if actual != expected {
		h.Errorf("Expected header %s: %s, got: %s", key, expected, actual)
	}
}

// AssertBodyContains asserts that the response body contains the expected string
func (h *HTTPTestHelper) AssertBodyContains(resp *http.Response, expected string) {
	h.Helper()

	buf := new(bytes.Buffer)
	_, err := buf.ReadFrom(resp.Body)
	if err != nil {
		h.Fatalf("Failed to read response body: %v", err)
	}

	body := buf.String()
	if !bytes.Contains([]byte(body), []byte(expected)) {
		h.Errorf("Expected body to contain %q, got: %s", expected, body)
	}
}

// MockStoryblokServer creates a mock Storyblok API server for testing
func MockStoryblokServer(responses map[string]interface{}) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path

		if response, exists := responses[path]; exists {
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(response); err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
		} else {
			w.WriteHeader(http.StatusNotFound)
			if _, err := fmt.Fprintf(w, `{"error": "Not found"}`); err != nil {
				// Error writing response, but we can't do much about it
				return
			}
		}
	}))
}

// AssertNoError is a helper to assert that there is no error
func AssertNoError(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}
}

// AssertError is a helper to assert that there is an error
func AssertError(t *testing.T, err error, expectedMessage string) {
	t.Helper()
	if err == nil {
		t.Fatalf("Expected error with message %q, got nil", expectedMessage)
	}
	if err.Error() != expectedMessage {
		t.Errorf("Expected error message %q, got %q", expectedMessage, err.Error())
	}
}

// AssertEqual is a generic helper to assert equality
func AssertEqual[T comparable](t *testing.T, expected, actual T, message string) {
	t.Helper()
	if expected != actual {
		t.Errorf("%s: expected %v, got %v", message, expected, actual)
	}
}

// AssertNotEqual is a generic helper to assert inequality
func AssertNotEqual[T comparable](t *testing.T, notExpected, actual T, message string) {
	t.Helper()
	if notExpected == actual {
		t.Errorf("%s: expected not to equal %v, but it did", message, notExpected)
	}
}
