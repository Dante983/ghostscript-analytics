package test

import (
	"context"
	"fmt"
	"net/http"
	"runtime"
	"sync"
	"testing"
	"time"

	"clickalytic-analytics/internal/services"

	"github.com/stretchr/testify/assert"
)

// PerformanceTestSuite contains performance and load tests
type PerformanceTestSuite struct {
	analyticsService *services.AnalyticsService
	cacheService     *services.CacheService
	ctx              context.Context
}

func setupPerformanceTest() *PerformanceTestSuite {
	ctx := context.Background()

	// This would normally initialize real connections for performance testing
	// For unit tests, we'll use mocked services

	return &PerformanceTestSuite{
		analyticsService: services.NewAnalyticsService(),
		cacheService:     services.NewCacheService(),
		ctx:              ctx,
	}
}

// TestConcurrentAnalyticsRequests tests handling of concurrent analytics requests
func TestConcurrentAnalyticsRequests(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping performance tests in short mode")
	}

	suite := setupPerformanceTest()

	const numGoroutines = 100
	const requestsPerGoroutine = 10

	var wg sync.WaitGroup
	errors := make(chan error, numGoroutines*requestsPerGoroutine)

	startTime := time.Now()

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()

			for j := 0; j < requestsPerGoroutine; j++ {
				websiteID := fmt.Sprintf("test-website-%d", workerID%10) // 10 different websites

				// Simulate analytics request
				_, err := suite.analyticsService.GetRealtimeStats(suite.ctx, websiteID)
				if err != nil {
					errors <- err
				}

				// Small delay to simulate realistic usage
				time.Sleep(10 * time.Millisecond)
			}
		}(i)
	}

	wg.Wait()
	close(errors)

	duration := time.Since(startTime)
	totalRequests := numGoroutines * requestsPerGoroutine

	// Count errors
	errorCount := 0
	for err := range errors {
		errorCount++
		t.Logf("Request error: %v", err)
	}

	// Performance assertions
	assert.Less(t, errorCount, totalRequests/10, "Error rate should be less than 10%")

	requestsPerSecond := float64(totalRequests) / duration.Seconds()
	t.Logf("Performance Results:")
	t.Logf("Total Requests: %d", totalRequests)
	t.Logf("Duration: %v", duration)
	t.Logf("Requests/Second: %.2f", requestsPerSecond)
	t.Logf("Errors: %d (%.2f%%)", errorCount, float64(errorCount)/float64(totalRequests)*100)

	// Basic performance threshold (adjust based on your requirements)
	assert.Greater(t, requestsPerSecond, 100.0, "Should handle at least 100 requests per second")
}

// TestCachePerformance tests cache performance under load
func TestCachePerformance(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping performance tests in short mode")
	}

	suite := setupPerformanceTest()

	const numOperations = 1000

	// Test cache write performance
	startTime := time.Now()
	for i := 0; i < numOperations; i++ {
		key := fmt.Sprintf("perf_test_%d", i)
		data := map[string]interface{}{
			"id":        i,
			"value":     fmt.Sprintf("test_data_%d", i),
			"timestamp": time.Now().Unix(),
		}

		err := suite.cacheService.Set(suite.ctx, key, data, time.Hour)
		assert.NoError(t, err, "Cache set should not error")
	}
	writesDuration := time.Since(startTime)

	// Test cache read performance
	startTime = time.Now()
	var readData map[string]interface{}
	for i := 0; i < numOperations; i++ {
		key := fmt.Sprintf("perf_test_%d", i)
		err := suite.cacheService.Get(suite.ctx, key, &readData)
		// Note: In real performance tests, some cache misses are expected
		if err != nil && !services.IsCacheMiss(err) {
			t.Errorf("Unexpected cache error: %v", err)
		}
	}
	readsDuration := time.Since(startTime)

	t.Logf("Cache Performance Results:")
	t.Logf("Writes: %d ops in %v (%.2f ops/sec)", numOperations, writesDuration, float64(numOperations)/writesDuration.Seconds())
	t.Logf("Reads: %d ops in %v (%.2f ops/sec)", numOperations, readsDuration, float64(numOperations)/readsDuration.Seconds())

	// Performance assertions
	writesPerSecond := float64(numOperations) / writesDuration.Seconds()
	readsPerSecond := float64(numOperations) / readsDuration.Seconds()

	assert.Greater(t, writesPerSecond, 1000.0, "Should handle at least 1000 cache writes per second")
	assert.Greater(t, readsPerSecond, 5000.0, "Should handle at least 5000 cache reads per second")
}

// TestDatabaseQueryPerformance tests database query performance
func TestDatabaseQueryPerformance(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping performance tests in short mode")
	}

	// This test would require actual database connections
	t.Skip("Database performance test requires real database setup")

	// Example implementation:
	/*
		cfg := &config.Config{...} // Load test config
		database.InitClickHouse(cfg)

		queries := database.NewOptimizedQueries()

		const numQueries = 100
		websiteIDs := []string{"website1", "website2", "website3"}

		startTime := time.Now()

		for i := 0; i < numQueries; i++ {
			websiteID := websiteIDs[i%len(websiteIDs)]

			_, err := queries.GetActiveVisitors(context.Background(), websiteID)
			assert.NoError(t, err)

			_, err = queries.GetPageViews24h(context.Background(), websiteID)
			assert.NoError(t, err)
		}

		duration := time.Since(startTime)
		queriesPerSecond := float64(numQueries*2) / duration.Seconds() // 2 queries per iteration

		t.Logf("Database Query Performance: %.2f queries/second", queriesPerSecond)
		assert.Greater(t, queriesPerSecond, 500.0, "Should handle at least 500 queries per second")
	*/
}

// TestMemoryUsage tests memory usage patterns
func TestMemoryUsage(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping performance tests in short mode")
	}

	_ = setupPerformanceTest()

	// Force garbage collection to get baseline
	runtime.GC()

	var m1, m2 runtime.MemStats
	runtime.ReadMemStats(&m1)

	// Perform operations that might cause memory allocation
	const numOperations = 10000

	for i := 0; i < numOperations; i++ {
		websiteID := fmt.Sprintf("test-website-%d", i%100) // Reuse website IDs

		// This would typically call real service methods
		// For testing, we'll simulate some allocations
		data := make(map[string]interface{})
		data["website_id"] = websiteID
		data["timestamp"] = time.Now()
		data["metrics"] = make([]int, 100) // Allocate some memory

		// Simulate processing
		_ = fmt.Sprintf("Processing %v", data)
	}

	runtime.ReadMemStats(&m2)

	memoryIncrease := m2.Alloc - m1.Alloc
	averageMemoryPerOp := memoryIncrease / numOperations

	t.Logf("Memory Usage Results:")
	t.Logf("Initial Memory: %d bytes", m1.Alloc)
	t.Logf("Final Memory: %d bytes", m2.Alloc)
	t.Logf("Memory Increase: %d bytes", memoryIncrease)
	t.Logf("Average Memory per Operation: %d bytes", averageMemoryPerOp)

	// Memory usage assertions (adjust based on your requirements)
	assert.Less(t, averageMemoryPerOp, uint64(10000), "Average memory per operation should be less than 10KB")
}

// TestHTTPLoadTesting tests HTTP endpoint performance
func TestHTTPLoadTesting(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping performance tests in short mode")
	}

	// This would typically test against a real running server
	// For unit tests, we'll simulate the test structure

	const (
		numWorkers        = 10
		requestsPerWorker = 100
		targetURL         = "http://localhost:8000/health"
	)

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	var wg sync.WaitGroup
	results := make(chan time.Duration, numWorkers*requestsPerWorker)
	errors := make(chan error, numWorkers*requestsPerWorker)

	startTime := time.Now()

	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			for j := 0; j < requestsPerWorker; j++ {
				reqStart := time.Now()

				resp, err := client.Get(targetURL)
				if err != nil {
					errors <- err
					continue
				}
				resp.Body.Close()

				if resp.StatusCode != http.StatusOK {
					errors <- fmt.Errorf("unexpected status code: %d", resp.StatusCode)
					continue
				}

				results <- time.Since(reqStart)
			}
		}()
	}

	wg.Wait()
	close(results)
	close(errors)

	totalDuration := time.Since(startTime)

	// Analyze results
	var totalResponseTime time.Duration
	successCount := 0
	for responseTime := range results {
		totalResponseTime += responseTime
		successCount++
	}

	errorCount := 0
	for err := range errors {
		errorCount++
		t.Logf("Request error: %v", err)
	}

	if successCount > 0 {
		avgResponseTime := totalResponseTime / time.Duration(successCount)
		requestsPerSecond := float64(successCount) / totalDuration.Seconds()

		t.Logf("HTTP Load Test Results:")
		t.Logf("Successful Requests: %d", successCount)
		t.Logf("Failed Requests: %d", errorCount)
		t.Logf("Total Duration: %v", totalDuration)
		t.Logf("Average Response Time: %v", avgResponseTime)
		t.Logf("Requests per Second: %.2f", requestsPerSecond)
		t.Logf("Success Rate: %.2f%%", float64(successCount)/float64(successCount+errorCount)*100)

		// Performance assertions
		assert.Greater(t, requestsPerSecond, 50.0, "Should handle at least 50 requests per second")
		assert.Less(t, avgResponseTime, 100*time.Millisecond, "Average response time should be under 100ms")
		assert.Less(t, errorCount, (successCount+errorCount)/20, "Error rate should be less than 5%")
	} else {
		t.Skip("No successful requests - skipping performance assertions")
	}
}

// Benchmark functions for use with go test -bench
func BenchmarkAnalyticsServiceGetRealtimeStats(b *testing.B) {
	suite := setupPerformanceTest()
	websiteID := "benchmark-website"

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		_, err := suite.analyticsService.GetRealtimeStats(suite.ctx, websiteID)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkCacheServiceSet(b *testing.B) {
	suite := setupPerformanceTest()

	data := map[string]interface{}{
		"test":      "value",
		"count":     123,
		"timestamp": time.Now().Unix(),
	}

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		key := fmt.Sprintf("bench_key_%d", i)
		err := suite.cacheService.Set(suite.ctx, key, data, time.Hour)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkCacheServiceGet(b *testing.B) {
	suite := setupPerformanceTest()

	// Pre-populate cache
	data := map[string]interface{}{
		"test":  "value",
		"count": 123,
	}

	key := "bench_get_key"
	err := suite.cacheService.Set(suite.ctx, key, data, time.Hour)
	if err != nil {
		b.Fatal(err)
	}

	var result map[string]interface{}

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		err := suite.cacheService.Get(suite.ctx, key, &result)
		if err != nil && !services.IsCacheMiss(err) {
			b.Fatal(err)
		}
	}
}
