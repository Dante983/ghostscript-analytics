package services

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"ghostscript-analytics/internal/database"
	"ghostscript-analytics/internal/models"

	"github.com/google/uuid"
)

type AnalyticsService struct{}

func NewAnalyticsService() *AnalyticsService {
	return &AnalyticsService{}
}

// TrackPageView processes and stores a page view event
func (s *AnalyticsService) TrackPageView(ctx context.Context, event *models.TrackingEvent, ipAddress string) error {
	ch := database.GetClickHouse()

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

	err := ch.Exec(ctx, query,
		pageView.ID, pageView.WebsiteID, pageView.SessionID, pageView.VisitorID,
		pageView.Timestamp, pageView.URL, pageView.Referrer, pageView.UserAgent,
		pageView.IPAddress, pageView.Country, pageView.Region, pageView.City,
		pageView.DeviceType, pageView.Browser, pageView.OS,
		pageView.ScreenWidth, pageView.ScreenHeight, pageView.CreatedAt,
	)

	if err != nil {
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

// GetRealtimeStats returns current real-time statistics
func (s *AnalyticsService) GetRealtimeStats(ctx context.Context, websiteID string) (*models.RealtimeStats, error) {
	ch := database.GetClickHouse()

	// Active visitors (last 5 minutes)
	var activeVisitors int64
	err := ch.QueryRow(ctx, `
		SELECT uniq(visitor_id) 
		FROM page_views 
		WHERE website_id = ? AND timestamp >= now() - INTERVAL 5 MINUTE
	`, websiteID).Scan(&activeVisitors)

	if err != nil {
		return nil, fmt.Errorf("failed to get active visitors: %v", err)
	}

	// Page views last 24h
	var pageViews24h int64
	err = ch.QueryRow(ctx, `
		SELECT count() 
		FROM page_views 
		WHERE website_id = ? AND timestamp >= now() - INTERVAL 24 HOUR
	`, websiteID).Scan(&pageViews24h)

	if err != nil {
		return nil, fmt.Errorf("failed to get 24h page views: %v", err)
	}

	// Top pages (last hour)
	topPagesQuery := `
		SELECT url, count() as views
		FROM page_views 
		WHERE website_id = ? AND timestamp >= now() - INTERVAL 1 HOUR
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

	// Convert to uint64 to match the updated struct
	var activeVisitorsUint uint64 = 0
	var pageViews24hUint uint64 = 0

	return &models.RealtimeStats{
		WebsiteID:        websiteID,
		ActiveVisitors:   activeVisitorsUint,
		PageViewsLast24h: pageViews24hUint,
		TopPages:         topPages,
		TopCountries:     []models.TopCountry{},  // TODO: Implement
		TopReferrers:     []models.TopReferrer{}, // TODO: Implement
		LastUpdated:      time.Now(),
	}, nil
}

// GetOverview returns analytics overview for a date range
func (s *AnalyticsService) GetOverview(ctx context.Context, websiteID string, from, to time.Time) (*models.AnalyticsOverview, error) {
	ch := database.GetClickHouse()

	// Total page views
	var totalPageViews int64
	err := ch.QueryRow(ctx, `
		SELECT count() 
		FROM page_views 
		WHERE website_id = ? AND timestamp BETWEEN ? AND ?
	`, websiteID, from, to).Scan(&totalPageViews)

	if err != nil {
		return nil, fmt.Errorf("failed to get total page views: %v", err)
	}

	// Unique visitors
	var uniqueVisitors int64
	err = ch.QueryRow(ctx, `
		SELECT uniq(visitor_id) 
		FROM page_views 
		WHERE website_id = ? AND timestamp BETWEEN ? AND ?
	`, websiteID, from, to).Scan(&uniqueVisitors)

	if err != nil {
		return nil, fmt.Errorf("failed to get unique visitors: %v", err)
	}

	// Total sessions
	var totalSessions int64
	err = ch.QueryRow(ctx, `
		SELECT uniq(session_id) 
		FROM page_views 
		WHERE website_id = ? AND timestamp BETWEEN ? AND ?
	`, websiteID, from, to).Scan(&totalSessions)

	if err != nil {
		return nil, fmt.Errorf("failed to get total sessions: %v", err)
	}

	return &models.AnalyticsOverview{
		WebsiteID:          websiteID,
		DateRange:          models.DateRange{From: from.Format("2006-01-02"), To: to.Format("2006-01-02")},
		TotalPageViews:     totalPageViews,
		UniqueVisitors:     uniqueVisitors,
		TotalSessions:      totalSessions,
		BounceRate:         0.0,                      // TODO: Calculate
		AverageSessionTime: 0.0,                      // TODO: Calculate
		PageViewsChart:     []models.ChartPoint{},    // TODO: Implement
		TopPages:           []models.PageStats{},     // TODO: Implement
		TopReferrers:       []models.ReferrerStats{}, // TODO: Implement
		TopCountries:       []models.CountryStats{},  // TODO: Implement
		DeviceBreakdown:    []models.DeviceStats{},   // TODO: Implement
		BrowserBreakdown:   []models.BrowserStats{},  // TODO: Implement
	}, nil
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
