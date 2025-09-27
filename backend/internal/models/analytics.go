package models

import (
	"time"
)

// PageView represents a single page view event
type PageView struct {
	ID           string    `json:"id"`
	WebsiteID    string    `json:"website_id"`
	SessionID    string    `json:"session_id"`
	VisitorID    string    `json:"visitor_id"`
	Timestamp    time.Time `json:"timestamp"`
	URL          string    `json:"url"`
	Referrer     string    `json:"referrer"`
	UserAgent    string    `json:"user_agent"`
	IPAddress    string    `json:"ip_address"`
	Country      string    `json:"country"`
	Region       string    `json:"region"`
	City         string    `json:"city"`
	DeviceType   string    `json:"device_type"`
	Browser      string    `json:"browser"`
	OS           string    `json:"os"`
	ScreenWidth  uint16    `json:"screen_width"`
	ScreenHeight uint16    `json:"screen_height"`
	CreatedAt    time.Time `json:"created_at"`
}

// Session represents a user session
type Session struct {
	ID          string     `json:"id"`
	WebsiteID   string     `json:"website_id"`
	VisitorID   string     `json:"visitor_id"`
	StartTime   time.Time  `json:"start_time"`
	EndTime     *time.Time `json:"end_time"`
	PageViews   uint32     `json:"page_views"`
	Duration    uint32     `json:"duration"`
	Referrer    string     `json:"referrer"`
	UTMSource   string     `json:"utm_source"`
	UTMMedium   string     `json:"utm_medium"`
	UTMCampaign string     `json:"utm_campaign"`
	UTMTerm     string     `json:"utm_term"`
	UTMContent  string     `json:"utm_content"`
	Country     string     `json:"country"`
	DeviceType  string     `json:"device_type"`
	Browser     string     `json:"browser"`
	OS          string     `json:"os"`
	IsBounce    uint8      `json:"is_bounce"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// Event represents a custom analytics event
type Event struct {
	ID        string    `json:"id"`
	WebsiteID string    `json:"website_id"`
	SessionID string    `json:"session_id"`
	VisitorID string    `json:"visitor_id"`
	Timestamp time.Time `json:"timestamp"`
	EventType string    `json:"event_type"`
	EventName string    `json:"event_name"`
	URL       string    `json:"url"`
	MetaData  string    `json:"meta_data"` // JSON string for additional data
	CreatedAt time.Time `json:"created_at"`
}

// DailyStats represents aggregated daily statistics
type DailyStats struct {
	WebsiteID      string  `json:"website_id"`
	Date           string  `json:"date"`
	PageViews      uint64  `json:"page_views"`
	UniqueVisitors uint64  `json:"unique_visitors"`
	Sessions       uint64  `json:"sessions"`
	BounceRate     float64 `json:"bounce_rate"`
}

// HourlyStats represents aggregated hourly statistics for real-time data
type HourlyStats struct {
	WebsiteID      string `json:"website_id"`
	Hour           string `json:"hour"`
	PageViews      uint64 `json:"page_views"`
	UniqueVisitors uint64 `json:"unique_visitors"`
	Sessions       uint64 `json:"sessions"`
}

// RealtimeStats represents current real-time analytics data
type RealtimeStats struct {
	WebsiteID        string        `json:"website_id"`
	ActiveVisitors   uint64        `json:"active_visitors"`
	PageViewsLast24h uint64        `json:"page_views_last_24h"`
	TopPages         []TopPage     `json:"top_pages"`
	TopCountries     []TopCountry  `json:"top_countries"`
	TopReferrers     []TopReferrer `json:"top_referrers"`
	LastUpdated      time.Time     `json:"last_updated"`
}

type TopPage struct {
	URL       string `json:"url"`
	PageViews uint64 `json:"page_views"`
}

type TopCountry struct {
	Country  string `json:"country"`
	Visitors uint64 `json:"visitors"`
}

type TopReferrer struct {
	Referrer string `json:"referrer"`
	Visitors uint64 `json:"visitors"`
}

// AnalyticsOverview represents dashboard overview data
type AnalyticsOverview struct {
	WebsiteID          string          `json:"website_id"`
	DateRange          DateRange       `json:"date_range"`
	TotalPageViews     int64           `json:"total_page_views"`
	UniqueVisitors     int64           `json:"unique_visitors"`
	TotalSessions      int64           `json:"total_sessions"`
	BounceRate         float64         `json:"bounce_rate"`
	AverageSessionTime float64         `json:"average_session_time"`
	PageViewsChart     []ChartPoint    `json:"page_views_chart"`
	TopPages           []PageStats     `json:"top_pages"`
	TopReferrers       []ReferrerStats `json:"top_referrers"`
	TopCountries       []CountryStats  `json:"top_countries"`
	DeviceBreakdown    []DeviceStats   `json:"device_breakdown"`
	BrowserBreakdown   []BrowserStats  `json:"browser_breakdown"`
}

type DateRange struct {
	From string `json:"from"`
	To   string `json:"to"`
}

type ChartPoint struct {
	Date  string `json:"date"`
	Value int64  `json:"value"`
}

type PageStats struct {
	URL            string  `json:"url"`
	Title          string  `json:"title"`
	PageViews      int64   `json:"page_views"`
	UniqueVisitors int64   `json:"unique_visitors"`
	AverageTime    float64 `json:"average_time"`
	BounceRate     float64 `json:"bounce_rate"`
	ExitRate       float64 `json:"exit_rate"`
	Percentage     float64 `json:"percentage"`
}

type ReferrerStats struct {
	Referrer   string  `json:"referrer"`
	Domain     string  `json:"domain"`
	Visitors   int64   `json:"visitors"`
	PageViews  int64   `json:"page_views"`
	Sessions   int64   `json:"sessions"`
	Percentage float64 `json:"percentage"`
}

type CountryStats struct {
	Country     string  `json:"country"`
	CountryCode string  `json:"country_code"`
	Visitors    int64   `json:"visitors"`
	PageViews   int64   `json:"page_views"`
	Sessions    int64   `json:"sessions"`
	BounceRate  float64 `json:"bounce_rate"`
	Percentage  float64 `json:"percentage"`
}

type DeviceStats struct {
	DeviceType string  `json:"device_type"`
	Visitors   int64   `json:"visitors"`
	PageViews  int64   `json:"page_views"`
	Sessions   int64   `json:"sessions"`
	BounceRate float64 `json:"bounce_rate"`
	Percentage float64 `json:"percentage"`
}

type BrowserStats struct {
	Browser    string  `json:"browser"`
	Version    string  `json:"version"`
	Visitors   int64   `json:"visitors"`
	PageViews  int64   `json:"page_views"`
	Sessions   int64   `json:"sessions"`
	Percentage float64 `json:"percentage"`
}

// TrackingEvent represents an incoming tracking event from the frontend
type TrackingEvent struct {
	WebsiteID    string            `json:"website_id" binding:"required"`
	URL          string            `json:"url" binding:"required"`
	Referrer     string            `json:"referrer"`
	UserAgent    string            `json:"user_agent"`
	ScreenWidth  uint16            `json:"screen_width"`
	ScreenHeight uint16            `json:"screen_height"`
	Language     string            `json:"language"`
	Timezone     string            `json:"timezone"`
	VisitorID    string            `json:"visitor_id"`
	SessionID    string            `json:"session_id"`
	EventType    string            `json:"event_type"` // 'pageview', 'event'
	EventName    string            `json:"event_name,omitempty"`
	MetaData     map[string]string `json:"meta_data,omitempty"`
}

// EventsStats represents events analytics data (Pro+ feature)
type EventsStats struct {
	WebsiteID   string               `json:"website_id"`
	TotalEvents uint64               `json:"total_events"`
	TopEvents   []TopEvent           `json:"top_events"`
	Timeline    []EventTimelinePoint `json:"timeline"`
	LastUpdated time.Time            `json:"last_updated"`
}

type TopEvent struct {
	EventName string `json:"event_name"`
	Count     uint64 `json:"count"`
}

type EventTimelinePoint struct {
	Date  string `json:"date"`
	Count uint64 `json:"count"`
}
