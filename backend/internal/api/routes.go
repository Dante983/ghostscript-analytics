package api

import (
	"fmt"
	"net/http"

	"ghostscript-analytics/internal/auth"
	"ghostscript-analytics/internal/config"
	"ghostscript-analytics/internal/services"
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
	r.Use(GzipMiddleware())
	r.Use(SecurityHeadersMiddleware())
	r.Use(CacheControlMiddleware())
	r.Use(RequestSizeMiddleware(10 << 20)) // 10MB max request size
	r.Use(HealthCheckMiddleware())
	r.Use(GeneralRateLimitMiddleware())
	r.Use(JSONMiddleware())
	r.Use(ErrorHandler())

	// Initialize WebSocket manager
	wsManager := websocket.NewManager()

	// Initialize handlers
	trackingHandlers := NewTrackingHandlers()
	analyticsHandlers := NewAnalyticsHandlers()
	billingHandlers := NewBillingHandlers(cfg)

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

	// Tracking script endpoints (public) - with separate rate limiting
	trackingGroup := r.Group("/")
	trackingGroup.Use(TrackingRateLimitMiddleware())
	{
		trackingGroup.GET("/gs.js", trackingHandlers.ServeTrackingScript)
		trackingGroup.GET("/pixel.gif", trackingHandlers.TrackingPixel)
	}

	// API v1 routes with API rate limiting
	v1 := r.Group("/api/v1")
	v1.Use(APIRateLimitMiddleware())
	{
		// Public routes
		public := v1.Group("/")
		{
			// Authentication endpoints
			public.POST("/auth/register", auth.Register)
			public.POST("/auth/login", auth.Login)
			public.POST("/auth/forgot-password", auth.ForgotPassword)

			// Tracking endpoints (public - for website tracking)
			public.POST("/track/pageview", trackingHandlers.TrackPageView)
			public.POST("/track/event", trackingHandlers.TrackEvent)

			// Public billing endpoints
			public.GET("/plans", billingHandlers.GetPlans)
			public.POST("/plans/initialize", billingHandlers.InitializePlans) // Should be admin-protected in production

			// Stripe public endpoints
			public.GET("/stripe/config", billingHandlers.GetStripeConfig)
			public.POST("/stripe/webhook", billingHandlers.HandleStripeWebhook)
			public.GET("/checkout/success", billingHandlers.HandleCheckoutSuccess)

			// Temporary: Real-time analytics (public for Phase 5 demo)
			public.GET("/analytics/:websiteId/realtime", wsManager.HandleRealtimeAPI)
			public.GET("/analytics/:websiteId/hourly", wsManager.HandleHourlyStats)
			public.GET("/ws/stats", func(c *gin.Context) {
				c.JSON(http.StatusOK, wsManager.GetHubStats())
			})
		}

		// Protected routes
		protected := v1.Group("/")
		protected.Use(AuthMiddleware())
		{
			// User routes
			protected.GET("/user/profile", auth.GetProfile)
			protected.PUT("/user/profile", auth.UpdateProfile)
			protected.POST("/user/api-keys", auth.GenerateAPIKey)

			// Website routes
			protected.GET("/websites", handleGetWebsites)
			protected.POST("/websites", handleCreateWebsite)
			protected.PUT("/websites/:id", handleUpdateWebsite)
			protected.DELETE("/websites/:id", handleDeleteWebsite)

			// Enhanced Analytics routes (protected)
			protected.GET("/analytics/:websiteId/overview", analyticsHandlers.GetOverviewStats)
			protected.GET("/analytics/:websiteId/dashboard", analyticsHandlers.GetDashboardData)
			protected.GET("/analytics/:websiteId/pages", analyticsHandlers.GetPageAnalytics)
			protected.GET("/analytics/:websiteId/traffic-sources", analyticsHandlers.GetTrafficSources)
			protected.GET("/analytics/:websiteId/devices", analyticsHandlers.GetDeviceAnalytics)

			// Billing and subscription routes (protected)
			protected.GET("/subscription", billingHandlers.GetSubscription)
			protected.POST("/subscription", billingHandlers.CreateSubscription)
			protected.PUT("/subscription/upgrade", billingHandlers.UpgradeSubscription)
			protected.DELETE("/subscription", billingHandlers.CancelSubscription)
			protected.GET("/subscription/usage", billingHandlers.GetUsageLimits)
			protected.GET("/subscription/usage/history", billingHandlers.GetUsageHistory)
			protected.GET("/subscription/usage/status", billingHandlers.GetUsageStatus)
			protected.GET("/subscription/billing", billingHandlers.GetBillingInfo)

			// Stripe protected endpoints
			protected.POST("/checkout/session", billingHandlers.CreateCheckoutSession)
			protected.POST("/billing/portal", billingHandlers.CreateBillingPortalSession)
			protected.POST("/stripe/sync", billingHandlers.SyncStripeProductsAndPrices) // Admin endpoint
		}
	}

	return r
}

// Website management handlers
func handleGetWebsites(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	websiteService := services.NewWebsiteService()
	websites, err := websiteService.GetWebsites(userID.(uint))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve websites"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"websites": websites})
}

func handleCreateWebsite(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var req services.CreateWebsiteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request data", "details": err.Error()})
		return
	}

	websiteService := services.NewWebsiteService()
	website, err := websiteService.CreateWebsite(userID.(uint), req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"website": website})
}

func handleUpdateWebsite(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	websiteID := c.Param("id")
	if websiteID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Website ID is required"})
		return
	}

	var req services.UpdateWebsiteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request data", "details": err.Error()})
		return
	}

	// Convert string ID to uint
	var id uint
	if _, err := fmt.Sscanf(websiteID, "%d", &id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid website ID"})
		return
	}

	websiteService := services.NewWebsiteService()
	website, err := websiteService.UpdateWebsite(userID.(uint), id, req)
	if err != nil {
		if err.Error() == "website not found" {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		} else {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"website": website})
}

func handleDeleteWebsite(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	websiteID := c.Param("id")
	if websiteID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Website ID is required"})
		return
	}

	// Convert string ID to uint
	var id uint
	if _, err := fmt.Sscanf(websiteID, "%d", &id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid website ID"})
		return
	}

	websiteService := services.NewWebsiteService()
	if err := websiteService.DeleteWebsite(userID.(uint), id); err != nil {
		if err.Error() == "website not found" {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete website"})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Website deleted successfully"})
}

// Legacy analytics handlers - can be removed as they're now replaced by analyticsHandlers
func handleAnalyticsOverview(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Use /analytics/:websiteId/dashboard instead"})
}

// Removed - now handled by wsManager.HandleRealtimeAPI
