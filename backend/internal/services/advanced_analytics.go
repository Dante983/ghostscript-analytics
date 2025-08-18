package services

import (
	"context"
	"fmt"
	"log"
	"time"

	"ghostscript-analytics/internal/database"

	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
)

// AdvancedAnalyticsService provides comprehensive analytics data
type AdvancedAnalyticsService struct{}

// NewAdvancedAnalyticsService creates a new advanced analytics service
func NewAdvancedAnalyticsService() *AdvancedAnalyticsService {
	return &AdvancedAnalyticsService{}
}

// TimeRange represents a time range filter
type TimeRange struct {
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
}

// OverviewStats represents comprehensive overview statistics
type OverviewStats struct {
	WebsiteID          string          `json:"website_id"`
	TimeRange          TimeRange       `json:"time_range"`
	TotalPageViews     uint64          `json:"total_page_views"`
	UniqueVisitors     uint64          `json:"unique_visitors"`
	TotalSessions      uint64          `json:"total_sessions"`
	BounceRate         float64         `json:"bounce_rate"`
	AverageSessionTime float64         `json:"average_session_time"`
	PagesPerSession    float64         `json:"pages_per_session"`
	TopPages           []PageStats     `json:"top_pages"`
	TopCountries       []CountryStats  `json:"top_countries"`
	TopReferrers       []ReferrerStats `json:"top_referrers"`
	DeviceBreakdown    []DeviceStats   `json:"device_breakdown"`
	BrowserBreakdown   []BrowserStats  `json:"browser_breakdown"`
	HourlyData         []HourlyStats   `json:"hourly_data"`
	DailyData          []DailyStats    `json:"daily_data"`
	LastUpdated        time.Time       `json:"last_updated"`
}

// PageStats represents page-specific statistics
type PageStats struct {
	URL            string  `json:"url"`
	Title          string  `json:"title"`
	PageViews      uint64  `json:"page_views"`
	UniqueVisitors uint64  `json:"unique_visitors"`
	AverageTime    float64 `json:"average_time"`
	BounceRate     float64 `json:"bounce_rate"`
	ExitRate       float64 `json:"exit_rate"`
}

// CountryStats represents country-specific statistics
type CountryStats struct {
	Country     string  `json:"country"`
	CountryCode string  `json:"country_code"`
	Visitors    uint64  `json:"visitors"`
	PageViews   uint64  `json:"page_views"`
	Sessions    uint64  `json:"sessions"`
	BounceRate  float64 `json:"bounce_rate"`
	Percentage  float64 `json:"percentage"`
}

// ReferrerStats represents referrer-specific statistics
type ReferrerStats struct {
	Referrer   string  `json:"referrer"`
	Domain     string  `json:"domain"`
	Visitors   uint64  `json:"visitors"`
	PageViews  uint64  `json:"page_views"`
	Sessions   uint64  `json:"sessions"`
	Percentage float64 `json:"percentage"`
}

// DeviceStats represents device-specific statistics
type DeviceStats struct {
	DeviceType string  `json:"device_type"`
	Visitors   uint64  `json:"visitors"`
	PageViews  uint64  `json:"page_views"`
	Sessions   uint64  `json:"sessions"`
	BounceRate float64 `json:"bounce_rate"`
	Percentage float64 `json:"percentage"`
}

// BrowserStats represents browser-specific statistics
type BrowserStats struct {
	Browser    string  `json:"browser"`
	Version    string  `json:"version"`
	Visitors   uint64  `json:"visitors"`
	PageViews  uint64  `json:"page_views"`
	Sessions   uint64  `json:"sessions"`
	Percentage float64 `json:"percentage"`
}

// HourlyStats represents hourly statistics
type HourlyStats struct {
	Hour           time.Time `json:"hour"`
	PageViews      uint64    `json:"page_views"`
	UniqueVisitors uint64    `json:"unique_visitors"`
	Sessions       uint64    `json:"sessions"`
}

// DailyStats represents daily statistics
type DailyStats struct {
	Date           time.Time `json:"date"`
	PageViews      uint64    `json:"page_views"`
	UniqueVisitors uint64    `json:"unique_visitors"`
	Sessions       uint64    `json:"sessions"`
	BounceRate     float64   `json:"bounce_rate"`
}

// GetOverviewStats returns comprehensive overview statistics
func (s *AdvancedAnalyticsService) GetOverviewStats(websiteID string, timeRange TimeRange) (*OverviewStats, error) {
	ctx := context.Background()
	clickhouse := database.GetClickHouse()

	stats := &OverviewStats{
		WebsiteID:   websiteID,
		TimeRange:   timeRange,
		LastUpdated: time.Now(),
	}

	// Get total page views
	totalPageViews, err := s.getTotalPageViews(ctx, clickhouse, websiteID, timeRange)
	if err != nil {
		return nil, fmt.Errorf("failed to get total page views: %v", err)
	}
	stats.TotalPageViews = totalPageViews

	// Get unique visitors
	uniqueVisitors, err := s.getUniqueVisitors(ctx, clickhouse, websiteID, timeRange)
	if err != nil {
		return nil, fmt.Errorf("failed to get unique visitors: %v", err)
	}
	stats.UniqueVisitors = uniqueVisitors

	// Get total sessions
	totalSessions, err := s.getTotalSessions(ctx, clickhouse, websiteID, timeRange)
	if err != nil {
		return nil, fmt.Errorf("failed to get total sessions: %v", err)
	}
	stats.TotalSessions = totalSessions

	// Calculate derived metrics
	if totalSessions > 0 {
		stats.PagesPerSession = float64(totalPageViews) / float64(totalSessions)
	}

	// Get top pages
	topPages, err := s.getTopPages(ctx, clickhouse, websiteID, timeRange, 10)
	if err != nil {
		log.Printf("Error getting top pages: %v", err)
		stats.TopPages = []PageStats{}
	} else {
		stats.TopPages = topPages
	}

	// Get top countries
	topCountries, err := s.getTopCountries(ctx, clickhouse, websiteID, timeRange, 10)
	if err != nil {
		log.Printf("Error getting top countries: %v", err)
		stats.TopCountries = []CountryStats{}
	} else {
		stats.TopCountries = topCountries
	}

	// Get top referrers
	topReferrers, err := s.getTopReferrers(ctx, clickhouse, websiteID, timeRange, 10)
	if err != nil {
		log.Printf("Error getting top referrers: %v", err)
		stats.TopReferrers = []ReferrerStats{}
	} else {
		stats.TopReferrers = topReferrers
	}

	// Get device breakdown
	deviceBreakdown, err := s.getDeviceBreakdown(ctx, clickhouse, websiteID, timeRange)
	if err != nil {
		log.Printf("Error getting device breakdown: %v", err)
		stats.DeviceBreakdown = []DeviceStats{}
	} else {
		stats.DeviceBreakdown = deviceBreakdown
	}

	// Get browser breakdown
	browserBreakdown, err := s.getBrowserBreakdown(ctx, clickhouse, websiteID, timeRange)
	if err != nil {
		log.Printf("Error getting browser breakdown: %v", err)
		stats.BrowserBreakdown = []BrowserStats{}
	} else {
		stats.BrowserBreakdown = browserBreakdown
	}

	// Get hourly data (last 24 hours)
	hourlyData, err := s.getHourlyData(ctx, clickhouse, websiteID, timeRange)
	if err != nil {
		log.Printf("Error getting hourly data: %v", err)
		stats.HourlyData = []HourlyStats{}
	} else {
		stats.HourlyData = hourlyData
	}

	// Get daily data
	dailyData, err := s.getDailyData(ctx, clickhouse, websiteID, timeRange)
	if err != nil {
		log.Printf("Error getting daily data: %v", err)
		stats.DailyData = []DailyStats{}
	} else {
		stats.DailyData = dailyData
	}

	return stats, nil
}

// Helper methods for data retrieval

func (s *AdvancedAnalyticsService) getTotalPageViews(ctx context.Context, clickhouse driver.Conn, websiteID string, timeRange TimeRange) (uint64, error) {
	query := `
		SELECT COUNT(*) as total_page_views
		FROM analytics.page_views 
		WHERE website_id = ? 
		AND timestamp BETWEEN ? AND ?
	`

	var totalPageViews uint64
	row := clickhouse.QueryRow(ctx, query, websiteID, timeRange.Start, timeRange.End)
	if err := row.Scan(&totalPageViews); err != nil {
		return 0, err
	}

	return totalPageViews, nil
}

func (s *AdvancedAnalyticsService) getUniqueVisitors(ctx context.Context, clickhouse driver.Conn, websiteID string, timeRange TimeRange) (uint64, error) {
	query := `
		SELECT COUNT(DISTINCT visitor_id) as unique_visitors
		FROM analytics.page_views 
		WHERE website_id = ? 
		AND timestamp BETWEEN ? AND ?
	`

	var uniqueVisitors uint64
	row := clickhouse.QueryRow(ctx, query, websiteID, timeRange.Start, timeRange.End)
	if err := row.Scan(&uniqueVisitors); err != nil {
		return 0, err
	}

	return uniqueVisitors, nil
}

func (s *AdvancedAnalyticsService) getTotalSessions(ctx context.Context, clickhouse driver.Conn, websiteID string, timeRange TimeRange) (uint64, error) {
	query := `
		SELECT COUNT(DISTINCT session_id) as total_sessions
		FROM analytics.page_views 
		WHERE website_id = ? 
		AND timestamp BETWEEN ? AND ?
	`

	var totalSessions uint64
	row := clickhouse.QueryRow(ctx, query, websiteID, timeRange.Start, timeRange.End)
	if err := row.Scan(&totalSessions); err != nil {
		return 0, err
	}

	return totalSessions, nil
}

func (s *AdvancedAnalyticsService) getTopPages(ctx context.Context, clickhouse driver.Conn, websiteID string, timeRange TimeRange, limit int) ([]PageStats, error) {
	query := `
		SELECT 
			url,
			COUNT(*) as page_views,
			COUNT(DISTINCT visitor_id) as unique_visitors
		FROM analytics.page_views 
		WHERE website_id = ? 
		AND timestamp BETWEEN ? AND ?
		AND url != ''
		GROUP BY url
		ORDER BY page_views DESC
		LIMIT ?
	`

	rows, err := clickhouse.Query(ctx, query, websiteID, timeRange.Start, timeRange.End, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var pages []PageStats
	for rows.Next() {
		var page PageStats
		if err := rows.Scan(&page.URL, &page.PageViews, &page.UniqueVisitors); err != nil {
			return nil, err
		}
		pages = append(pages, page)
	}

	return pages, nil
}

func (s *AdvancedAnalyticsService) getTopCountries(ctx context.Context, clickhouse driver.Conn, websiteID string, timeRange TimeRange, limit int) ([]CountryStats, error) {
	query := `
		SELECT 
			country,
			COUNT(DISTINCT visitor_id) as visitors,
			COUNT(*) as page_views,
			COUNT(DISTINCT session_id) as sessions
		FROM analytics.page_views 
		WHERE website_id = ? 
		AND timestamp BETWEEN ? AND ?
		AND country != 'Unknown' AND country != ''
		GROUP BY country
		ORDER BY visitors DESC
		LIMIT ?
	`

	rows, err := clickhouse.Query(ctx, query, websiteID, timeRange.Start, timeRange.End, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var countries []CountryStats
	for rows.Next() {
		var country CountryStats
		if err := rows.Scan(&country.Country, &country.Visitors, &country.PageViews, &country.Sessions); err != nil {
			return nil, err
		}
		countries = append(countries, country)
	}

	return countries, nil
}

func (s *AdvancedAnalyticsService) getTopReferrers(ctx context.Context, clickhouse driver.Conn, websiteID string, timeRange TimeRange, limit int) ([]ReferrerStats, error) {
	query := `
		SELECT 
			referrer,
			COUNT(DISTINCT visitor_id) as visitors,
			COUNT(*) as page_views,
			COUNT(DISTINCT session_id) as sessions
		FROM analytics.page_views 
		WHERE website_id = ? 
		AND timestamp BETWEEN ? AND ?
		AND referrer != ''
		GROUP BY referrer
		ORDER BY visitors DESC
		LIMIT ?
	`

	rows, err := clickhouse.Query(ctx, query, websiteID, timeRange.Start, timeRange.End, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var referrers []ReferrerStats
	for rows.Next() {
		var referrer ReferrerStats
		if err := rows.Scan(&referrer.Referrer, &referrer.Visitors, &referrer.PageViews, &referrer.Sessions); err != nil {
			return nil, err
		}
		referrers = append(referrers, referrer)
	}

	return referrers, nil
}

func (s *AdvancedAnalyticsService) getDeviceBreakdown(ctx context.Context, clickhouse driver.Conn, websiteID string, timeRange TimeRange) ([]DeviceStats, error) {
	query := `
		SELECT 
			device_type,
			COUNT(DISTINCT visitor_id) as visitors,
			COUNT(*) as page_views,
			COUNT(DISTINCT session_id) as sessions
		FROM analytics.page_views 
		WHERE website_id = ? 
		AND timestamp BETWEEN ? AND ?
		GROUP BY device_type
		ORDER BY visitors DESC
	`

	rows, err := clickhouse.Query(ctx, query, websiteID, timeRange.Start, timeRange.End)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var devices []DeviceStats
	for rows.Next() {
		var device DeviceStats
		if err := rows.Scan(&device.DeviceType, &device.Visitors, &device.PageViews, &device.Sessions); err != nil {
			return nil, err
		}
		devices = append(devices, device)
	}

	return devices, nil
}

func (s *AdvancedAnalyticsService) getBrowserBreakdown(ctx context.Context, clickhouse driver.Conn, websiteID string, timeRange TimeRange) ([]BrowserStats, error) {
	query := `
		SELECT 
			browser,
			COUNT(DISTINCT visitor_id) as visitors,
			COUNT(*) as page_views,
			COUNT(DISTINCT session_id) as sessions
		FROM analytics.page_views 
		WHERE website_id = ? 
		AND timestamp BETWEEN ? AND ?
		GROUP BY browser
		ORDER BY visitors DESC
		LIMIT 10
	`

	rows, err := clickhouse.Query(ctx, query, websiteID, timeRange.Start, timeRange.End)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var browsers []BrowserStats
	for rows.Next() {
		var browser BrowserStats
		if err := rows.Scan(&browser.Browser, &browser.Visitors, &browser.PageViews, &browser.Sessions); err != nil {
			return nil, err
		}
		browsers = append(browsers, browser)
	}

	return browsers, nil
}

func (s *AdvancedAnalyticsService) getHourlyData(ctx context.Context, clickhouse driver.Conn, websiteID string, timeRange TimeRange) ([]HourlyStats, error) {
	// For hourly data, always use last 24 hours regardless of timeRange for better visibility
	start := time.Now().Add(-24 * time.Hour)
	end := time.Now()

	query := `
		SELECT 
			toStartOfHour(timestamp) as hour,
			COUNT(*) as page_views,
			COUNT(DISTINCT visitor_id) as unique_visitors,
			COUNT(DISTINCT session_id) as sessions
		FROM analytics.page_views 
		WHERE website_id = ? 
		AND timestamp BETWEEN ? AND ?
		GROUP BY hour
		ORDER BY hour
	`

	rows, err := clickhouse.Query(ctx, query, websiteID, start, end)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var hourlyData []HourlyStats
	for rows.Next() {
		var hourly HourlyStats
		if err := rows.Scan(&hourly.Hour, &hourly.PageViews, &hourly.UniqueVisitors, &hourly.Sessions); err != nil {
			return nil, err
		}
		hourlyData = append(hourlyData, hourly)
	}

	return hourlyData, nil
}

func (s *AdvancedAnalyticsService) getDailyData(ctx context.Context, clickhouse driver.Conn, websiteID string, timeRange TimeRange) ([]DailyStats, error) {
	query := `
		SELECT 
			toDate(timestamp) as date,
			COUNT(*) as page_views,
			COUNT(DISTINCT visitor_id) as unique_visitors,
			COUNT(DISTINCT session_id) as sessions
		FROM analytics.page_views 
		WHERE website_id = ? 
		AND timestamp BETWEEN ? AND ?
		GROUP BY date
		ORDER BY date
	`

	rows, err := clickhouse.Query(ctx, query, websiteID, timeRange.Start, timeRange.End)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var dailyData []DailyStats
	for rows.Next() {
		var daily DailyStats
		if err := rows.Scan(&daily.Date, &daily.PageViews, &daily.UniqueVisitors, &daily.Sessions); err != nil {
			return nil, err
		}
		dailyData = append(dailyData, daily)
	}

	return dailyData, nil
}
