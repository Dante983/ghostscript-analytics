package services

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"clickalytic-analytics/internal/database"
	"clickalytic-analytics/internal/models"

	"github.com/google/uuid"
)

// CacheInterface defines the cache operations needed by analytics service
type CacheInterface interface {
	GetRealtimeStats(ctx context.Context, websiteID string) (*models.RealtimeStats, error)
	SetRealtimeStats(ctx context.Context, websiteID string, stats *models.RealtimeStats) error
	GetAnalyticsOverview(ctx context.Context, websiteID, period string) (*models.AnalyticsOverview, error)
	SetAnalyticsOverview(ctx context.Context, websiteID, period string, overview *models.AnalyticsOverview) error
}

type AnalyticsService struct {
	cache CacheInterface
}

func NewAnalyticsService() *AnalyticsService {
	return &AnalyticsService{
		cache: NewCacheService(),
	}
}

func NewAnalyticsServiceWithCache(cache CacheInterface) *AnalyticsService {
	return &AnalyticsService{
		cache: cache,
	}
}

// TrackPageView processes and stores a page view event
func (s *AnalyticsService) TrackPageView(ctx context.Context, event *models.TrackingEvent, ipAddress string) error {
	ch := database.GetClickHouse()

	// Check privacy consent before tracking
	privacyService := NewPrivacyService()
	trackingAllowed, err := privacyService.CheckTrackingPermission(event.WebsiteID, event.VisitorID)
	if err != nil {
		log.Printf("Failed to check tracking permission: %v", err)
		// Default to allowing tracking if privacy check fails now
		trackingAllowed = true
	}

	if !trackingAllowed {
		log.Printf("Tracking blocked for website %s, visitor %s due to privacy consent", event.WebsiteID, event.VisitorID)
		return nil // Silently skip tracking
	}

	// Generate IDs if not provided
	if event.VisitorID == "" {
		event.VisitorID = uuid.New().String()
	}
	if event.SessionID == "" {
		event.SessionID = uuid.New().String()
	}

	// Parse user agent and get location data (simplified for now)
	deviceInfo := s.parseUserAgent(event.UserAgent)
	location := s.getLocationFromIP(ipAddress)

	// Create page view record
	pageView := &models.PageView{
		ID:           uuid.New().String(),
		WebsiteID:    event.WebsiteID,
		SessionID:    event.SessionID,
		VisitorID:    event.VisitorID,
		Timestamp:    time.Now(),
		URL:          event.URL,
		Referrer:     event.Referrer,
		UserAgent:    event.UserAgent,
		IPAddress:    ipAddress,
		Country:      location.Country,
		Region:       location.Region,
		City:         location.City,
		DeviceType:   deviceInfo.DeviceType,
		Browser:      deviceInfo.Browser,
		OS:           deviceInfo.OS,
		ScreenWidth:  event.ScreenWidth,
		ScreenHeight: event.ScreenHeight,
		CreatedAt:    time.Now(),
	}

	// Insert page view
	query := `INSERT INTO page_views (
		id, website_id, session_id, visitor_id, timestamp, url, referrer, user_agent, 
		ip_address, country, region, city, device_type, browser, os, 
		screen_width, screen_height, created_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	if err := ch.Exec(ctx, query,
		pageView.ID, pageView.WebsiteID, pageView.SessionID, pageView.VisitorID,
		pageView.Timestamp, pageView.URL, pageView.Referrer, pageView.UserAgent,
		pageView.IPAddress, pageView.Country, pageView.Region, pageView.City,
		pageView.DeviceType, pageView.Browser, pageView.OS,
		pageView.ScreenWidth, pageView.ScreenHeight, pageView.CreatedAt,
	); err != nil {
		return fmt.Errorf("failed to insert page view: %v", err)
	}

	// Update or create session
	if err := s.updateSession(ctx, event, location, deviceInfo); err != nil {
		return fmt.Errorf("failed to update session: %v", err)
	}

	return nil
}

// TrackEvent processes and stores a custom event
func (s *AnalyticsService) TrackEvent(ctx context.Context, event *models.TrackingEvent) error {
	ch := database.GetClickHouse()

	metaDataJSON, _ := json.Marshal(event.MetaData)

	query := `INSERT INTO events (
		id, website_id, session_id, visitor_id, timestamp, event_type, 
		event_name, url, meta_data, created_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	return ch.Exec(ctx, query,
		uuid.New().String(), event.WebsiteID, event.SessionID, event.VisitorID,
		time.Now(), event.EventType, event.EventName, event.URL,
		string(metaDataJSON), time.Now(),
	)
}

// GetEventsStats returns events analytics for a website (Pro+ feature)
func (s *AnalyticsService) GetEventsStats(ctx context.Context, websiteID string, days int) (*models.EventsStats, error) {
	ch := database.GetClickHouse()
	if ch == nil {
		return &models.EventsStats{}, nil
	}

	// Top events query
	topEventsQuery := `
		SELECT event_name, count() as event_count
		FROM analytics.events 
		WHERE website_id = ? 
		AND timestamp >= now() - INTERVAL ? DAY
		AND event_name != ''
		GROUP BY event_name 
		ORDER BY event_count DESC 
		LIMIT 10
	`

	rows, err := ch.Query(ctx, topEventsQuery, websiteID, days)
	if err != nil {
		return nil, fmt.Errorf("failed to get top events: %v", err)
	}
	defer rows.Close()

	var topEvents []models.TopEvent
	for rows.Next() {
		var event models.TopEvent
		if err := rows.Scan(&event.EventName, &event.Count); err != nil {
			continue
		}
		topEvents = append(topEvents, event)
	}

	// Events over time (daily)
	eventsTimelineQuery := `
		SELECT toDate(timestamp) as date, count() as event_count
		FROM analytics.events 
		WHERE website_id = ? 
		AND timestamp >= now() - INTERVAL ? DAY
		GROUP BY date 
		ORDER BY date ASC
	`

	timelineRows, err := ch.Query(ctx, eventsTimelineQuery, websiteID, days)
	if err != nil {
		return nil, fmt.Errorf("failed to get events timeline: %v", err)
	}
	defer timelineRows.Close()

	var timeline []models.EventTimelinePoint
	for timelineRows.Next() {
		var point models.EventTimelinePoint
		if err := timelineRows.Scan(&point.Date, &point.Count); err != nil {
			continue
		}
		timeline = append(timeline, point)
	}

	// Total events count
	var totalEvents uint64
	err = ch.QueryRow(ctx, `
		SELECT count() 
		FROM analytics.events 
		WHERE website_id = ? AND timestamp >= now() - INTERVAL ? DAY
	`, websiteID, days).Scan(&totalEvents)

	if err != nil {
		return nil, fmt.Errorf("failed to get total events: %v", err)
	}

	return &models.EventsStats{
		WebsiteID:   websiteID,
		TotalEvents: totalEvents,
		TopEvents:   topEvents,
		Timeline:    timeline,
		LastUpdated: time.Now(),
	}, nil
}

// GetUTMStats returns UTM campaign analytics for a website (Pro+ feature)
func (s *AnalyticsService) GetUTMStats(ctx context.Context, websiteID string, days int) (map[string]interface{}, error) {
	ch := database.GetClickHouse()
	if ch == nil {
		return nil, fmt.Errorf("ClickHouse not available")
	}

	// Calculate time range
	endTime := time.Now()
	startTime := endTime.AddDate(0, 0, -days)

	// Query for UTM source breakdown
	sourceQuery := `
		SELECT 
			utm_source,
			COUNT(*) as page_views,
			COUNT(DISTINCT visitor_id) as unique_visitors
		FROM analytics.page_views
		WHERE website_id = ? 
		AND timestamp BETWEEN ? AND ?
		AND utm_source != ''
		GROUP BY utm_source
		ORDER BY page_views DESC
		LIMIT 10
	`

	sourceRows, err := ch.Query(ctx, sourceQuery, websiteID, startTime, endTime)
	if err != nil {
		return nil, fmt.Errorf("failed to query UTM sources: %v", err)
	}
	defer sourceRows.Close()

	var sources []map[string]interface{}
	for sourceRows.Next() {
		var utmSource string
		var pageViews, uniqueVisitors uint64
		if err := sourceRows.Scan(&utmSource, &pageViews, &uniqueVisitors); err != nil {
			log.Printf("Error scanning UTM source row: %v", err)
			continue
		}
		sources = append(sources, map[string]interface{}{
			"utm_source":      utmSource,
			"page_views":      pageViews,
			"unique_visitors": uniqueVisitors,
		})
	}

	// Query for UTM medium breakdown
	mediumQuery := `
		SELECT 
			utm_medium,
			COUNT(*) as page_views,
			COUNT(DISTINCT visitor_id) as unique_visitors
		FROM analytics.page_views
		WHERE website_id = ? 
		AND timestamp BETWEEN ? AND ?
		AND utm_medium != ''
		GROUP BY utm_medium
		ORDER BY page_views DESC
		LIMIT 10
	`

	mediumRows, err := ch.Query(ctx, mediumQuery, websiteID, startTime, endTime)
	if err != nil {
		return nil, fmt.Errorf("failed to query UTM mediums: %v", err)
	}
	defer mediumRows.Close()

	var mediums []map[string]interface{}
	for mediumRows.Next() {
		var utmMedium string
		var pageViews, uniqueVisitors uint64
		if err := mediumRows.Scan(&utmMedium, &pageViews, &uniqueVisitors); err != nil {
			log.Printf("Error scanning UTM medium row: %v", err)
			continue
		}
		mediums = append(mediums, map[string]interface{}{
			"utm_medium":      utmMedium,
			"page_views":      pageViews,
			"unique_visitors": uniqueVisitors,
		})
	}

	// Query for UTM campaign breakdown
	campaignQuery := `
		SELECT 
			utm_campaign,
			COUNT(*) as page_views,
			COUNT(DISTINCT visitor_id) as unique_visitors
		FROM analytics.page_views
		WHERE website_id = ? 
		AND timestamp BETWEEN ? AND ?
		AND utm_campaign != ''
		GROUP BY utm_campaign
		ORDER BY page_views DESC
		LIMIT 10
	`

	campaignRows, err := ch.Query(ctx, campaignQuery, websiteID, startTime, endTime)
	if err != nil {
		return nil, fmt.Errorf("failed to query UTM campaigns: %v", err)
	}
	defer campaignRows.Close()

	var campaigns []map[string]interface{}
	for campaignRows.Next() {
		var utmCampaign string
		var pageViews, uniqueVisitors uint64
		if err := campaignRows.Scan(&utmCampaign, &pageViews, &uniqueVisitors); err != nil {
			log.Printf("Error scanning UTM campaign row: %v", err)
			continue
		}
		campaigns = append(campaigns, map[string]interface{}{
			"utm_campaign":    utmCampaign,
			"page_views":      pageViews,
			"unique_visitors": uniqueVisitors,
		})
	}

	return map[string]interface{}{
		"website_id":   websiteID,
		"sources":      sources,
		"mediums":      mediums,
		"campaigns":    campaigns,
		"last_updated": time.Now(),
	}, nil
}

// GetRealtimeStats returns current real-time statistics with caching
func (s *AnalyticsService) GetRealtimeStats(ctx context.Context, websiteID string) (*models.RealtimeStats, error) {
	// Try to get from cache first
	if cachedStats, err := s.cache.GetRealtimeStats(ctx, websiteID); err == nil {
		return cachedStats, nil
	}

	// Cache miss, get from database
	ch := database.GetClickHouse()
	if ch == nil {
		// Database not initialized (testing environment)
		return &models.RealtimeStats{
			WebsiteID:        websiteID,
			ActiveVisitors:   0,
			PageViewsLast24h: 0,
			TopPages:         []models.TopPage{},
			TopCountries:     []models.TopCountry{},
			TopReferrers:     []models.TopReferrer{},
			LastUpdated:      time.Now(),
		}, nil
	}

	// Active visitors (last 5 minutes)
	var activeVisitors uint64
	err := ch.QueryRow(ctx, `
		SELECT uniq(visitor_id) 
		FROM analytics.page_views 
		WHERE website_id = ? AND timestamp >= now() - INTERVAL 5 MINUTE
	`, websiteID).Scan(&activeVisitors)

	if err != nil {
		return nil, fmt.Errorf("failed to get active visitors: %v", err)
	}

	// Page views last 24h
	var pageViews24h uint64
	err = ch.QueryRow(ctx, `
		SELECT count() 
		FROM analytics.page_views 
		WHERE website_id = ? AND timestamp >= now() - INTERVAL 24 HOUR
	`, websiteID).Scan(&pageViews24h)

	if err != nil {
		return nil, fmt.Errorf("failed to get 24h page views: %v", err)
	}

	// Top pages (last hour) - optimized query
	topPagesQuery := `
		SELECT url, count() as views
		FROM analytics.page_views 
		WHERE website_id = ? 
		AND timestamp >= now() - INTERVAL 1 HOUR
		AND url != ''
		GROUP BY url 
		ORDER BY views DESC 
		LIMIT 5
	`

	rows, err := ch.Query(ctx, topPagesQuery, websiteID)
	if err != nil {
		return nil, fmt.Errorf("failed to get top pages: %v", err)
	}
	defer rows.Close()

	var topPages []models.TopPage
	for rows.Next() {
		var page models.TopPage
		if err := rows.Scan(&page.URL, &page.PageViews); err != nil {
			continue
		}
		topPages = append(topPages, page)
	}

	// Get top countries (last hour)
	var topCountries []models.TopCountry
	countriesQuery := `
		SELECT country, uniq(visitor_id) as visitors
		FROM analytics.page_views 
		WHERE website_id = ? 
		AND timestamp >= now() - INTERVAL 1 HOUR
		AND country != '' AND country != 'Unknown'
		GROUP BY country 
		ORDER BY visitors DESC 
		LIMIT 5
	`

	countryRows, err := ch.Query(ctx, countriesQuery, websiteID)
	if err == nil {
		defer countryRows.Close()
		for countryRows.Next() {
			var country models.TopCountry
			if err := countryRows.Scan(&country.Country, &country.Visitors); err == nil {
				topCountries = append(topCountries, country)
			}
		}
	}

	// Get top referrers (last hour)
	var topReferrers []models.TopReferrer
	referrersQuery := `
		SELECT referrer, uniq(visitor_id) as visitors
		FROM analytics.page_views 
		WHERE website_id = ? 
		AND timestamp >= now() - INTERVAL 1 HOUR
		AND referrer != '' AND referrer != 'Direct'
		GROUP BY referrer 
		ORDER BY visitors DESC 
		LIMIT 5
	`

	referrerRows, err := ch.Query(ctx, referrersQuery, websiteID)
	if err == nil {
		defer referrerRows.Close()
		for referrerRows.Next() {
			var referrer models.TopReferrer
			if err := referrerRows.Scan(&referrer.Referrer, &referrer.Visitors); err == nil {
				topReferrers = append(topReferrers, referrer)
			}
		}
	}

	stats := &models.RealtimeStats{
		WebsiteID:        websiteID,
		ActiveVisitors:   activeVisitors,
		PageViewsLast24h: pageViews24h,
		TopPages:         topPages,
		TopCountries:     topCountries,
		TopReferrers:     topReferrers,
		LastUpdated:      time.Now(),
	}

	// Cache the result
	s.cache.SetRealtimeStats(ctx, websiteID, stats)

	return stats, nil
}

// GetOverview returns analytics overview for a date range with caching
func (s *AnalyticsService) GetOverview(ctx context.Context, websiteID string, from, to time.Time) (*models.AnalyticsOverview, error) {
	// Generate cache key based on date range
	period := fmt.Sprintf("%s_%s", from.Format("2006-01-02"), to.Format("2006-01-02"))

	// Try to get from cache first
	if cachedOverview, err := s.cache.GetAnalyticsOverview(ctx, websiteID, period); err == nil {
		return cachedOverview, nil
	}

	ch := database.GetClickHouse()
	if ch == nil {
		// Database not initialized (testing environment)
		return &models.AnalyticsOverview{
			WebsiteID:          websiteID,
			DateRange:          models.DateRange{From: from.Format("2006-01-02"), To: to.Format("2006-01-02")},
			TotalPageViews:     0,
			UniqueVisitors:     0,
			TotalSessions:      0,
			BounceRate:         0.0,
			AverageSessionTime: 0.0,
			PageViewsChart:     []models.ChartPoint{},
			TopPages:           []models.PageStats{},
			TopReferrers:       []models.ReferrerStats{},
			TopCountries:       []models.CountryStats{},
			DeviceBreakdown:    []models.DeviceStats{},
			BrowserBreakdown:   []models.BrowserStats{},
		}, nil
	}

	// Use a single optimized query to get multiple metrics
	query := `
		SELECT 
			count() as total_page_views,
			uniq(visitor_id) as unique_visitors,
			uniq(session_id) as total_sessions,
			avg(case when referrer = '' then 1 else 0 end) as bounce_rate
		FROM analytics.page_views 
		WHERE website_id = ? 
		AND timestamp BETWEEN ? AND ?
	`

	var totalPageViews, uniqueVisitors, totalSessions int64
	var bounceRate float64

	err := ch.QueryRow(ctx, query, websiteID, from, to).Scan(
		&totalPageViews, &uniqueVisitors, &totalSessions, &bounceRate)

	if err != nil {
		return nil, fmt.Errorf("failed to get overview metrics: %v", err)
	}

	// Calculate average session time (simplified calculation)
	var averageSessionTime float64
	sessionTimeQuery := `
		SELECT avg(session_duration) 
		FROM (
			SELECT 
				session_id,
				max(timestamp) - min(timestamp) as session_duration
			FROM analytics.page_views 
			WHERE website_id = ? 
			AND timestamp BETWEEN ? AND ?
			GROUP BY session_id
			HAVING count() > 1
		) as session_durations
	`

	ch.QueryRow(ctx, sessionTimeQuery, websiteID, from, to).Scan(&averageSessionTime)

	// Get top pages for the period
	var topPages []models.PageStats
	topPagesQuery := `
		SELECT 
			url,
			count() as page_views,
			uniq(visitor_id) as unique_visitors,
			avg(0) as average_time,
			0 as bounce_rate,
			0 as exit_rate
		FROM analytics.page_views 
		WHERE website_id = ? 
		AND timestamp BETWEEN ? AND ?
		AND url != ''
		GROUP BY url 
		ORDER BY page_views DESC 
		LIMIT 10
	`

	rows, err := ch.Query(ctx, topPagesQuery, websiteID, from, to)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var page models.PageStats
			if err := rows.Scan(&page.URL, &page.PageViews, &page.UniqueVisitors,
				&page.AverageTime, &page.BounceRate, &page.ExitRate); err == nil {
				topPages = append(topPages, page)
			}
		}
	}

	overview := &models.AnalyticsOverview{
		WebsiteID:          websiteID,
		DateRange:          models.DateRange{From: from.Format("2006-01-02"), To: to.Format("2006-01-02")},
		TotalPageViews:     totalPageViews,
		UniqueVisitors:     uniqueVisitors,
		TotalSessions:      totalSessions,
		BounceRate:         bounceRate * 100, // Convert to percentage
		AverageSessionTime: averageSessionTime,
		PageViewsChart:     []models.ChartPoint{}, // TODO: Implement
		TopPages:           topPages,
		TopReferrers:       []models.ReferrerStats{}, // TODO: Implement
		TopCountries:       []models.CountryStats{},  // TODO: Implement
		DeviceBreakdown:    []models.DeviceStats{},   // TODO: Implement
		BrowserBreakdown:   []models.BrowserStats{},  // TODO: Implement
	}

	// Cache the result for longer since historical data doesn't change
	s.cache.SetAnalyticsOverview(ctx, websiteID, period, overview)

	return overview, nil
}

// Helper functions (simplified implementations)

func (s *AnalyticsService) updateSession(ctx context.Context, event *models.TrackingEvent, location LocationInfo, device DeviceInfo) error {
	ch := database.GetClickHouse()

	// For now, just insert/update session record
	query := `INSERT INTO sessions (
		id, website_id, visitor_id, start_time, end_time, page_views, duration,
		referrer, utm_source, utm_medium, utm_campaign, utm_term, utm_content,
		country, device_type, browser, os, is_bounce, created_at, updated_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	return ch.Exec(ctx, query,
		event.SessionID, event.WebsiteID, event.VisitorID, time.Now(), time.Time{}, 1, 0,
		event.Referrer, "", "", "", "", "", location.Country, device.DeviceType,
		device.Browser, device.OS, 0, time.Now(), time.Now(),
	)
}

type LocationInfo struct {
	Country string
	Region  string
	City    string
}

type DeviceInfo struct {
	DeviceType string
	Browser    string
	OS         string
}

func (s *AnalyticsService) getLocationFromIP(ip string) LocationInfo {
	// TODO: Implement IP geolocation (using MaxMind GeoIP2 or similar)
	return LocationInfo{
		Country: "Unknown",
		Region:  "Unknown",
		City:    "Unknown",
	}
}

func (s *AnalyticsService) parseUserAgent(userAgent string) DeviceInfo {
	// TODO: Implement proper user agent parsing (using ua-parser or similar)
	return DeviceInfo{
		DeviceType: "Desktop",
		Browser:    "Unknown",
		OS:         "Unknown",
	}
}
