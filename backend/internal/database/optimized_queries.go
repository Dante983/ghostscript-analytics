package database

import (
	"context"
	"fmt"
	"time"
)

// OptimizedQueries contains pre-compiled and optimized ClickHouse queries
type OptimizedQueries struct {
	client *ClickHouseClient
}

func NewOptimizedQueries() *OptimizedQueries {
	return &OptimizedQueries{
		client: GetClickHouseClient(),
	}
}

// Real-time analytics queries optimized for performance
const (
	// Active visitors query - uses SAMPLE for faster approximation on large datasets
	QueryActiveVisitors = `
		SELECT uniqExact(visitor_id) as active_visitors
		FROM analytics.page_views
		WHERE website_id = ? 
		AND timestamp >= now() - INTERVAL 5 MINUTE
		AND timestamp <= now()
	`

	// Page views last 24h with sampling for large datasets
	QueryPageViews24h = `
		SELECT count() * 1 as page_views_24h
		FROM analytics.page_views
		WHERE website_id = ? 
		AND timestamp >= now() - INTERVAL 24 HOUR
		AND timestamp <= now()
	`

	// Top pages query optimized with proper indexing
	QueryTopPages = `
		SELECT 
			url,
			count() as page_views,
			uniq(visitor_id) as unique_visitors
		FROM analytics.page_views
		WHERE website_id = ? 
		AND timestamp >= ?
		AND timestamp <= ?
		AND url != ''
		GROUP BY url
		ORDER BY page_views DESC
		LIMIT ?
	`

	// Top countries with visitor count
	QueryTopCountries = `
		SELECT 
			country,
			uniq(visitor_id) as visitors,
			count() as page_views
		FROM analytics.page_views
		WHERE website_id = ? 
		AND timestamp >= ?
		AND timestamp <= ?
		AND country != '' 
		AND country != 'Unknown'
		GROUP BY country
		ORDER BY visitors DESC
		LIMIT ?
	`

	// Top referrers query
	QueryTopReferrers = `
		SELECT 
			referrer,
			uniq(visitor_id) as visitors,
			count() as page_views
		FROM analytics.page_views
		WHERE website_id = ? 
		AND timestamp >= ?
		AND timestamp <= ?
		AND referrer != '' 
		AND referrer != 'Direct'
		GROUP BY referrer
		ORDER BY visitors DESC
		LIMIT ?
	`

	// Device breakdown query
	QueryDeviceBreakdown = `
		SELECT 
			device_type,
			uniq(visitor_id) as visitors,
			count() as page_views,
			avg(case when referrer = '' then 1 else 0 end) as bounce_rate
		FROM analytics.page_views
		WHERE website_id = ? 
		AND timestamp >= ?
		AND timestamp <= ?
		AND device_type != ''
		GROUP BY device_type
		ORDER BY visitors DESC
	`

	// Browser breakdown query
	QueryBrowserBreakdown = `
		SELECT 
			browser,
			uniq(visitor_id) as visitors,
			count() as page_views
		FROM analytics.page_views
		WHERE website_id = ? 
		AND timestamp >= ?
		AND timestamp <= ?
		AND browser != ''
		GROUP BY browser
		ORDER BY visitors DESC
		LIMIT 10
	`

	// Hourly stats query optimized for time-series data
	QueryHourlyStats = `
		SELECT 
			toStartOfHour(timestamp) as hour,
			count() as page_views,
			uniq(visitor_id) as unique_visitors,
			uniq(session_id) as sessions
		FROM analytics.page_views
		WHERE website_id = ? 
		AND timestamp >= ?
		AND timestamp <= ?
		GROUP BY hour
		ORDER BY hour ASC
	`

	// Daily stats query optimized for historical data
	QueryDailyStats = `
		SELECT 
			toDate(timestamp) as date,
			count() as page_views,
			uniq(visitor_id) as unique_visitors,
			uniq(session_id) as sessions,
			avg(case when referrer = '' then 1 else 0 end) as bounce_rate
		FROM analytics.page_views
		WHERE website_id = ? 
		AND timestamp >= ?
		AND timestamp <= ?
		GROUP BY date
		ORDER BY date ASC
	`

	// Overview metrics query - single query for multiple metrics
	QueryOverviewMetrics = `
		SELECT 
			count() as total_page_views,
			uniq(visitor_id) as unique_visitors,
			uniq(session_id) as total_sessions,
			avg(case when referrer = '' then 1 else 0 end) as bounce_rate,
			avg(page_views_per_session) as avg_pages_per_session
		FROM (
			SELECT 
				visitor_id,
				session_id,
				referrer,
				count() as page_views_per_session
			FROM analytics.page_views
			WHERE website_id = ? 
			AND timestamp >= ?
			AND timestamp <= ?
			GROUP BY visitor_id, session_id, referrer
		)
	`

	// Session duration query
	QuerySessionDuration = `
		SELECT avg(duration_seconds) as average_duration
		FROM (
			SELECT 
				session_id,
				dateDiff('second', min(timestamp), max(timestamp)) as duration_seconds
			FROM analytics.page_views
			WHERE website_id = ? 
			AND timestamp >= ?
			AND timestamp <= ?
			GROUP BY session_id
			HAVING count() > 1 AND duration_seconds > 0
		)
	`

	// User engagement metrics
	QueryEngagementMetrics = `
		SELECT 
			countIf(page_views = 1) as bounce_sessions,
			countIf(page_views > 1) as engaged_sessions,
			avg(page_views) as avg_pages_per_session,
			max(page_views) as max_pages_per_session
		FROM (
			SELECT 
				session_id,
				count() as page_views
			FROM analytics.page_views
			WHERE website_id = ? 
			AND timestamp >= ?
			AND timestamp <= ?
			GROUP BY session_id
		)
	`
)

// Batch insert queries for high-performance data insertion
const (
	BatchInsertPageViews = `
		INSERT INTO analytics.page_views (
			id, website_id, session_id, visitor_id, timestamp, url, referrer, 
			user_agent, ip_address, country, region, city, device_type, browser, 
			os, screen_width, screen_height, created_at
		) VALUES
	`

	BatchInsertSessions = `
		INSERT INTO analytics.sessions (
			id, website_id, visitor_id, start_time, end_time, page_views, duration,
			referrer, utm_source, utm_medium, utm_campaign, utm_term, utm_content,
			country, device_type, browser, os, is_bounce, created_at, updated_at
		) VALUES
	`

	BatchInsertEvents = `
		INSERT INTO analytics.events (
			id, website_id, session_id, visitor_id, timestamp, event_type,
			event_name, url, meta_data, created_at
		) VALUES
	`
)

// Performance optimization queries
const (
	// Optimize table query to improve performance
	OptimizePageViewsTable = `OPTIMIZE TABLE analytics.page_views FINAL`
	OptimizeSessionsTable  = `OPTIMIZE TABLE analytics.sessions FINAL`
	OptimizeEventsTable    = `OPTIMIZE TABLE analytics.events FINAL`

	// Analyze table statistics for query optimization
	AnalyzePageViews = `ANALYZE TABLE analytics.page_views`
	AnalyzeSessions  = `ANALYZE TABLE analytics.sessions`
	AnalyzeEvents    = `ANALYZE TABLE analytics.events`
)

// Helper functions for query execution

func (oq *OptimizedQueries) GetActiveVisitors(ctx context.Context, websiteID string) (uint64, error) {
	var count uint64
	err := oq.client.Client.QueryRow(ctx, QueryActiveVisitors, websiteID).Scan(&count)
	return count, err
}

func (oq *OptimizedQueries) GetPageViews24h(ctx context.Context, websiteID string) (uint64, error) {
	var count uint64
	err := oq.client.Client.QueryRow(ctx, QueryPageViews24h, websiteID).Scan(&count)
	return count, err
}

func (oq *OptimizedQueries) GetOverviewMetrics(ctx context.Context, websiteID string, from, to time.Time) (map[string]interface{}, error) {
	var totalPageViews, uniqueVisitors, totalSessions uint64
	var bounceRate, avgPagesPerSession float64

	err := oq.client.Client.QueryRow(ctx, QueryOverviewMetrics, websiteID, from, to).Scan(
		&totalPageViews, &uniqueVisitors, &totalSessions, &bounceRate, &avgPagesPerSession)

	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"total_page_views":      totalPageViews,
		"unique_visitors":       uniqueVisitors,
		"total_sessions":        totalSessions,
		"bounce_rate":           bounceRate * 100, // Convert to percentage
		"avg_pages_per_session": avgPagesPerSession,
	}, nil
}

func (oq *OptimizedQueries) GetSessionDuration(ctx context.Context, websiteID string, from, to time.Time) (float64, error) {
	var avgDuration float64
	err := oq.client.Client.QueryRow(ctx, QuerySessionDuration, websiteID, from, to).Scan(&avgDuration)
	return avgDuration, err
}

// Database maintenance functions

func (oq *OptimizedQueries) OptimizeTables(ctx context.Context) error {
	queries := []string{
		OptimizePageViewsTable,
		OptimizeSessionsTable,
		OptimizeEventsTable,
	}

	for _, query := range queries {
		if err := oq.client.Client.Exec(ctx, query); err != nil {
			return fmt.Errorf("failed to optimize table: %w", err)
		}
	}

	return nil
}

func (oq *OptimizedQueries) AnalyzeTables(ctx context.Context) error {
	queries := []string{
		AnalyzePageViews,
		AnalyzeSessions,
		AnalyzeEvents,
	}

	for _, query := range queries {
		if err := oq.client.Client.Exec(ctx, query); err != nil {
			return fmt.Errorf("failed to analyze table: %w", err)
		}
	}

	return nil
}
