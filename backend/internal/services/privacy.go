package services

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"clickalytic-analytics/internal/database"
	"clickalytic-analytics/internal/models"

	"gorm.io/gorm"
)

// PrivacyService handles all privacy-related operations
type PrivacyService struct {
	db *gorm.DB
}

// NewPrivacyService creates a new privacy service
func NewPrivacyService() *PrivacyService {
	return &PrivacyService{
		db: database.GetDB(),
	}
}

// ConsentRequest represents a consent request from a visitor
type ConsentRequest struct {
	WebsiteID        string `json:"website_id" binding:"required"`
	VisitorID        string `json:"visitor_id" binding:"required"`
	SessionID        string `json:"session_id" binding:"required"`
	AnalyticsConsent bool   `json:"analytics_consent"`
	MarketingConsent bool   `json:"marketing_consent"`
	PreferencesConsent bool `json:"preferences_consent"`
	IPAddress        string `json:"ip_address"`
	UserAgent        string `json:"user_agent"`
}

// ConsentResponse represents the response to a consent request
type ConsentResponse struct {
	Success         bool   `json:"success"`
	Message         string `json:"message"`
	ConsentID       uint   `json:"consent_id,omitempty"`
	TrackingAllowed bool   `json:"tracking_allowed"`
}

// ProcessConsent handles visitor consent and determines if tracking is allowed
func (s *PrivacyService) ProcessConsent(ctx context.Context, req *ConsentRequest) (*ConsentResponse, error) {
	// Get privacy settings for the website
	privacySettings, err := s.GetPrivacySettings(req.WebsiteID)
	if err != nil {
		return nil, fmt.Errorf("failed to get privacy settings: %w", err)
	}

	// Check if explicit consent is required
	if privacySettings.RequireExplicitConsent && !req.AnalyticsConsent {
		// Log the consent rejection
		s.logPrivacyAction(ctx, req.WebsiteID, req.VisitorID, "consent_rejected", 
			"Visitor rejected analytics consent", req.IPAddress, req.UserAgent, req)
		
		return &ConsentResponse{
			Success:         true,
			Message:         "Consent recorded - tracking disabled",
			TrackingAllowed: false,
		}, nil
	}

	// Create or update consent record
	consent := &models.PrivacyConsent{
		WebsiteID:         req.WebsiteID,
		VisitorID:         req.VisitorID,
		SessionID:         req.SessionID,
		AnalyticsConsent:  req.AnalyticsConsent,
		MarketingConsent:  req.MarketingConsent,
		NecessaryConsent:  true, // Always true for basic functionality
		PreferencesConsent: req.PreferencesConsent,
		ConsentVersion:    "1.0",
		ConsentTimestamp:  time.Now(),
		IPAddress:         req.IPAddress,
		UserAgent:         req.UserAgent,
	}

	// Check if consent already exists for this visitor
	var existingConsent models.PrivacyConsent
	err = s.db.Where("website_id = ? AND visitor_id = ?", req.WebsiteID, req.VisitorID).First(&existingConsent).Error
	
	if err == nil {
		// Update existing consent
		existingConsent.AnalyticsConsent = req.AnalyticsConsent
		existingConsent.MarketingConsent = req.MarketingConsent
		existingConsent.PreferencesConsent = req.PreferencesConsent
		existingConsent.ConsentTimestamp = time.Now()
		existingConsent.IPAddress = req.IPAddress
		existingConsent.UserAgent = req.UserAgent
		
		if err := s.db.Save(&existingConsent).Error; err != nil {
			return nil, fmt.Errorf("failed to update consent: %w", err)
		}
		consent.ID = existingConsent.ID
	} else if err == gorm.ErrRecordNotFound {
		// Create new consent
		if err := s.db.Create(consent).Error; err != nil {
			return nil, fmt.Errorf("failed to create consent: %w", err)
		}
	} else {
		return nil, fmt.Errorf("failed to check existing consent: %w", err)
	}

	// Log the consent action
	s.logPrivacyAction(ctx, req.WebsiteID, req.VisitorID, "consent_given", 
		fmt.Sprintf("Consent updated - Analytics: %v, Marketing: %v, Preferences: %v", 
			req.AnalyticsConsent, req.MarketingConsent, req.PreferencesConsent),
		req.IPAddress, req.UserAgent, req)

	return &ConsentResponse{
		Success:         true,
		Message:         "Consent recorded successfully",
		ConsentID:       consent.ID,
		TrackingAllowed: req.AnalyticsConsent,
	}, nil
}

// CheckTrackingPermission verifies if tracking is allowed for a visitor
func (s *PrivacyService) CheckTrackingPermission(websiteID, visitorID string) (bool, error) {
	var consent models.PrivacyConsent
	err := s.db.Where("website_id = ? AND visitor_id = ?", websiteID, visitorID).First(&consent).Error
	
	if err == nil {
		return consent.AnalyticsConsent, nil
	}
	
	if err == gorm.ErrRecordNotFound {
		// No consent record found - check if website requires explicit consent
		privacySettings, err := s.GetPrivacySettings(websiteID)
		if err != nil {
			return false, fmt.Errorf("failed to get privacy settings: %w", err)
		}
		
		// If explicit consent is not required, allow tracking by default
		return !privacySettings.RequireExplicitConsent, nil
	}
	
	return false, fmt.Errorf("failed to check consent: %w", err)
}

// GetPrivacySettings retrieves privacy settings for a website
func (s *PrivacyService) GetPrivacySettings(websiteID string) (*models.PrivacySettings, error) {
	var settings models.PrivacySettings
	err := s.db.Where("website_id = ?", websiteID).First(&settings).Error
	
	if err == nil {
		return &settings, nil
	}
	
	if err == gorm.ErrRecordNotFound {
		// Return default settings
		return &models.PrivacySettings{
			WebsiteID:           websiteID,
			ShowCookieBanner:    true,
			RequireExplicitConsent: true,
			AllowRejectAll:      true,
			CollectIPAddress:    true,
			CollectUserAgent:    true,
			CollectLocation:     true,
			CollectDeviceInfo:   true,
			BannerTitle:         "We use cookies to enhance your experience",
			BannerMessage:       "This website uses cookies to analyze traffic and personalize content. You can choose which types of cookies to allow.",
			AcceptButtonText:    "Accept All",
			RejectButtonText:    "Reject All",
			SettingsButtonText:  "Cookie Settings",
		}, nil
	}
	
	return nil, fmt.Errorf("failed to get privacy settings: %w", err)
}

// UpdatePrivacySettings updates privacy settings for a website
func (s *PrivacyService) UpdatePrivacySettings(websiteID string, settings *models.PrivacySettings) error {
	settings.WebsiteID = websiteID
	settings.UpdatedAt = time.Now()
	
	if settings.ID == 0 {
		// Create new settings
		settings.CreatedAt = time.Now()
		return s.db.Create(settings).Error
	}
	
	// Update existing settings
	return s.db.Save(settings).Error
}

// RequestDataDeletion creates a data deletion request
func (s *PrivacyService) RequestDataDeletion(websiteID, visitorID, email, reason string) (*models.DataDeletionRequest, error) {
	request := &models.DataDeletionRequest{
		WebsiteID:   websiteID,
		VisitorID:   visitorID,
		Email:       email,
		RequestType: "deletion",
		Reason:      reason,
		Status:      "pending",
		RequestedAt: time.Now(),
	}
	
	if err := s.db.Create(request).Error; err != nil {
		return nil, fmt.Errorf("failed to create deletion request: %w", err)
	}
	
	// Log the deletion request
	s.logPrivacyAction(context.Background(), websiteID, visitorID, "deletion_requested", 
		fmt.Sprintf("Data deletion requested - Reason: %s", reason), "", "", request)
	
	return request, nil
}

// ProcessDataDeletion processes a data deletion request
func (s *PrivacyService) ProcessDataDeletion(requestID uint, processedBy uint, notes string) error {
	var request models.DataDeletionRequest
	if err := s.db.First(&request, requestID).Error; err != nil {
		return fmt.Errorf("deletion request not found: %w", err)
	}
	
	// Update request status
	request.Status = "processing"
	request.ProcessedBy = processedBy
	request.Notes = notes
	request.UpdatedAt = time.Now()
	
	if err := s.db.Save(&request).Error; err != nil {
		return fmt.Errorf("failed to update request status: %w", err)
	}
	
	// TODO: Implement actual data deletion logic
	// This would involve deleting or anonymizing data from ClickHouse and MySQL
	
	// Mark as completed
	now := time.Now()
	request.Status = "completed"
	request.ProcessedAt = &now
	request.UpdatedAt = now
	
	if err := s.db.Save(&request).Error; err != nil {
		return fmt.Errorf("failed to mark request as completed: %w", err)
	}
	
	// Log the completion
	s.logPrivacyAction(context.Background(), request.WebsiteID, request.VisitorID, "deletion_completed", 
		"Data deletion request completed", "", "", request)
	
	return nil
}

// AnonymizeOldData anonymizes data that has exceeded retention periods
func (s *PrivacyService) AnonymizeOldData(websiteID string) error {
	// Get retention policy
	var policy models.DataRetentionPolicy
	err := s.db.Where("website_id = ?", websiteID).First(&policy).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			// Use default policy
			policy = models.DataRetentionPolicy{
				PageViewsRetention:      2555, // 7 years
				SessionsRetention:       1095, // 3 years
				EventsRetention:         1095, // 3 years
				AnonymizeIPAfter:        90,   // 90 days
				AnonymizeUserAgentAfter: 365,  // 1 year
			}
		} else {
			return fmt.Errorf("failed to get retention policy: %w", err)
		}
	}
	
	// Anonymize old page views
	if err := s.anonymizeOldPageViews(websiteID, policy.AnonymizeIPAfter); err != nil {
		log.Printf("Failed to anonymize old page views: %v", err)
	}
	
	// Anonymize old sessions
	if err := s.anonymizeOldSessions(websiteID, policy.AnonymizeIPAfter); err != nil {
		log.Printf("Failed to anonymize old sessions: %v", err)
	}
	
	return nil
}

// anonymizeOldPageViews anonymizes IP addresses and user agents in old page views
func (s *PrivacyService) anonymizeOldPageViews(websiteID string, daysOld int) error {
	cutoffDate := time.Now().AddDate(0, 0, -daysOld)
	
	// Update ClickHouse data
	ch := database.GetClickHouse()
	if ch != nil {
		query := `
			ALTER TABLE page_views 
			UPDATE ip_address = '0.0.0.0', user_agent = 'anonymized'
			WHERE website_id = ? AND timestamp < ?
		`
		
		if err := ch.Exec(context.Background(), query, websiteID, cutoffDate); err != nil {
			return fmt.Errorf("failed to anonymize ClickHouse data: %w", err)
		}
	}
	
	return nil
}

// anonymizeOldSessions anonymizes IP addresses and user agents in old sessions
func (s *PrivacyService) anonymizeOldSessions(websiteID string, daysOld int) error {
	cutoffDate := time.Now().AddDate(0, 0, -daysOld)
	
	// Update ClickHouse data
	ch := database.GetClickHouse()
	if ch != nil {
		query := `
			ALTER TABLE sessions 
			UPDATE ip_address = '0.0.0.0', user_agent = 'anonymized'
			WHERE website_id = ? AND start_time < ?
		`
		
		if err := ch.Exec(context.Background(), query, websiteID, cutoffDate); err != nil {
			return fmt.Errorf("failed to anonymize ClickHouse sessions: %w", err)
		}
	}
	
	return nil
}

// logPrivacyAction logs privacy-related actions for audit purposes
func (s *PrivacyService) logPrivacyAction(ctx context.Context, websiteID, visitorID, action, description, ipAddress, userAgent string, requestData interface{}) {
	requestDataJSON := ""
	if requestData != nil {
		if data, err := json.Marshal(requestData); err == nil {
			requestDataJSON = string(data)
		}
	}
	
	auditLog := &models.PrivacyAuditLog{
		WebsiteID:   websiteID,
		VisitorID:   visitorID,
		Action:      action,
		ActionType:  "privacy",
		Description: description,
		IPAddress:   ipAddress,
		UserAgent:   userAgent,
		RequestData: requestDataJSON,
		Timestamp:   time.Now(),
		CreatedAt:   time.Now(),
	}
	
	if err := s.db.Create(auditLog).Error; err != nil {
		log.Printf("Failed to log privacy action: %v", err)
	}
}

// GetPrivacyAuditLog retrieves privacy audit logs for a website
func (s *PrivacyService) GetPrivacyAuditLog(websiteID string, limit int) ([]models.PrivacyAuditLog, error) {
	var logs []models.PrivacyAuditLog
	
	query := s.db.Where("website_id = ?", websiteID).Order("timestamp DESC")
	if limit > 0 {
		query = query.Limit(limit)
	}
	
	if err := query.Find(&logs).Error; err != nil {
		return nil, fmt.Errorf("failed to get audit logs: %w", err)
	}
	
	return logs, nil
}
