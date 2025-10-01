package services

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/url"
	"strings"
	"time"

	"ghostscript-analytics/internal/database"
	"ghostscript-analytics/internal/models"

	"github.com/google/uuid"
	"github.com/mileusna/useragent"
)

// TrackingService handles analytics data collection and processing
type TrackingService struct {
	websiteService      *WebsiteService
	enforcementService  *UsageEnforcementService
	subscriptionService *SubscriptionService
}

// NewTrackingService creates a new tracking service
func NewTrackingService() *TrackingService {
	return &TrackingService{
		websiteService:      NewWebsiteService(),
		enforcementService:  NewUsageEnforcementService(),
		subscriptionService: NewSubscriptionService(),
	}
}

// ProcessPageView processes and stores a page view
func (s *TrackingService) ProcessPageView(req *models.PageViewRequest, clientIP string) (*models.TrackingResponse, error) {
	// Validate tracking ID
	website, err := s.websiteService.GetWebsiteByTrackingID(req.TrackingID)
	if err != nil {
		return &models.TrackingResponse{
			Success: false,
			Message: "Invalid tracking ID",
		}, err
	}

	// Check usage limits before processing (using website owner's user ID)
	if err := s.enforcementService.EnforcePageViewLimit(website.UserID); err != nil {
		log.Printf("Page view blocked for user %d (website: %s): %v", website.UserID, website.TrackingID, err)
		return &models.TrackingResponse{
			Success:       false,
			Message:       "Page view limit exceeded. Please upgrade your plan to continue tracking.",
			LimitExceeded: true,
		}, nil // Don't return error to avoid 500, but indicate limit exceeded
	}

	// Generate IDs if not provided
	sessionID := req.SessionID
	if sessionID == "" {
		sessionID = s.generateSessionID()
	}

	visitorID := req.VisitorID
	if visitorID == "" {
		visitorID = s.generateVisitorID()
	}

	// Process user agent
	ua := useragent.Parse(req.UserAgent)

	// Get geo location from IP (simplified - you might want to use a proper geo service)
	geoData := s.getGeoFromIP(clientIP)

	// Extract UTM parameters from URL
	utmParams := s.extractUTMParameters(req.URL)

	// Create processed page view
	pageView := models.ProcessedPageView{
		ID:           uuid.New().String(),
		WebsiteID:    website.TrackingID,
		SessionID:    sessionID,
		VisitorID:    visitorID,
		URL:          req.URL,
		Title:        req.Title,
		Referrer:     req.Referrer,
		UserAgent:    req.UserAgent,
		Language:     req.Language,
		IPAddress:    clientIP,
		Country:      geoData.Country,
		Region:       geoData.Region,
		City:         geoData.City,
		DeviceType:   s.getDeviceType(ua),
		Browser:      fmt.Sprintf("%s %s", ua.Name, ua.Version),
		OS:           fmt.Sprintf("%s %s", ua.OS, ua.OSVersion),
		ScreenWidth:  uint16(req.ScreenWidth),
		ScreenHeight: uint16(req.ScreenHeight),
		UTMSource:    utmParams["utm_source"],
		UTMMedium:    utmParams["utm_medium"],
		UTMCampaign:  utmParams["utm_campaign"],
		UTMContent:   utmParams["utm_content"],
		UTMTerm:      utmParams["utm_term"],
		Timestamp:    time.Now().UTC(),
	}

	// Store in ClickHouse
	if err := s.storePageView(&pageView); err != nil {
		log.Printf("Error storing page view: %v", err)
		return &models.TrackingResponse{
			Success: false,
			Message: "Failed to store page view",
		}, err
	}

	// Increment usage counter after successful storage
	if err := s.enforcementService.IncrementPageViewUsage(website.UserID, website.TrackingID); err != nil {
		log.Printf("Warning: Failed to increment page view usage for user %d: %v", website.UserID, err)
		// Don't fail the request if usage increment fails
	}

	return &models.TrackingResponse{
		Success:   true,
		SessionID: sessionID,
		VisitorID: visitorID,
	}, nil
}

// ProcessEvent processes and stores a custom event
func (s *TrackingService) ProcessEvent(req *models.EventRequest, clientIP string) (*models.TrackingResponse, error) {
	// Validate tracking ID
	website, err := s.websiteService.GetWebsiteByTrackingID(req.TrackingID)
	if err != nil {
		return &models.TrackingResponse{
			Success: false,
			Message: "Invalid tracking ID",
		}, err
	}

	// Check if user has events feature (Pro+ plan required)
	subscription, err := s.subscriptionService.GetUserSubscription(website.UserID)
	if err != nil {
		log.Printf("Failed to check subscription for event tracking: %v", err)
		return &models.TrackingResponse{
			Success: false,
			Message: "Failed to verify subscription status",
		}, nil
	}

	// Block event tracking for users without the events feature
	if subscription == nil || !subscription.Plan.FeatureEvents {
		log.Printf("Event tracking blocked for user %d (website: %s): requires Pro plan or higher", website.UserID, website.TrackingID)
		return &models.TrackingResponse{
			Success: false,
			Message: "Custom events tracking requires Pro plan or higher. Please upgrade to access this feature.",
		}, nil
	}

	// Generate IDs if not provided
	sessionID := req.SessionID
	if sessionID == "" {
		sessionID = s.generateSessionID()
	}

	visitorID := req.VisitorID
	if visitorID == "" {
		visitorID = s.generateVisitorID()
	}

	// Process user agent
	ua := useragent.Parse(req.UserAgent)

	// Get geo location from IP
	geoData := s.getGeoFromIP(clientIP)

	// Create processed event
	event := models.ProcessedEvent{
		ID:         uuid.New().String(),
		WebsiteID:  website.TrackingID,
		SessionID:  sessionID,
		VisitorID:  visitorID,
		EventName:  req.EventName,
		EventValue: req.EventValue,
		URL:        req.URL,
		UserAgent:  req.UserAgent,
		Country:    geoData.Country,
		Region:     geoData.Region,
		City:       geoData.City,
		DeviceType: s.getDeviceType(ua),
		Browser:    fmt.Sprintf("%s %s", ua.Name, ua.Version),
		OS:         fmt.Sprintf("%s %s", ua.OS, ua.OSVersion),
		Timestamp:  time.Now().UTC(),
	}

	// Store in ClickHouse
	if err := s.storeEvent(&event); err != nil {
		log.Printf("Error storing event: %v", err)
		return &models.TrackingResponse{
			Success: false,
			Message: "Failed to store event",
		}, err
	}

	return &models.TrackingResponse{
		Success:   true,
		SessionID: sessionID,
		VisitorID: visitorID,
	}, nil
}

// ValidateOrigin checks if the request origin is allowed for the tracking ID
func (s *TrackingService) ValidateOrigin(trackingID, origin string) bool {
	website, err := s.websiteService.GetWebsiteByTrackingID(trackingID)
	if err != nil {
		log.Printf("ValidateOrigin: Failed to get website for tracking ID %s: %v", trackingID, err)
		return false
	}

	if origin == "" {
		log.Printf("ValidateOrigin: Empty origin for tracking ID %s", trackingID)
		return false
	}

	// Parse origin URL
	originURL, err := url.Parse(origin)
	if err != nil {
		log.Printf("ValidateOrigin: Failed to parse origin %s: %v", origin, err)
		return false
	}

	// Check if origin domain matches website domain
	websiteDomain := strings.ToLower(website.Domain)
	originDomain := strings.ToLower(originURL.Host)

	log.Printf("ValidateOrigin: Comparing website domain '%s' with origin domain '%s'", websiteDomain, originDomain)

	// Remove www prefix for comparison
	websiteDomain = strings.TrimPrefix(websiteDomain, "www.")
	originDomain = strings.TrimPrefix(originDomain, "www.")

	// Handle localhost with any port for development
	if websiteDomain == "localhost" || strings.Contains(originDomain, "localhost") {
		log.Printf("ValidateOrigin: Allowing localhost development origin %s for website domain %s", originDomain, websiteDomain)
		return true
	}

	// Allow all origins for development (temporary)
	if websiteDomain == "localhost" || originDomain == "localhost:5173" {
		log.Printf("ValidateOrigin: Development mode - allowing origin %s", originDomain)
		return true
	}

	// Allow exact match or subdomain
	isAllowed := originDomain == websiteDomain || strings.HasSuffix(originDomain, "."+websiteDomain)
	log.Printf("ValidateOrigin: Domain match result: %v", isAllowed)
	return isAllowed
}

// Helper functions

func (s *TrackingService) generateSessionID() string {
	return "sess_" + strings.ReplaceAll(uuid.New().String(), "-", "")[:16]
}

func (s *TrackingService) generateVisitorID() string {
	return "vis_" + strings.ReplaceAll(uuid.New().String(), "-", "")[:16]
}

func (s *TrackingService) getDeviceType(ua useragent.UserAgent) string {
	if ua.Mobile {
		return "mobile"
	}
	if ua.Tablet {
		return "tablet"
	}
	if ua.Desktop {
		return "desktop"
	}
	return "unknown"
}

type GeoData struct {
	Country string
	Region  string
	City    string
}

func (s *TrackingService) getGeoFromIP(ip string) GeoData {
	// Simplified geo detection - in production you'd use a service like MaxMind GeoIP
	if ip == "127.0.0.1" || ip == "::1" || strings.HasPrefix(ip, "192.168.") {
		return GeoData{
			Country: "Unknown",
			Region:  "Unknown",
			City:    "Unknown",
		}
	}

	// For demo purposes, return sample data
	return GeoData{
		Country: "US",
		Region:  "California",
		City:    "San Francisco",
	}
}

// extractUTMParameters extracts UTM campaign parameters from a URL
func (s *TrackingService) extractUTMParameters(pageURL string) map[string]string {
	utmParams := map[string]string{
		"utm_source":   "",
		"utm_medium":   "",
		"utm_campaign": "",
		"utm_content":  "",
		"utm_term":     "",
	}

	// Parse the URL
	parsedURL, err := url.Parse(pageURL)
	if err != nil {
		log.Printf("Failed to parse URL for UTM parameters: %v", err)
		return utmParams
	}

	// Extract query parameters
	queryParams := parsedURL.Query()

	// Get UTM parameters if they exist
	if source := queryParams.Get("utm_source"); source != "" {
		utmParams["utm_source"] = source
	}
	if medium := queryParams.Get("utm_medium"); medium != "" {
		utmParams["utm_medium"] = medium
	}
	if campaign := queryParams.Get("utm_campaign"); campaign != "" {
		utmParams["utm_campaign"] = campaign
	}
	if content := queryParams.Get("utm_content"); content != "" {
		utmParams["utm_content"] = content
	}
	if term := queryParams.Get("utm_term"); term != "" {
		utmParams["utm_term"] = term
	}

	return utmParams
}

func (s *TrackingService) storePageView(pageView *models.ProcessedPageView) error {
	ctx := context.Background()
	clickhouse := database.GetClickHouse()

	// Handle test environment where ClickHouse is not initialized
	if clickhouse == nil {
		log.Printf("ClickHouse not available, skipping page view storage for website %s (test mode)", pageView.WebsiteID)
		return nil
	}

	query := `
		INSERT INTO analytics.page_views (
			id, website_id, session_id, visitor_id, timestamp, url, referrer,
			user_agent, ip_address, country, region, city, device_type,
			browser, os, screen_width, screen_height,
			utm_source, utm_medium, utm_campaign, utm_content, utm_term, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	err := clickhouse.Exec(ctx, query,
		pageView.ID,
		pageView.WebsiteID,
		pageView.SessionID,
		pageView.VisitorID,
		pageView.Timestamp,
		pageView.URL,
		pageView.Referrer,
		pageView.UserAgent,
		pageView.IPAddress,
		pageView.Country,
		pageView.Region,
		pageView.City,
		pageView.DeviceType,
		pageView.Browser,
		pageView.OS,
		pageView.ScreenWidth,
		pageView.ScreenHeight,
		pageView.UTMSource,
		pageView.UTMMedium,
		pageView.UTMCampaign,
		pageView.UTMContent,
		pageView.UTMTerm,
		pageView.Timestamp, // created_at
	)

	return err
}

func (s *TrackingService) storeEvent(event *models.ProcessedEvent) error {
	ctx := context.Background()
	clickhouse := database.GetClickHouse()

	query := `
		INSERT INTO analytics.events (
			website_id, session_id, visitor_id, timestamp, event_type, event_name,
			url, meta_data
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`

	err := clickhouse.Exec(ctx, query,
		event.WebsiteID,
		event.SessionID,
		event.VisitorID,
		event.Timestamp,
		"custom", // event_type
		event.EventName,
		event.URL,
		"", // meta_data - empty for now, can be used for additional event data
	)

	return err
}

// IsDoNotTrack checks if Do Not Track is enabled
func (s *TrackingService) IsDoNotTrack(dntHeader string) bool {
	return dntHeader == "1"
}

// AnonymizeIP removes the last octet of an IPv4 address or last 80 bits of IPv6
func (s *TrackingService) AnonymizeIP(ip string) string {
	parsedIP := net.ParseIP(ip)
	if parsedIP == nil {
		return "0.0.0.0"
	}

	if parsedIP.To4() != nil {
		// IPv4 - zero out last octet
		return fmt.Sprintf("%d.%d.%d.0", parsedIP[12], parsedIP[13], parsedIP[14])
	} else {
		// IPv6 - zero out last 80 bits (keep first 48 bits)
		return fmt.Sprintf("%02x%02x:%02x%02x:%02x%02x::",
			parsedIP[0], parsedIP[1], parsedIP[2], parsedIP[3],
			parsedIP[4], parsedIP[5])
	}
}
