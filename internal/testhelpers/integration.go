// Package testhelpers provides integration test utilities
package testhelpers

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/benrowe/storyblok-go-htmx/internal/config"
)

// IntegrationTestSuite provides a framework for integration tests
type IntegrationTestSuite struct {
	Config       *config.Config
	HTTPClient   *http.Client
	MockServers  map[string]string // Service name -> URL mapping
	TestTimeout  time.Duration
	SkipCleanup  bool
	cleanupFuncs []func()
}

// NewIntegrationTestSuite creates a new integration test suite
func NewIntegrationTestSuite(t *testing.T) *IntegrationTestSuite {
	t.Helper()

	// Skip integration tests if not enabled
	if testing.Short() {
		t.Skip("Skipping integration tests in short mode")
	}

	suite := &IntegrationTestSuite{
		Config: TestConfig(),
		HTTPClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		MockServers: make(map[string]string),
		TestTimeout: 30 * time.Second,
		SkipCleanup: false,
	}

	// Set up test environment
	cleanup := SetTestEnv(t)
	suite.AddCleanup(cleanup)

	return suite
}

// AddCleanup adds a cleanup function to be called when the suite is closed
func (s *IntegrationTestSuite) AddCleanup(cleanup func()) {
	s.cleanupFuncs = append(s.cleanupFuncs, cleanup)
}

// Close cleans up the test suite
func (s *IntegrationTestSuite) Close() {
	if s.SkipCleanup {
		return
	}

	// Run cleanup functions in reverse order
	for i := len(s.cleanupFuncs) - 1; i >= 0; i-- {
		s.cleanupFuncs[i]()
	}
}

// WithTimeout creates a context with the test timeout
func (s *IntegrationTestSuite) WithTimeout() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), s.TestTimeout)
}

// StartMockStoryblok starts a mock Storyblok API server
func (s *IntegrationTestSuite) StartMockStoryblok(responses map[string]interface{}) {
	server := MockStoryblokServer(responses)
	s.MockServers["storyblok"] = server.URL

	s.AddCleanup(func() {
		server.Close()
	})
}

// GetMockURL returns the URL for a mock server
func (s *IntegrationTestSuite) GetMockURL(serviceName string) (string, bool) {
	url, exists := s.MockServers[serviceName]
	return url, exists
}

// WaitForCondition waits for a condition to be true or times out
func (s *IntegrationTestSuite) WaitForCondition(t *testing.T, condition func() bool, timeout time.Duration, message string) {
	t.Helper()

	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if condition() {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}

	t.Fatalf("Condition not met within timeout: %s", message)
}

// Eventually runs a test function repeatedly until it passes or times out
func (s *IntegrationTestSuite) Eventually(t *testing.T, testFunc func() error, timeout time.Duration, message string) {
	t.Helper()

	deadline := time.Now().Add(timeout)
	var lastErr error

	for time.Now().Before(deadline) {
		if err := testFunc(); err == nil {
			return
		} else {
			lastErr = err
		}
		time.Sleep(100 * time.Millisecond)
	}

	t.Fatalf("%s - Last error: %v", message, lastErr)
}

// TestData provides common test data structures
type TestData struct {
	StoryblokStories []StoryblokStory
	TestPages        []TestPage
}

// StoryblokStory represents a test Storyblok story
type StoryblokStory struct {
	ID          int                    `json:"id"`
	Name        string                 `json:"name"`
	Slug        string                 `json:"slug"`
	FullSlug    string                 `json:"full_slug"`
	Content     map[string]interface{} `json:"content"`
	IsStartpage bool                   `json:"is_startpage"`
	Position    int                    `json:"position"`
}

// TestPage represents a test web page
type TestPage struct {
	URL          string
	ExpectedCode int
	Contains     []string
	Headers      map[string]string
}

// DefaultTestData returns a set of common test data
func DefaultTestData() *TestData {
	return &TestData{
		StoryblokStories: []StoryblokStory{
			{
				ID:       1,
				Name:     "Home",
				Slug:     "home",
				FullSlug: "home",
				Content: map[string]interface{}{
					"component": "page",
					"title":     "Welcome to our site",
					"body":      "This is the home page",
				},
				IsStartpage: true,
				Position:    0,
			},
			{
				ID:       2,
				Name:     "About",
				Slug:     "about",
				FullSlug: "about",
				Content: map[string]interface{}{
					"component": "page",
					"title":     "About Us",
					"body":      "Learn more about our company",
				},
				IsStartpage: false,
				Position:    1,
			},
		},
		TestPages: []TestPage{
			{
				URL:          "/",
				ExpectedCode: http.StatusOK,
				Contains:     []string{"Welcome to our site"},
				Headers: map[string]string{
					"Content-Type": "text/html",
				},
			},
			{
				URL:          "/about",
				ExpectedCode: http.StatusOK,
				Contains:     []string{"About Us"},
				Headers: map[string]string{
					"Content-Type": "text/html",
				},
			},
		},
	}
}

// SetupStoryblokMockResponses creates mock responses for Storyblok API
func (td *TestData) SetupStoryblokMockResponses() map[string]interface{} {
	responses := make(map[string]interface{})

	// Stories endpoint
	responses["/cdn/stories"] = map[string]interface{}{
		"stories": td.StoryblokStories,
	}

	// Individual story endpoints
	for _, story := range td.StoryblokStories {
		path := fmt.Sprintf("/cdn/stories/%s", story.FullSlug)
		responses[path] = map[string]interface{}{
			"story": story,
		}
	}

	return responses
}

// RunTestSuite is a helper to run a complete integration test suite
func RunTestSuite(t *testing.T, setupFunc func(*IntegrationTestSuite) error, tests []func(*testing.T, *IntegrationTestSuite)) {
	t.Helper()

	suite := NewIntegrationTestSuite(t)
	defer suite.Close()

	// Run setup
	if setupFunc != nil {
		if err := setupFunc(suite); err != nil {
			t.Fatalf("Setup failed: %v", err)
		}
	}

	// Run tests
	for i, test := range tests {
		t.Run(fmt.Sprintf("Test_%d", i+1), func(t *testing.T) {
			test(t, suite)
		})
	}
}
