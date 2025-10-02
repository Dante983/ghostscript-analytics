package api

import (
	"net/http"
	"time"

	"ghostscript-analytics/internal/services"

	"github.com/gin-gonic/gin"
)

// AnalyticsHandlers contains all analytics-related HTTP handlers
type AnalyticsHandlers struct {
	advancedAnalyticsService *services.AdvancedAnalyticsService
	analyticsService         *services.AnalyticsService
	subscriptionService      *services.SubscriptionService
}

// NewAnalyticsHandlers creates a new instance of analytics handlers
func NewAnalyticsHandlers() *AnalyticsHandlers {
	return &AnalyticsHandlers{
		advancedAnalyticsService: services.NewAdvancedAnalyticsService(),
		analyticsService:         services.NewAnalyticsService(),
		subscriptionService:      services.NewSubscriptionService(),
	}
}

// GetOverviewStats handles comprehensive overview analytics requests
func (h *AnalyticsHandlers) GetOverviewStats(c *gin.Context) {
	websiteID := c.Param("websiteId")
	if websiteID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Website ID is required"})
		return
	}

	// Parse time range parameters
	timeRange, err := h.parseTimeRange(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get comprehensive stats
	stats, err := h.advancedAnalyticsService.GetOverviewStats(websiteID, timeRange)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve analytics data"})
		return
	}

	c.JSON(http.StatusOK, stats)
}

// GetDashboardData handles dashboard-specific data requests
func (h *AnalyticsHandlers) GetDashboardData(c *gin.Context) {
	websiteID := c.Param("websiteId")
	if websiteID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Website ID is required"})
		return
	}

	// Check if user has advanced geo feature and device stats
	userID, exists := c.Get("user_id")
	hasAdvancedGeo := false
	hasDeviceStats := false
	if exists {
		subscription, err := h.subscriptionService.GetUserSubscription(userID.(uint))
		if err == nil && subscription != nil {
			if subscription.Plan.FeatureAdvancedGeo {
				hasAdvancedGeo = true
			}
			if subscription.Plan.FeatureDeviceStats {
				hasDeviceStats = true
			}
		}
	}

	// Default to last 30 days
	timeRange := services.TimeRange{
		Start: time.Now().AddDate(0, 0, -30),
		End:   time.Now(),
	}

	// Parse custom time range if provided
	if start := c.Query("start"); start != "" {
		if startTime, err := time.Parse(time.RFC3339, start); err == nil {
			timeRange.Start = startTime
		}
	}

	if end := c.Query("end"); end != "" {
		if endTime, err := time.Parse(time.RFC3339, end); err == nil {
			timeRange.End = endTime
		}
	}

	// Get comprehensive analytics
	stats, err := h.advancedAnalyticsService.GetOverviewStats(websiteID, timeRange)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve dashboard data"})
		return
	}

	// Filter geo data for free users
	topCountries := stats.TopCountries
	if !hasAdvancedGeo {
		// Aggregate by country only for free users
		topCountries = []services.CountryStats{}
		countryMap := make(map[string]*services.CountryStats)

		for _, country := range stats.TopCountries {
			if existing, ok := countryMap[country.Country]; ok {
				existing.Visitors += country.Visitors
				existing.PageViews += country.PageViews
			} else {
				countryMap[country.Country] = &services.CountryStats{
					Country:   country.Country,
					Visitors:  country.Visitors,
					PageViews: country.PageViews,
				}
			}
		}

		for _, country := range countryMap {
			topCountries = append(topCountries, *country)
		}
	}

	// Format for dashboard
	dashboardData := gin.H{
		"overview": gin.H{
			"total_page_views":     stats.TotalPageViews,
			"unique_visitors":      stats.UniqueVisitors,
			"total_sessions":       stats.TotalSessions,
			"bounce_rate":          stats.BounceRate,
			"pages_per_session":    stats.PagesPerSession,
			"average_session_time": stats.AverageSessionTime,
		},
		"time_range": gin.H{
			"start": stats.TimeRange.Start,
			"end":   stats.TimeRange.End,
		},
		"charts": gin.H{
			"hourly_data":   stats.HourlyData,
			"daily_data":    stats.DailyData,
			"top_pages":     stats.TopPages,
			"top_countries": topCountries,
			"top_referrers": stats.TopReferrers,
		},
		"has_advanced_geo": hasAdvancedGeo,
		"has_device_stats": hasDeviceStats,
		"last_updated":     stats.LastUpdated,
	}

	// Only include device and browser data for users with device stats feature
	if hasDeviceStats {
		dashboardData["charts"].(gin.H)["device_breakdown"] = stats.DeviceBreakdown
		dashboardData["charts"].(gin.H)["browser_breakdown"] = stats.BrowserBreakdown
	}

	c.JSON(http.StatusOK, dashboardData)
}

// GetPageAnalytics handles page-specific analytics
func (h *AnalyticsHandlers) GetPageAnalytics(c *gin.Context) {
	websiteID := c.Param("websiteId")
	if websiteID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Website ID is required"})
		return
	}

	timeRange, err := h.parseTimeRange(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get overview stats (contains top pages)
	stats, err := h.advancedAnalyticsService.GetOverviewStats(websiteID, timeRange)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve page analytics"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"website_id":   websiteID,
		"time_range":   stats.TimeRange,
		"top_pages":    stats.TopPages,
		"last_updated": stats.LastUpdated,
	})
}

// GetTrafficSources handles traffic source analytics
func (h *AnalyticsHandlers) GetTrafficSources(c *gin.Context) {
	websiteID := c.Param("websiteId")
	if websiteID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Website ID is required"})
		return
	}

	// Check if user has advanced geo feature
	userID, exists := c.Get("user_id")
	hasAdvancedGeo := false
	if exists {
		subscription, err := h.subscriptionService.GetUserSubscription(userID.(uint))
		if err == nil && subscription != nil && subscription.Plan.FeatureAdvancedGeo {
			hasAdvancedGeo = true
		}
	}

	timeRange, err := h.parseTimeRange(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get overview stats (contains referrers)
	stats, err := h.advancedAnalyticsService.GetOverviewStats(websiteID, timeRange)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve traffic sources"})
		return
	}

	// Filter geo data for free users
	topCountries := stats.TopCountries
	if !hasAdvancedGeo {
		topCountries = []services.CountryStats{}
		countryMap := make(map[string]*services.CountryStats)

		for _, country := range stats.TopCountries {
			if existing, ok := countryMap[country.Country]; ok {
				existing.Visitors += country.Visitors
				existing.PageViews += country.PageViews
			} else {
				countryMap[country.Country] = &services.CountryStats{
					Country:   country.Country,
					Visitors:  country.Visitors,
					PageViews: country.PageViews,
				}
			}
		}

		for _, country := range countryMap {
			topCountries = append(topCountries, *country)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"website_id":       websiteID,
		"time_range":       stats.TimeRange,
		"top_referrers":    stats.TopReferrers,
		"top_countries":    topCountries,
		"has_advanced_geo": hasAdvancedGeo,
		"last_updated":     stats.LastUpdated,
	})
}

// GetDeviceAnalytics handles device and browser analytics
func (h *AnalyticsHandlers) GetDeviceAnalytics(c *gin.Context) {
	websiteID := c.Param("websiteId")
	if websiteID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Website ID is required"})
		return
	}

	// Check if user has Pro+ plan for device/browser analytics feature
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Authentication required"})
		return
	}

	subscription, err := h.subscriptionService.GetUserSubscription(userID.(uint))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to check subscription"})
		return
	}

	// Check if user has device stats feature
	if subscription == nil || !subscription.Plan.FeatureDeviceStats {
		c.JSON(http.StatusForbidden, gin.H{
			"error":            "Device & browser analytics requires Pro plan or higher",
			"feature":          "device_stats",
			"upgrade_required": true,
		})
		return
	}

	timeRange, err := h.parseTimeRange(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get overview stats (contains device/browser data)
	stats, err := h.advancedAnalyticsService.GetOverviewStats(websiteID, timeRange)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve device analytics"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"website_id":        websiteID,
		"time_range":        stats.TimeRange,
		"device_breakdown":  stats.DeviceBreakdown,
		"browser_breakdown": stats.BrowserBreakdown,
		"last_updated":      stats.LastUpdated,
	})
}

// Helper function to parse time range from query parameters
func (h *AnalyticsHandlers) parseTimeRange(c *gin.Context) (services.TimeRange, error) {
	// Default time range (last 30 days)
	defaultRange := services.TimeRange{
		Start: time.Now().AddDate(0, 0, -30),
		End:   time.Now(),
	}

	// Check for preset ranges
	period := c.Query("period")
	switch period {
	case "1d":
		return services.TimeRange{
			Start: time.Now().AddDate(0, 0, -1),
			End:   time.Now(),
		}, nil
	case "7d":
		return services.TimeRange{
			Start: time.Now().AddDate(0, 0, -7),
			End:   time.Now(),
		}, nil
	case "30d":
		return services.TimeRange{
			Start: time.Now().AddDate(0, 0, -30),
			End:   time.Now(),
		}, nil
	case "90d":
		return services.TimeRange{
			Start: time.Now().AddDate(0, 0, -90),
			End:   time.Now(),
		}, nil
	}

	// Parse custom date range
	startStr := c.Query("start")
	endStr := c.Query("end")

	if startStr != "" {
		if startTime, err := time.Parse("2006-01-02", startStr); err == nil {
			defaultRange.Start = startTime
		}
	}

	if endStr != "" {
		if endTime, err := time.Parse("2006-01-02", endStr); err == nil {
			defaultRange.End = endTime
		}
	}

	return defaultRange, nil
}

// GetEventsStats handles events analytics requests (Pro+ feature)
func (h *AnalyticsHandlers) GetEventsStats(c *gin.Context) {
	websiteID := c.Param("websiteId")
	if websiteID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Website ID is required"})
		return
	}

	// Check if user has Pro+ plan for events feature
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Authentication required"})
		return
	}

	subscription, err := h.subscriptionService.GetUserSubscription(userID.(uint))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to check subscription"})
		return
	}

	// Check if user has events feature
	if subscription == nil || !subscription.Plan.FeatureEvents {
		c.JSON(http.StatusForbidden, gin.H{
			"error":            "Events analytics requires Pro plan or higher",
			"feature":          "events",
			"upgrade_required": true,
		})
		return
	}

	// Parse days parameter (default 30 days)
	days := 30
	if daysStr := c.Query("days"); daysStr != "" {
		if parsedDays, err := time.ParseDuration(daysStr + "h"); err == nil {
			days = int(parsedDays.Hours() / 24)
		}
	}

	// Get events stats
	eventsStats, err := h.analyticsService.GetEventsStats(c.Request.Context(), websiteID, days)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve events data"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"events_stats": eventsStats,
	})
}

// GetUTMAnalytics handles UTM campaign analytics requests (Pro+ feature)
func (h *AnalyticsHandlers) GetUTMAnalytics(c *gin.Context) {
	websiteID := c.Param("websiteId")
	if websiteID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Website ID is required"})
		return
	}

	// Check if user has Pro+ plan for UTM tracking feature
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Authentication required"})
		return
	}

	subscription, err := h.subscriptionService.GetUserSubscription(userID.(uint))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to check subscription"})
		return
	}

	// Check if user has UTM tracking feature
	if subscription == nil || !subscription.Plan.FeatureUTMTracking {
		c.JSON(http.StatusForbidden, gin.H{
			"error":            "UTM campaign tracking requires Pro plan or higher",
			"feature":          "utm_tracking",
			"upgrade_required": true,
		})
		return
	}

	// Parse days parameter (default 30 days)
	days := 30
	if daysStr := c.Query("days"); daysStr != "" {
		if parsedDays, err := time.ParseDuration(daysStr + "h"); err == nil {
			days = int(parsedDays.Hours() / 24)
		}
	}

	// Get UTM analytics
	analyticsService := services.NewAnalyticsService()
	utmStats, err := analyticsService.GetUTMStats(c.Request.Context(), websiteID, days)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve UTM data"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"utm_stats": utmStats,
	})
}
