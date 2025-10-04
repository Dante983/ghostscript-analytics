package api

import (
	"fmt"
	"net/http"

	"clickalytic-analytics/internal/auth"
	"clickalytic-analytics/internal/config"
	"clickalytic-analytics/internal/database"
	"clickalytic-analytics/internal/services"
	"clickalytic-analytics/internal/websocket"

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
	privacyHandlers := NewPrivacyHandlers()

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"service": "clickalytic-analytics",
			"version": "1.0.0",
		})
	})

	// Migration status (public)
	r.GET("/migrations/status", func(c *gin.Context) {
		db := database.GetDB()
		if db == nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Database not available"})
			return
		}

		migrationService := database.NewMigrationService(db)
		status, err := migrationService.GetMigrationStatus()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get migration status"})
			return
		}

		c.JSON(http.StatusOK, status)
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
			public.GET("/auth/confirm-email", auth.ConfirmEmail)
			public.POST("/auth/resend-confirmation", auth.ResendConfirmationEmail)

			// Tracking endpoints (public - for website tracking)
			public.POST("/track/pageview", trackingHandlers.TrackPageView)
			public.POST("/track/event", trackingHandlers.TrackEvent)

			// Privacy endpoints (public - for visitor consent)
			public.POST("/privacy/consent", privacyHandlers.ProcessConsent)
			public.GET("/privacy/settings/:websiteId", privacyHandlers.GetPrivacySettings)
			public.GET("/privacy/policy/:websiteId", privacyHandlers.GetPrivacyPolicy)
			public.POST("/privacy/deletion-request", privacyHandlers.RequestDataDeletion)
			public.GET("/privacy/tracking-permission", privacyHandlers.CheckTrackingPermission)

			// Public billing endpoints
			public.GET("/plans", billingHandlers.GetPlans)
			public.POST("/plans/initialize", billingHandlers.InitializePlans) // Should be admin-protected in production

			// Paddle public endpoints
			public.GET("/paddle/config", billingHandlers.GetPaddleConfig)
			public.POST("/paddle/webhook", billingHandlers.HandlePaddleWebhook)
			public.POST("/paddle/sync", billingHandlers.SyncPaddleProductsAndPrices) // Admin endpoint
			public.GET("/checkout/success", billingHandlers.HandleCheckoutSuccess)

			// Temporary: Real-time analytics (public for Phase 5 demo)
			public.GET("/analytics/:websiteId/realtime", wsManager.HandleRealtimeAPI)
			public.GET("/analytics/:websiteId/hourly", wsManager.HandleHourlyStats)
			public.GET("/ws/stats", func(c *gin.Context) {
				c.JSON(http.StatusOK, wsManager.GetHubStats())
			})
		}

		// Protected routes (JWT only - user facing)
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
		}

		// Analytics routes (JWT or API key - flexible auth)
		api := v1.Group("/")
		api.Use(FlexibleAuthMiddleware())
		{
			api.GET("/analytics/:websiteId/overview", analyticsHandlers.GetOverviewStats)
			api.GET("/analytics/:websiteId/dashboard", analyticsHandlers.GetDashboardData)
			api.GET("/analytics/:websiteId/pages", analyticsHandlers.GetPageAnalytics)
			api.GET("/analytics/:websiteId/traffic-sources", analyticsHandlers.GetTrafficSources)
			api.GET("/analytics/:websiteId/devices", analyticsHandlers.GetDeviceAnalytics)
			api.GET("/analytics/:websiteId/events", analyticsHandlers.GetEventsStats)
			api.GET("/analytics/:websiteId/utm", analyticsHandlers.GetUTMAnalytics)
		}

		// Billing routes (JWT only)
		billing := v1.Group("/")
		billing.Use(AuthMiddleware())
		{
			billing.GET("/subscription", billingHandlers.GetSubscription)
			billing.POST("/subscription", billingHandlers.CreateSubscription)
			billing.PUT("/subscription/upgrade", billingHandlers.UpgradeSubscription)
			billing.DELETE("/subscription", billingHandlers.CancelSubscription)
			billing.GET("/subscription/usage", billingHandlers.GetUsageLimits)
			billing.GET("/subscription/usage/history", billingHandlers.GetUsageHistory)
			billing.GET("/subscription/usage/status", billingHandlers.GetUsageStatus)
			billing.GET("/subscription/billing", billingHandlers.GetBillingInfo)

			// Paddle protected endpoints
			billing.POST("/checkout/session", billingHandlers.CreateCheckoutSession)
			billing.POST("/billing/portal", billingHandlers.CreateBillingPortalSession)

			// Privacy management (protected)
			billing.PUT("/privacy/settings/:websiteId", privacyHandlers.UpdatePrivacySettings)
			billing.GET("/privacy/audit/:websiteId", privacyHandlers.GetPrivacyAuditLog)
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
