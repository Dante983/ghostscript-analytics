package models

import "time"

// PageViewRequest represents an incoming page view tracking request
type PageViewRequest struct {
	TrackingID   string            `json:"tracking_id" binding:"required"`
	URL          string            `json:"url" binding:"required"`
	Title        string            `json:"title"`
	Referrer     string            `json:"referrer"`
	UserAgent    string            `json:"user_agent"`
	Language     string            `json:"language"`
	ScreenWidth  int               `json:"screen_width"`
	ScreenHeight int               `json:"screen_height"`
	SessionID    string            `json:"session_id"`
	VisitorID    string            `json:"visitor_id"`
	Timestamp    int64             `json:"timestamp"`
	CustomData   map[string]string `json:"custom_data,omitempty"`
}

// EventRequest represents an incoming custom event tracking request
type EventRequest struct {
	TrackingID string            `json:"tracking_id" binding:"required"`
	EventName  string            `json:"event_name" binding:"required"`
	EventValue string            `json:"event_value,omitempty"`
	URL        string            `json:"url" binding:"required"`
	UserAgent  string            `json:"user_agent"`
	SessionID  string            `json:"session_id"`
	VisitorID  string            `json:"visitor_id"`
	Timestamp  int64             `json:"timestamp"`
	CustomData map[string]string `json:"custom_data,omitempty"`
}

// TrackingResponse represents the response to tracking requests
type TrackingResponse struct {
	Success       bool   `json:"success"`
	Message       string `json:"message,omitempty"`
	SessionID     string `json:"session_id,omitempty"`
	VisitorID     string `json:"visitor_id,omitempty"`
	LimitExceeded bool   `json:"limit_exceeded,omitempty"`
}

// TrackingSession represents a user session for tracking (to avoid conflict with analytics.Session)
type TrackingSession struct {
	ID        string    `json:"id"`
	VisitorID string    `json:"visitor_id"`
	WebsiteID string    `json:"website_id"`
	StartTime time.Time `json:"start_time"`
	EndTime   time.Time `json:"end_time"`
	PageViews int       `json:"page_views"`
	Events    int       `json:"events"`
	Referrer  string    `json:"referrer"`
	UserAgent string    `json:"user_agent"`
	Language  string    `json:"language"`
	Country   string    `json:"country"`
	Region    string    `json:"region"`
	City      string    `json:"city"`
}

// ProcessedPageView represents a processed page view for ClickHouse storage
type ProcessedPageView struct {
	ID           string `json:"id"`
	WebsiteID    string `json:"website_id"`
	SessionID    string `json:"session_id"`
	VisitorID    string `json:"visitor_id"`
	URL          string `json:"url"`
	Title        string `json:"title"`
	Referrer     string `json:"referrer"`
	UserAgent    string `json:"user_agent"`
	Language     string `json:"language"`
	IPAddress    string `json:"ip_address"`
	Country      string `json:"country"`
	Region       string `json:"region"`
	City         string `json:"city"`
	DeviceType   string `json:"device_type"`
	Browser      string `json:"browser"`
	OS           string `json:"os"`
	ScreenWidth  uint16 `json:"screen_width"`
	ScreenHeight uint16 `json:"screen_height"`
	// UTM parameters for campaign tracking
	UTMSource   string    `json:"utm_source"`
	UTMMedium   string    `json:"utm_medium"`
	UTMCampaign string    `json:"utm_campaign"`
	UTMContent  string    `json:"utm_content"`
	UTMTerm     string    `json:"utm_term"`
	Timestamp   time.Time `json:"timestamp"`
}

// ProcessedEvent represents a processed event for ClickHouse storage
type ProcessedEvent struct {
	ID         string    `json:"id"`
	WebsiteID  string    `json:"website_id"`
	SessionID  string    `json:"session_id"`
	VisitorID  string    `json:"visitor_id"`
	EventName  string    `json:"event_name"`
	EventValue string    `json:"event_value"`
	URL        string    `json:"url"`
	UserAgent  string    `json:"user_agent"`
	Country    string    `json:"country"`
	Region     string    `json:"region"`
	City       string    `json:"city"`
	DeviceType string    `json:"device_type"`
	Browser    string    `json:"browser"`
	OS         string    `json:"os"`
	Timestamp  time.Time `json:"timestamp"`
}
