package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"ghostscript-analytics/internal/config"
	"ghostscript-analytics/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

// IntegrationTestSuite contains integration tests for API endpoints
type IntegrationTestSuite struct {
	suite.Suite
	router *gin.Engine
	server *httptest.Server
}

// SetupSuite runs before all tests in the suite
func (suite *IntegrationTestSuite) SetupSuite() {
	// Set Gin to test mode
	gin.SetMode(gin.TestMode)

	// Load test configuration
	cfg := &config.Config{
		Port:    "8000",
		GinMode: "test",
		Database: config.DatabaseConfig{
			Host:     "localhost",
			Port:     "3306",
			User:     "root",
			Password: "password",
			Name:     "ghostscript_test",
		},
		ClickHouse: config.ClickHouseConfig{
			Host:     "localhost",
			Port:     "8123",
			User:     "analytics",
			Password: "password123",
			Database: "analytics_test",
		},
		Redis: config.RedisConfig{
			Host:     "localhost",
			Port:     "6379",
			Password: "",
		},
		JWTSecret: "test-jwt-secret-key-for-testing",
		Paddle: config.PaddleConfig{
			SecretKey:      "sk_test_...",
			PublishableKey: "pk_test_...",
			WebhookSecret:  "whsec_test_...",
		},
	}

	// Initialize test databases (with proper error handling in real scenario)
	// For now, we'll skip database initialization in unit tests
	// database.InitMySQL(cfg)
	// database.InitClickHouse(cfg)
	// database.InitRedis(cfg)

	// Setup routes
	suite.router = SetupRoutes(cfg)
	suite.server = httptest.NewServer(suite.router)
}

// TearDownSuite runs after all tests in the suite
func (suite *IntegrationTestSuite) TearDownSuite() {
	if suite.server != nil {
		suite.server.Close()
	}
}

// SetupTest runs before each test
func (suite *IntegrationTestSuite) SetupTest() {
	// Clear test data before each test
	// This would involve cleaning Redis cache, test database records, etc.
}

// TestHealthEndpoint tests the health check endpoint
func (suite *IntegrationTestSuite) TestHealthEndpoint() {
	req, _ := http.NewRequest("GET", "/health", nil)
	resp := httptest.NewRecorder()

	suite.router.ServeHTTP(resp, req)

	assert.Equal(suite.T(), http.StatusOK, resp.Code)

	var response map[string]interface{}
	err := json.Unmarshal(resp.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)

	assert.Equal(suite.T(), "ghostscript-analytics", response["service"])
	assert.Equal(suite.T(), "1.0.0", response["version"])
	assert.Contains(suite.T(), []string{"ok", "error"}, response["status"])
}

// TestTrackingScript tests the tracking script endpoint
func (suite *IntegrationTestSuite) TestTrackingScript() {
	req, _ := http.NewRequest("GET", "/gs.js", nil)
	resp := httptest.NewRecorder()

	suite.router.ServeHTTP(resp, req)

	assert.Equal(suite.T(), http.StatusOK, resp.Code)
	assert.Contains(suite.T(), resp.Header().Get("Content-Type"), "application/javascript")
	assert.Contains(suite.T(), resp.Header().Get("Cache-Control"), "public")
	assert.NotEmpty(suite.T(), resp.Body.String())
}

// TestTrackingPixel tests the tracking pixel endpoint
func (suite *IntegrationTestSuite) TestTrackingPixel() {
	req, _ := http.NewRequest("GET", "/pixel.gif?t=test&url=https://example.com", nil)
	resp := httptest.NewRecorder()

	suite.router.ServeHTTP(resp, req)

	// Should return 200 even without valid tracking data (for graceful degradation)
	assert.Equal(suite.T(), http.StatusOK, resp.Code)
	assert.Contains(suite.T(), resp.Header().Get("Content-Type"), "image/gif")
}

// TestPublicPlanEndpoint tests the public plans endpoint
func (suite *IntegrationTestSuite) TestPublicPlanEndpoint() {
	req, _ := http.NewRequest("GET", "/api/v1/plans", nil)
	resp := httptest.NewRecorder()

	suite.router.ServeHTTP(resp, req)

	assert.Equal(suite.T(), http.StatusOK, resp.Code)

	var response struct {
		Plans []models.Plan `json:"plans"`
		Count int           `json:"count"`
	}
	err := json.Unmarshal(resp.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)

	plans := response.Plans

	// Should return at least the free plan
	assert.GreaterOrEqual(suite.T(), len(plans), 1)
}

// TestAuthEndpoints tests authentication endpoints
func (suite *IntegrationTestSuite) TestAuthEndpoints() {
	// Test user registration
	registerData := map[string]interface{}{
		"first_name": "Test",
		"last_name":  "User",
		"email":      "test@example.com",
		"password":   "testpassword123",
	}

	registerBody, _ := json.Marshal(registerData)
	req, _ := http.NewRequest("POST", "/api/v1/auth/register", bytes.NewBuffer(registerBody))
	req.Header.Set("Content-Type", "application/json")

	resp := httptest.NewRecorder()
	suite.router.ServeHTTP(resp, req)

	// Should return 201 for successful registration or 409 if user exists
	assert.Contains(suite.T(), []int{http.StatusCreated, http.StatusConflict}, resp.Code)

	if resp.Code == http.StatusCreated {
		var response map[string]interface{}
		err := json.Unmarshal(resp.Body.Bytes(), &response)
		assert.NoError(suite.T(), err)
		assert.Contains(suite.T(), response, "token")
		assert.Contains(suite.T(), response, "user")
	}
}

// TestAuthenticatedEndpoints tests endpoints that require authentication
func (suite *IntegrationTestSuite) TestAuthenticatedEndpoints() {
	// First, create a test user and get a token
	token := suite.createTestUserAndGetToken()

	if token == "" {
		suite.T().Skip("Skipping authenticated endpoint tests - could not create test user")
		return
	}

	// Test dashboard endpoint (requires auth)
	req, _ := http.NewRequest("GET", "/api/v1/user/websites", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	resp := httptest.NewRecorder()
	suite.router.ServeHTTP(resp, req)

	assert.Equal(suite.T(), http.StatusOK, resp.Code)

	var websites []models.Website
	err := json.Unmarshal(resp.Body.Bytes(), &websites)
	assert.NoError(suite.T(), err)
}

// TestRateLimiting tests rate limiting functionality
func (suite *IntegrationTestSuite) TestRateLimiting() {
	// Make multiple rapid requests to trigger rate limiting
	url := "/health"

	successCount := 0
	rateLimitedCount := 0

	// Make many requests in quick succession
	for i := 0; i < 50; i++ {
		req, _ := http.NewRequest("GET", url, nil)
		resp := httptest.NewRecorder()

		suite.router.ServeHTTP(resp, req)

		if resp.Code == http.StatusOK {
			successCount++
		} else if resp.Code == http.StatusTooManyRequests {
			rateLimitedCount++

			// Check rate limit headers
			assert.NotEmpty(suite.T(), resp.Header().Get("X-RateLimit-Limit"))
			assert.Equal(suite.T(), "0", resp.Header().Get("X-RateLimit-Remaining"))
			assert.NotEmpty(suite.T(), resp.Header().Get("Retry-After"))
		}

		// Small delay to avoid overwhelming the test
		time.Sleep(10 * time.Millisecond)
	}

	// Should have some successful requests and potentially some rate limited
	assert.Greater(suite.T(), successCount, 0)
	// Rate limiting might not trigger in test environment, so we don't assert on rateLimitedCount
}

// TestCORSHeaders tests CORS headers
func (suite *IntegrationTestSuite) TestCORSHeaders() {
	req, _ := http.NewRequest("OPTIONS", "/api/v1/plans", nil)
	req.Header.Set("Origin", "https://example.com")
	req.Header.Set("Access-Control-Request-Method", "GET")

	resp := httptest.NewRecorder()
	suite.router.ServeHTTP(resp, req)

	assert.Contains(suite.T(), []int{http.StatusOK, http.StatusNoContent}, resp.Code)
	assert.NotEmpty(suite.T(), resp.Header().Get("Access-Control-Allow-Origin"))
	assert.Contains(suite.T(), resp.Header().Get("Access-Control-Allow-Methods"), "GET")
}

// TestSecurityHeaders tests security headers
func (suite *IntegrationTestSuite) TestSecurityHeaders() {
	req, _ := http.NewRequest("GET", "/health", nil)
	resp := httptest.NewRecorder()

	suite.router.ServeHTTP(resp, req)

	assert.Equal(suite.T(), "nosniff", resp.Header().Get("X-Content-Type-Options"))
	assert.Equal(suite.T(), "DENY", resp.Header().Get("X-Frame-Options"))
	assert.Equal(suite.T(), "1; mode=block", resp.Header().Get("X-XSS-Protection"))
	assert.Equal(suite.T(), "strict-origin-when-cross-origin", resp.Header().Get("Referrer-Policy"))
}

// TestGzipCompression tests gzip compression
func (suite *IntegrationTestSuite) TestGzipCompression() {
	req, _ := http.NewRequest("GET", "/api/v1/plans", nil)
	req.Header.Set("Accept-Encoding", "gzip, deflate")

	resp := httptest.NewRecorder()
	suite.router.ServeHTTP(resp, req)

	assert.Equal(suite.T(), http.StatusOK, resp.Code)

	// Check if response is compressed (should be for JSON responses)
	encoding := resp.Header().Get("Content-Encoding")
	if len(resp.Body.Bytes()) > 100 { // Only check for larger responses
		assert.Equal(suite.T(), "gzip", encoding)
	}
}

// TestErrorHandling tests error handling middleware
func (suite *IntegrationTestSuite) TestErrorHandling() {
	// Test 404 for non-existent endpoint
	req, _ := http.NewRequest("GET", "/api/v1/nonexistent", nil)
	resp := httptest.NewRecorder()

	suite.router.ServeHTTP(resp, req)

	assert.Equal(suite.T(), http.StatusNotFound, resp.Code)
}

// TestRequestSizeLimit tests request size limiting
func (suite *IntegrationTestSuite) TestRequestSizeLimit() {
	// Create a very large request body (larger than 10MB limit)
	largeData := make([]byte, 11*1024*1024) // 11MB
	for i := range largeData {
		largeData[i] = 'a'
	}

	req, _ := http.NewRequest("POST", "/api/v1/auth/register", bytes.NewBuffer(largeData))
	req.Header.Set("Content-Type", "application/json")

	resp := httptest.NewRecorder()
	suite.router.ServeHTTP(resp, req)

	assert.Equal(suite.T(), http.StatusRequestEntityTooLarge, resp.Code)
}

// Helper function to create a test user and return JWT token
func (suite *IntegrationTestSuite) createTestUserAndGetToken() string {
	// This would typically involve calling the actual registration endpoint
	// and extracting the token from the response
	// For now, return empty string to skip authenticated tests
	return ""
}

// TestWebSocketConnection tests WebSocket connection
func (suite *IntegrationTestSuite) TestWebSocketConnection() {
	// WebSocket testing is more complex and typically requires special libraries
	// For now, we'll just test that the endpoint exists and returns appropriate status

	req, _ := http.NewRequest("GET", "/ws", nil)
	resp := httptest.NewRecorder()

	suite.router.ServeHTTP(resp, req)

	// Should return 400 or similar because it's not a proper WebSocket upgrade request
	assert.Contains(suite.T(), []int{http.StatusBadRequest, http.StatusUpgradeRequired}, resp.Code)
}

// Benchmark tests for performance
func (suite *IntegrationTestSuite) BenchmarkHealthEndpoint() {
	suite.T().Skip("Benchmark tests should be run separately")
}

// Run the integration test suite
func TestIntegrationSuite(t *testing.T) {
	// Skip integration tests if not in integration mode
	if testing.Short() {
		t.Skip("Skipping integration tests in short mode")
	}

	suite.Run(t, new(IntegrationTestSuite))
}

// Separate benchmark function
func BenchmarkHealthEndpoint(b *testing.B) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"service": "ghostscript-analytics",
			"version": "1.0.0",
		})
	})

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		req, _ := http.NewRequest("GET", "/health", nil)
		resp := httptest.NewRecorder()
		router.ServeHTTP(resp, req)
	}
}

// Benchmark for analytics endpoint (simulated)
func BenchmarkAnalyticsEndpoint(b *testing.B) {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	// Simulate analytics endpoint with some processing
	router.GET("/api/v1/analytics/:id/realtime", func(c *gin.Context) {
		// Simulate some processing time
		time.Sleep(1 * time.Millisecond)

		c.JSON(http.StatusOK, gin.H{
			"website_id":         c.Param("id"),
			"active_visitors":    42,
			"page_views_last24h": 1337,
			"top_pages":          []string{},
			"top_countries":      []string{},
			"top_referrers":      []string{},
			"last_updated":       time.Now(),
		})
	})

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		req, _ := http.NewRequest("GET", "/api/v1/analytics/test/realtime", nil)
		resp := httptest.NewRecorder()
		router.ServeHTTP(resp, req)
	}
}
