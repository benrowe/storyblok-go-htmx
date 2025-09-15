package testhelpers

import (
	"net/http"
	"os"
	"testing"
)

func TestTestConfig(t *testing.T) {
	cfg := TestConfig()

	if cfg.Env != "test" {
		t.Errorf("Expected Env to be 'test', got '%s'", cfg.Env)
	}

	if cfg.Storyblok.APIToken != "test_token_12345" {
		t.Errorf("Expected APIToken to be 'test_token_12345', got '%s'", cfg.Storyblok.APIToken)
	}

	if cfg.SyncOnStartup != false {
		t.Errorf("Expected SyncOnStartup to be false for tests")
	}
}

func TestSetTestEnv(t *testing.T) {
	// Store original values
	originalEnv := os.Getenv("ENV")
	originalToken := os.Getenv("STORYBLOK_API_TOKEN")

	// Use the test helper
	cleanup := SetTestEnv(t)

	// Verify test values are set
	if os.Getenv("ENV") != "test" {
		t.Errorf("Expected ENV to be 'test', got '%s'", os.Getenv("ENV"))
	}

	if os.Getenv("STORYBLOK_API_TOKEN") != "test_token_12345" {
		t.Errorf("Expected STORYBLOK_API_TOKEN to be 'test_token_12345', got '%s'", os.Getenv("STORYBLOK_API_TOKEN"))
	}

	// Cleanup
	cleanup()

	// Verify original values are restored
	if os.Getenv("ENV") != originalEnv {
		t.Errorf("Expected ENV to be restored to '%s', got '%s'", originalEnv, os.Getenv("ENV"))
	}

	if os.Getenv("STORYBLOK_API_TOKEN") != originalToken {
		t.Errorf("Expected STORYBLOK_API_TOKEN to be restored to '%s', got '%s'", originalToken, os.Getenv("STORYBLOK_API_TOKEN"))
	}
}

func TestHTTPTestHelper(t *testing.T) {
	// Create a simple handler
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/test":
			w.Header().Set("X-Test", "success")
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("Hello, test!"))
		case "/json":
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"message": "success"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	// Create test helper
	helper := NewHTTPTestHelper(t, handler)
	defer helper.Close()

	// Test GET request
	resp := helper.Get("/test")
	defer resp.Body.Close()
	helper.AssertStatusCode(resp, http.StatusOK)
	helper.AssertHeader(resp, "X-Test", "success")
	helper.AssertBodyContains(resp, "Hello, test!")

	// Test JSON response
	resp2 := helper.Get("/json")
	defer resp2.Body.Close()
	helper.AssertStatusCode(resp2, http.StatusOK)
	helper.AssertHeader(resp2, "Content-Type", "application/json")
	helper.AssertBodyContains(resp2, "success")
}

func TestMockStoryblokServer(t *testing.T) {
	responses := map[string]interface{}{
		"/api/v2/cdn/stories": map[string]interface{}{
			"stories": []map[string]interface{}{
				{"id": 123, "name": "test-story"},
			},
		},
	}

	server := MockStoryblokServer(responses)
	defer server.Close()

	// Test valid endpoint
	resp, err := http.Get(server.URL + "/api/v2/cdn/stories")
	if err != nil {
		t.Fatalf("Failed to make request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}

	// Test invalid endpoint
	resp2, err := http.Get(server.URL + "/invalid")
	if err != nil {
		t.Fatalf("Failed to make request: %v", err)
	}
	defer resp2.Body.Close()

	if resp2.StatusCode != http.StatusNotFound {
		t.Errorf("Expected status 404, got %d", resp2.StatusCode)
	}
}

func TestAssertHelpers(t *testing.T) {
	t.Run("AssertNoError", func(t *testing.T) {
		// This should not fail
		AssertNoError(t, nil)

		// We can't easily test the failure case without causing the test to fail
	})

	t.Run("AssertEqual", func(t *testing.T) {
		AssertEqual(t, "hello", "hello", "Strings should be equal")
		AssertEqual(t, 42, 42, "Integers should be equal")

		// We can't easily test the failure case without causing the test to fail
	})

	t.Run("AssertNotEqual", func(t *testing.T) {
		AssertNotEqual(t, "hello", "world", "Strings should not be equal")
		AssertNotEqual(t, 42, 24, "Integers should not be equal")

		// We can't easily test the failure case without causing the test to fail
	})
}
