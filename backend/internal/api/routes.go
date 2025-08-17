package api

import (
	"net/http"

	"ghostscript-analytics/internal/config"
	"ghostscript-analytics/internal/websocket"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(cfg *config.Config) *gin.Engine {
	// Set Gin mode
	gin.SetMode(cfg.GinMode)

	r := gin.New()

	// Global middleware
	r.Use(LoggerMiddleware())
	r.Use(gin.Recovery())
	r.Use(SetupCORS(cfg))
	r.Use(JSONMiddleware())
	r.Use(ErrorHandler())

	// Initialize WebSocket manager
	wsManager := websocket.NewManager()

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"service": "ghostscript-analytics",
			"version": "1.0.0",
		})
	})

	// WebSocket endpoint
	r.GET("/ws", wsManager.HandleWebSocket)

	// API v1 routes
	v1 := r.Group("/api/v1")
	{
		// Public routes
		public := v1.Group("/")
		{
			public.POST("/auth/register", handleRegister)
			public.POST("/auth/login", handleLogin)
			public.POST("/auth/forgot-password", handleForgotPassword)

			// Temporary: Real-time analytics (public for Phase 5 demo)
			public.GET("/analytics/:websiteId/realtime", wsManager.HandleRealtimeAPI)
			public.GET("/analytics/:websiteId/hourly", wsManager.HandleHourlyStats)
			public.GET("/ws/stats", func(c *gin.Context) {
				c.JSON(http.StatusOK, wsManager.GetHubStats())
			})
		}

		// Protected routes (will be implemented in Phase 6)
		protected := v1.Group("/")
		protected.Use(AuthMiddleware())
		{
			// User routes
			protected.GET("/user/profile", handleGetProfile)
			protected.PUT("/user/profile", handleUpdateProfile)

			// Website routes
			protected.GET("/websites", handleGetWebsites)
			protected.POST("/websites", handleCreateWebsite)
			protected.PUT("/websites/:id", handleUpdateWebsite)
			protected.DELETE("/websites/:id", handleDeleteWebsite)

			// Analytics routes (protected)
			protected.GET("/analytics/:websiteId/overview", handleAnalyticsOverview)
		}
	}

	return r
}

// Placeholder handlers - we'll implement these properly later
func handleRegister(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Register endpoint - TODO"})
}

func handleLogin(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Login endpoint - TODO"})
}

func handleForgotPassword(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Forgot password endpoint - TODO"})
}

func handleGetProfile(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Get profile endpoint - TODO"})
}

func handleUpdateProfile(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Update profile endpoint - TODO"})
}

func handleGetWebsites(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Get websites endpoint - TODO"})
}

func handleCreateWebsite(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Create website endpoint - TODO"})
}

func handleUpdateWebsite(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Update website endpoint - TODO"})
}

func handleDeleteWebsite(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Delete website endpoint - TODO"})
}

func handleAnalyticsOverview(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Analytics overview endpoint - TODO"})
}

// Removed - now handled by wsManager.HandleRealtimeAPI
