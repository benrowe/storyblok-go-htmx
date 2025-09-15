package testhelpers

import (
	"fmt"
	"runtime"
	"testing"
	"time"
)

// BenchmarkSuite provides utilities for performance testing
type BenchmarkSuite struct {
	Name         string
	SetupFunc    func(*testing.B)
	TeardownFunc func(*testing.B)
	SkipSetup    bool
	SkipTeardown bool
}

// NewBenchmarkSuite creates a new benchmark suite
func NewBenchmarkSuite(name string) *BenchmarkSuite {
	return &BenchmarkSuite{
		Name: name,
	}
}

// WithSetup adds a setup function to the benchmark suite
func (bs *BenchmarkSuite) WithSetup(setup func(*testing.B)) *BenchmarkSuite {
	bs.SetupFunc = setup
	return bs
}

// WithTeardown adds a teardown function to the benchmark suite
func (bs *BenchmarkSuite) WithTeardown(teardown func(*testing.B)) *BenchmarkSuite {
	bs.TeardownFunc = teardown
	return bs
}

// Run executes a benchmark with setup and teardown
func (bs *BenchmarkSuite) Run(b *testing.B, benchFunc func(*testing.B)) {
	b.Helper()

	// Setup
	if bs.SetupFunc != nil && !bs.SkipSetup {
		bs.SetupFunc(b)
	}

	// Teardown
	if bs.TeardownFunc != nil && !bs.SkipTeardown {
		defer bs.TeardownFunc(b)
	}

	// Reset timer after setup
	b.ResetTimer()

	// Run benchmark
	benchFunc(b)
}

// MemoryBenchmark runs a benchmark and reports memory statistics
func MemoryBenchmark(b *testing.B, name string, benchFunc func(*testing.B)) {
	b.Helper()

	b.Run(name, func(b *testing.B) {
		runtime.GC() // Clean up before measuring

		var m1, m2 runtime.MemStats
		runtime.ReadMemStats(&m1)

		benchFunc(b)

		runtime.ReadMemStats(&m2)

		// Report memory usage
		b.ReportMetric(float64(m2.TotalAlloc-m1.TotalAlloc)/float64(b.N), "allocs/op")
		b.ReportMetric(float64(m2.Mallocs-m1.Mallocs)/float64(b.N), "mallocs/op")
	})
}

// TimedOperation measures the duration of an operation
func TimedOperation(name string, operation func()) time.Duration {
	start := time.Now()
	operation()
	duration := time.Since(start)

	fmt.Printf("Operation %s took: %v\n", name, duration)
	return duration
}

// BenchmarkHTTPRequest benchmarks HTTP requests
func BenchmarkHTTPRequest(b *testing.B, url string, method string) {
	b.Helper()

	suite := NewBenchmarkSuite(fmt.Sprintf("HTTP_%s_%s", method, url))

	suite.WithSetup(func(b *testing.B) {
		b.Logf("Starting HTTP benchmark for %s %s", method, url)
	})

	suite.Run(b, func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			// This would be replaced with actual HTTP client usage
			// For now it's just a placeholder
			_ = fmt.Sprintf("Request %d to %s", i, url)
		}
	})
}

// ConcurrentBenchmark runs a benchmark with multiple goroutines
func ConcurrentBenchmark(b *testing.B, name string, concurrency int, benchFunc func()) {
	b.Helper()

	b.Run(name, func(b *testing.B) {
		b.SetParallelism(concurrency)

		b.RunParallel(func(pb *testing.PB) {
			for pb.Next() {
				benchFunc()
			}
		})
	})
}

// LoadTestResult represents the results of a load test
type LoadTestResult struct {
	TotalRequests   int
	SuccessfulReqs  int
	FailedReqs      int
	TotalDuration   time.Duration
	AverageResponse time.Duration
	MinResponse     time.Duration
	MaxResponse     time.Duration
	RequestsPerSec  float64
}

// SimpleLoadTest performs a simple load test
func SimpleLoadTest(requests int, concurrency int, testFunc func() error) *LoadTestResult {
	start := time.Now()

	results := make(chan bool, requests)
	durations := make(chan time.Duration, requests)

	// Rate limiter
	rateLimiter := make(chan struct{}, concurrency)

	// Start requests
	for i := 0; i < requests; i++ {
		go func() {
			rateLimiter <- struct{}{} // Acquire

			reqStart := time.Now()
			err := testFunc()
			duration := time.Since(reqStart)

			results <- err == nil
			durations <- duration

			<-rateLimiter // Release
		}()
	}

	// Collect results
	successful := 0
	failed := 0
	minDuration := time.Hour
	maxDuration := time.Duration(0)
	totalDuration := time.Duration(0)

	for i := 0; i < requests; i++ {
		if <-results {
			successful++
		} else {
			failed++
		}

		duration := <-durations
		totalDuration += duration

		if duration < minDuration {
			minDuration = duration
		}
		if duration > maxDuration {
			maxDuration = duration
		}
	}

	elapsed := time.Since(start)

	return &LoadTestResult{
		TotalRequests:   requests,
		SuccessfulReqs:  successful,
		FailedReqs:      failed,
		TotalDuration:   elapsed,
		AverageResponse: totalDuration / time.Duration(requests),
		MinResponse:     minDuration,
		MaxResponse:     maxDuration,
		RequestsPerSec:  float64(requests) / elapsed.Seconds(),
	}
}

// PrintLoadTestResult prints the load test results in a readable format
func PrintLoadTestResult(result *LoadTestResult) {
	fmt.Printf("Load Test Results:\n")
	fmt.Printf("  Total Requests: %d\n", result.TotalRequests)
	fmt.Printf("  Successful: %d\n", result.SuccessfulReqs)
	fmt.Printf("  Failed: %d\n", result.FailedReqs)
	fmt.Printf("  Total Duration: %v\n", result.TotalDuration)
	fmt.Printf("  Average Response Time: %v\n", result.AverageResponse)
	fmt.Printf("  Min Response Time: %v\n", result.MinResponse)
	fmt.Printf("  Max Response Time: %v\n", result.MaxResponse)
	fmt.Printf("  Requests/Second: %.2f\n", result.RequestsPerSec)
	fmt.Printf("  Success Rate: %.2f%%\n", float64(result.SuccessfulReqs)/float64(result.TotalRequests)*100)
}
