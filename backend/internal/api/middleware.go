package api

import (
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"ghostscript-analytics/internal/auth"
	"ghostscript-analytics/internal/config"
	"ghostscript-analytics/internal/database"
	"ghostscript-analytics/internal/models"
	"ghostscript-analytics/internal/services"

	"github.com/gin-contrib/cors"
	"github.com/gin-contrib/gzip"
	"github.com/gin-gonic/gin"
)

// Rate limiting structuressss
type RateLimiter struct {
	requests map[string]*ClientInfo
	mu       sync.RWMutex
	maxReqs  int
	window   time.Duration
}

type ClientInfo struct {
	count     int
	resetTime time.Time
}

func NewRateLimiter(maxReqs int, window time.Duration) *RateLimiter {
	rl := &RateLimiter{
		requests: make(map[string]*ClientInfo),
		maxReqs:  maxReqs,
		window:   window,
	}

	// Clean up expired entries every minute
	go rl.cleanup()
	return rl
}

func (rl *RateLimiter) cleanup() {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		rl.mu.Lock()
		now := time.Now()
		for ip, info := range rl.requests {
			if now.After(info.resetTime) {
				delete(rl.requests, ip)
			}
		}
		rl.mu.Unlock()
	}
}

func (rl *RateLimiter) Allow(clientIP string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	info, exists := rl.requests[clientIP]

	if !exists || now.After(info.resetTime) {
		rl.requests[clientIP] = &ClientInfo{
			count:     1,
			resetTime: now.Add(rl.window),
		}
		return true
	}

	if info.count >= rl.maxReqs {
		return false
	}

	info.count++
	return true
}

// Global rate limiter instances
var (
	generalRateLimiter  *RateLimiter
	trackingRateLimiter *RateLimiter
	apiRateLimiter      *RateLimiter
)

func init() {
	// Different rate limits for different types of requests
	generalRateLimiter = NewRateLimiter(1000, time.Hour)   // 1000 requests per hour for general endpoints
	trackingRateLimiter = NewRateLimiter(10000, time.Hour) // 10000 requests per hour for tracking endpoints
	apiRateLimiter = NewRateLimiter(5000, time.Hour)       // 5000 requests per hour for API endpoints
}

func SetupCORS(cfg *config.Config) gin.HandlerFunc {
	return cors.New(cors.Config{
		AllowOriginFunc: func(origin string) bool {
			// Allow configured origins
			for _, allowedOrigin := range cfg.CORSOrigins {
				if allowedOrigin == "*" || allowedOrigin == origin {
					return true
				}
			}
			// Allow ngrok domains for testing (they all end with .ngrok.io or .ngrok-free.app)
			if strings.HasSuffix(origin, ".ngrok.io") || strings.HasSuffix(origin, ".ngrok-free.app") {
				return true
			}
			// Allow all origins for tracking endpoints in development
			if cfg.GinMode == "debug" {
				return true
			}
			return false
		},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization", "DNT", "X-Requested-With"},
		ExposeHeaders:    []string{"Content-Length", "X-RateLimit-Limit", "X-RateLimit-Remaining"},
		AllowCredentials: true, // Allow credentials for authenticated requests
		MaxAge:           12 * time.Hour,
	})
}

func GzipMiddleware() gin.HandlerFunc {
	return gzip.Gzip(gzip.DefaultCompression, gzip.WithExcludedExtensions([]string{".pdf", ".mp4", ".jpg", ".jpeg", ".png", ".gif"}))
}

func RateLimitMiddleware(limiter *RateLimiter) gin.HandlerFunc {
	return func(c *gin.Context) {
		clientIP := c.ClientIP()

		if !limiter.Allow(clientIP) {
			c.Header("X-RateLimit-Limit", fmt.Sprintf("%d", limiter.maxReqs))
			c.Header("X-RateLimit-Remaining", "0")
			c.Header("Retry-After", fmt.Sprintf("%.0f", limiter.window.Seconds()))

			c.JSON(http.StatusTooManyRequests, gin.H{
				"error":   "Rate limit exceeded",
				"message": fmt.Sprintf("Too many requests. Limit: %d per %s", limiter.maxReqs, limiter.window),
			})
			c.Abort()
			return
		}

		c.Header("X-RateLimit-Limit", fmt.Sprintf("%d", limiter.maxReqs))
		c.Next()
	}
}

func TrackingRateLimitMiddleware() gin.HandlerFunc {
	return RateLimitMiddleware(trackingRateLimiter)
}

func APIRateLimitMiddleware() gin.HandlerFunc {
	return RateLimitMiddleware(apiRateLimiter)
}

func GeneralRateLimitMiddleware() gin.HandlerFunc {
	return RateLimitMiddleware(generalRateLimiter)
}

func LoggerMiddleware() gin.HandlerFunc {
	return gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
		return fmt.Sprintf("[%s] %s - \"%s %s %s %d %s\" \"%s\" (%s)\n",
			param.TimeStamp.Format("2006/01/02 - 15:04:05"),
			param.ClientIP,
			param.Method,
			param.Path,
			param.Request.Proto,
			param.StatusCode,
			param.Latency,
			param.Request.UserAgent(),
			param.ErrorMessage,
		)
	})
}

func SecurityHeadersMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("X-XSS-Protection", "1; mode=block")
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")

		// Only add HSTS in production
		if gin.Mode() == gin.ReleaseMode {
			c.Header("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}

		c.Next()
	}
}

func CacheControlMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.Request.URL.Path

		// Cache static assets for 1 year
		if strings.HasSuffix(path, ".js") || strings.HasSuffix(path, ".css") {
			c.Header("Cache-Control", "public, max-age=31536000, immutable")
		} else if strings.HasSuffix(path, ".jpg") || strings.HasSuffix(path, ".jpeg") ||
			strings.HasSuffix(path, ".png") || strings.HasSuffix(path, ".gif") ||
			strings.HasSuffix(path, ".webp") {
			c.Header("Cache-Control", "public, max-age=2592000") // 30 days
		} else if strings.HasPrefix(path, "/api/") {
			// API responses shouldn't be cached by default
			c.Header("Cache-Control", "no-cache, no-store, must-revalidate")
			c.Header("Pragma", "no-cache")
			c.Header("Expires", "0")
		}

		c.Next()
	}
}

func JSONMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Content-Type", "application/json")
		c.Next()
	}
}

func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) > 0 {
			err := c.Errors.Last()

			switch err.Type {
			case gin.ErrorTypeBind:
				c.JSON(http.StatusBadRequest, gin.H{
					"error":   "Invalid request data",
					"message": err.Error(),
				})
			case gin.ErrorTypePublic:
				c.JSON(http.StatusInternalServerError, gin.H{
					"error":   "Internal server error",
					"message": err.Error(),
				})
			default:
				c.JSON(http.StatusInternalServerError, gin.H{
					"error": "Internal server error",
				})
			}
		}
	}
}

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header required"})
			c.Abort()
			return
		}

		if !strings.HasPrefix(authHeader, "Bearer ") {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid authorization format"})
			c.Abort()
			return
		}

		// Extract token
		token := strings.TrimPrefix(authHeader, "Bearer ")
		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Token required"})
			c.Abort()
			return
		}

		// Validate JWT token
		claims, err := auth.ValidateToken(token)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired token"})
			c.Abort()
			return
		}

		// Set user context
		c.Set("user_id", claims.UserID)
		c.Set("user_email", claims.Email)
		c.Next()
	}
}

// APIKeyMiddleware authenticates requests using API keys (Pro+ feature)
func APIKeyMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Check for API key in header (X-API-Key or Authorization: Bearer)
		apiKey := c.GetHeader("X-API-Key")
		if apiKey == "" {
			// Try Authorization header
			authHeader := c.GetHeader("Authorization")
			if strings.HasPrefix(authHeader, "Bearer ") {
				apiKey = strings.TrimPrefix(authHeader, "Bearer ")
			}
		}

		if apiKey == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "API key required. Use X-API-Key header or Authorization: Bearer"})
			c.Abort()
			return
		}

		// Validate API key format (should start with gs_live_)
		if !strings.HasPrefix(apiKey, "gs_live_") {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid API key format"})
			c.Abort()
			return
		}

		// Get key prefix for lookup
		keyPrefix := apiKey[:12] // gs_live_xxxx

		// Look up API key in database
		db := database.GetDB()
		var key models.APIKey
		if err := db.Preload("User").Where("key_prefix = ? AND is_active = ? AND deleted_at IS NULL", keyPrefix, true).First(&key).Error; err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid or inactive API key"})
			c.Abort()
			return
		}

		// Validate the full key against stored hash
		if !auth.ValidateAPIKey(apiKey, key.KeyHash) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid API key"})
			c.Abort()
			return
		}

		// Check if key is expired
		if key.ExpiresAt != nil && key.ExpiresAt.Before(time.Now()) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "API key has expired"})
			c.Abort()
			return
		}

		// Check if user has API access feature
		subscriptionService := services.NewSubscriptionService()
		subscription, err := subscriptionService.GetUserSubscription(key.UserID)
		if err != nil || subscription == nil || !subscription.Plan.FeatureAPI {
			c.JSON(http.StatusForbidden, gin.H{
				"error":            "API access requires Pro plan or higher",
				"feature":          "api_access",
				"upgrade_required": true,
			})
			c.Abort()
			return
		}

		// Update last used timestamp (async to avoid blocking)
		go func() {
			now := time.Now()
			db.Model(&key).Update("last_used_at", now)
		}()

		// Set user context
		c.Set("user_id", key.UserID)
		c.Set("user_email", key.User.Email)
		c.Set("api_key_id", key.ID)
		c.Set("auth_type", "api_key")

		c.Next()
	}
}

// FlexibleAuthMiddleware accepts either JWT token or API key
func FlexibleAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Check if X-API-Key header is present
		if c.GetHeader("X-API-Key") != "" || strings.HasPrefix(c.GetHeader("Authorization"), "Bearer gs_live_") {
			// Use API key authentication
			APIKeyMiddleware()(c)
			return
		}

		// Use JWT authentication
		AuthMiddleware()(c)
	}
}

// HealthCheckMiddleware adds health check information
func HealthCheckMiddleware() gin.HandlerFunc {
	startTime := time.Now()

	return func(c *gin.Context) {
		if c.Request.URL.Path == "/health" {
			// Check database connections
			dbStatus := "ok"
			var dbError string

			// Check MySQL
			db := database.GetDB()
			if db != nil {
				sqlDB, err := db.DB()
				if err != nil || sqlDB.Ping() != nil {
					dbStatus = "error"
					dbError = "MySQL connection failed"
				}
			}

			// Check ClickHouse
			ch := database.GetClickHouseClient()
			if ch != nil {
				if err := ch.Client.Ping(c.Request.Context()); err != nil {
					dbStatus = "error"
					if dbError == "" {
						dbError = "ClickHouse connection failed"
					} else {
						dbError += ", ClickHouse connection failed"
					}
				}
			}

			uptime := time.Since(startTime)
			status := http.StatusOK
			if dbStatus != "ok" {
				status = http.StatusServiceUnavailable
			}

			c.JSON(status, gin.H{
				"status":    dbStatus,
				"service":   "ghostscript-analytics",
				"version":   "1.0.0",
				"uptime":    uptime.String(),
				"timestamp": time.Now().Unix(),
				"error":     dbError,
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// RequestSizeMiddleware limits request body size
func RequestSizeMiddleware(maxSize int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.ContentLength > maxSize {
			c.JSON(http.StatusRequestEntityTooLarge, gin.H{
				"error":   "Request too large",
				"message": fmt.Sprintf("Request body must be less than %d bytes", maxSize),
			})
			c.Abort()
			return
		}

		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxSize)
		c.Next()
	}
}
