package services

import (
	"context"
	"fmt"
	"log"
	"time"

	"ghostscript-analytics/internal/database"
	"ghostscript-analytics/internal/models"
)

// RealtimeService handles real-time analytics data
type RealtimeService struct {
	clickhouse *database.ClickHouseClient
}

// NewRealtimeService creates a new real-time service
func NewRealtimeService() *RealtimeService {
	return &RealtimeService{
		clickhouse: database.GetClickHouseClient(),
	}
}

// GetRealtimeStats retrieves current real-time statistics for a website
func (rs *RealtimeService) GetRealtimeStats(ctx context.Context, websiteID string) (*models.RealtimeStats, error) {
	now := time.Now()

	// Get active visitors (last 5 minutes)
	activeVisitors, err := rs.getActiveVisitors(ctx, websiteID)
	if err != nil {
		log.Printf("Error getting active visitors: %v", err)
		activeVisitors = 0
	}

	// Get page views in last 24 hours
	pageViews24h, err := rs.getPageViews24h(ctx, websiteID)
	if err != nil {
		log.Printf("Error getting page views 24h: %v", err)
		pageViews24h = 0
	}

	// Get top pages (last 24 hours for demo - has data)
	topPages, err := rs.getTopPages(ctx, websiteID, 1440) // 24 hours = 1440 minutes
	if err != nil {
		log.Printf("Error getting top pages: %v", err)
		topPages = []models.TopPage{}
	}

	// Get top countries (last 24 hours for demo - has data)
	topCountries, err := rs.getTopCountries(ctx, websiteID, 1440)
	if err != nil {
		log.Printf("Error getting top countries: %v", err)
		topCountries = []models.TopCountry{}
	}

	// Get top referrers (last 24 hours for demo - has data)
	topReferrers, err := rs.getTopReferrers(ctx, websiteID, 1440)
	if err != nil {
		log.Printf("Error getting top referrers: %v", err)
		topReferrers = []models.TopReferrer{}
	}

	return &models.RealtimeStats{
		WebsiteID:        websiteID,
		ActiveVisitors:   activeVisitors,
		PageViewsLast24h: pageViews24h,
		TopPages:         topPages,
		TopCountries:     topCountries,
		TopReferrers:     topReferrers,
		LastUpdated:      now,
	}, nil
}

// getActiveVisitors counts unique visitors in the last 5 minutes
func (rs *RealtimeService) getActiveVisitors(ctx context.Context, websiteID string) (uint64, error) {
	query := `
		SELECT COUNT(DISTINCT visitor_id) as active_visitors
		FROM analytics.page_views 
		WHERE website_id = ? 
		AND timestamp >= now() - INTERVAL 5 MINUTE
	`

	rows, err := rs.clickhouse.Client.Query(ctx, query, websiteID)
	if err != nil {
		return 0, fmt.Errorf("failed to query active visitors: %w", err)
	}
	defer rows.Close()

	var activeVisitors uint64
	if rows.Next() {
		if err := rows.Scan(&activeVisitors); err != nil {
			return 0, fmt.Errorf("failed to scan active visitors: %w", err)
		}
	}

	return activeVisitors, nil
}

// getPageViews24h counts total page views in the last 24 hours
func (rs *RealtimeService) getPageViews24h(ctx context.Context, websiteID string) (uint64, error) {
	query := `
		SELECT COUNT(*) as page_views_24h
		FROM analytics.page_views 
		WHERE website_id = ? 
		AND timestamp >= now() - INTERVAL 24 HOUR
	`

	rows, err := rs.clickhouse.Client.Query(ctx, query, websiteID)
	if err != nil {
		return 0, fmt.Errorf("failed to query page views 24h: %w", err)
	}
	defer rows.Close()

	var pageViews24h uint64
	if rows.Next() {
		if err := rows.Scan(&pageViews24h); err != nil {
			return 0, fmt.Errorf("failed to scan page views 24h: %w", err)
		}
	}

	return pageViews24h, nil
}

// getTopPages retrieves top pages in the last N minutes
func (rs *RealtimeService) getTopPages(ctx context.Context, websiteID string, minutes int) ([]models.TopPage, error) {
	query := `
		SELECT 
			url,
			COUNT(*) as page_views
		FROM analytics.page_views 
		WHERE website_id = ? 
		AND timestamp >= now() - INTERVAL ? MINUTE
		GROUP BY url 
		ORDER BY page_views DESC 
		LIMIT 10
	`

	rows, err := rs.clickhouse.Client.Query(ctx, query, websiteID, minutes)
	if err != nil {
		return nil, fmt.Errorf("failed to query top pages: %w", err)
	}
	defer rows.Close()

	var topPages []models.TopPage
	for rows.Next() {
		var page models.TopPage
		if err := rows.Scan(&page.URL, &page.PageViews); err != nil {
			log.Printf("Error scanning top page: %v", err)
			continue
		}
		topPages = append(topPages, page)
	}

	return topPages, nil
}

// getTopCountries retrieves top countries in the last N minutes
func (rs *RealtimeService) getTopCountries(ctx context.Context, websiteID string, minutes int) ([]models.TopCountry, error) {
	query := `
		SELECT 
			country,
			COUNT(DISTINCT visitor_id) as visitors
		FROM analytics.page_views 
		WHERE website_id = ? 
		AND timestamp >= now() - INTERVAL ? MINUTE
		AND country != ''
		GROUP BY country 
		ORDER BY visitors DESC 
		LIMIT 10
	`

	rows, err := rs.clickhouse.Client.Query(ctx, query, websiteID, minutes)
	if err != nil {
		return nil, fmt.Errorf("failed to query top countries: %w", err)
	}
	defer rows.Close()

	var topCountries []models.TopCountry
	for rows.Next() {
		var country models.TopCountry
		if err := rows.Scan(&country.Country, &country.Visitors); err != nil {
			log.Printf("Error scanning top country: %v", err)
			continue
		}
		topCountries = append(topCountries, country)
	}

	return topCountries, nil
}

// getTopReferrers retrieves top referrers in the last N minutes
func (rs *RealtimeService) getTopReferrers(ctx context.Context, websiteID string, minutes int) ([]models.TopReferrer, error) {
	query := `
		SELECT 
			referrer,
			COUNT(DISTINCT visitor_id) as visitors
		FROM analytics.page_views 
		WHERE website_id = ? 
		AND timestamp >= now() - INTERVAL ? MINUTE
		AND referrer != ''
		GROUP BY referrer 
		ORDER BY visitors DESC 
		LIMIT 10
	`

	rows, err := rs.clickhouse.Client.Query(ctx, query, websiteID, minutes)
	if err != nil {
		return nil, fmt.Errorf("failed to query top referrers: %w", err)
	}
	defer rows.Close()

	var topReferrers []models.TopReferrer
	for rows.Next() {
		var referrer models.TopReferrer
		if err := rows.Scan(&referrer.Referrer, &referrer.Visitors); err != nil {
			log.Printf("Error scanning top referrer: %v", err)
			continue
		}
		topReferrers = append(topReferrers, referrer)
	}

	return topReferrers, nil
}

// GetHourlyStats retrieves hourly statistics for the last 24 hours
func (rs *RealtimeService) GetHourlyStats(ctx context.Context, websiteID string) ([]models.HourlyStats, error) {
	query := `
		SELECT 
			toStartOfHour(timestamp) as hour,
			COUNT(*) as page_views,
			COUNT(DISTINCT visitor_id) as unique_visitors,
			COUNT(DISTINCT session_id) as sessions
		FROM analytics.page_views 
		WHERE website_id = ? 
		AND timestamp >= now() - INTERVAL 24 HOUR
		GROUP BY hour 
		ORDER BY hour ASC
	`

	rows, err := rs.clickhouse.Client.Query(ctx, query, websiteID)
	if err != nil {
		return nil, fmt.Errorf("failed to query hourly stats: %w", err)
	}
	defer rows.Close()

	var hourlyStats []models.HourlyStats
	for rows.Next() {
		var stats models.HourlyStats
		var hourTime time.Time

		if err := rows.Scan(&hourTime, &stats.PageViews, &stats.UniqueVisitors, &stats.Sessions); err != nil {
			log.Printf("Error scanning hourly stats: %v", err)
			continue
		}

		stats.WebsiteID = websiteID
		stats.Hour = hourTime.Format("2006-01-02 15:04:05")
		hourlyStats = append(hourlyStats, stats)
	}

	return hourlyStats, nil
}

// StartRealtimeUpdater starts a goroutine that periodically updates real-time data
func (rs *RealtimeService) StartRealtimeUpdater(ctx context.Context, websiteID string, updateInterval time.Duration, callback func(*models.RealtimeStats)) {
	ticker := time.NewTicker(updateInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			stats, err := rs.GetRealtimeStats(ctx, websiteID)
			if err != nil {
				log.Printf("Error getting real-time stats for website %s: %v", websiteID, err)
				continue
			}
			callback(stats)
		}
	}
}
