package models

import (
	"time"
	"gorm.io/gorm"
)

// PrivacyConsent represents user consent for data processing
type PrivacyConsent struct {
	ID          uint           `json:"id" gorm:"primarykey"`
	WebsiteID   string         `json:"website_id" gorm:"type:varchar(255);not null"`
	VisitorID   string         `json:"visitor_id" gorm:"type:varchar(255);not null"`
	SessionID   string         `json:"session_id" gorm:"type:varchar(255);not null"`
	
	// Consent types
	AnalyticsConsent     bool `json:"analytics_consent" gorm:"default:false"`
	MarketingConsent     bool `json:"marketing_consent" gorm:"default:false"`
	NecessaryConsent     bool `json:"necessary_consent" gorm:"default:true"`
	PreferencesConsent   bool `json:"preferences_consent" gorm:"default:false"`
	
	// Consent metadata
	ConsentVersion       string    `json:"consent_version" gorm:"type:varchar(50)"`
	ConsentTimestamp     time.Time `json:"consent_timestamp"`
	IPAddress           string    `json:"ip_address" gorm:"type:varchar(45)"`
	UserAgent           string    `json:"user_agent" gorm:"type:text"`
	
	// Opt-out tracking
	OptOutTimestamp     *time.Time `json:"opt_out_timestamp,omitempty"`
	OptOutReason        string     `json:"opt_out_reason" gorm:"type:varchar(255)"`
	
	CreatedAt           time.Time      `json:"created_at"`
	UpdatedAt           time.Time      `json:"updated_at"`
	DeletedAt           gorm.DeletedAt `json:"-" gorm:"index"`
}

// DataRetentionPolicy defines how long different types of data are kept
type DataRetentionPolicy struct {
	ID          uint           `json:"id" gorm:"primarykey"`
	WebsiteID   string         `json:"website_id" gorm:"type:varchar(255);not null"`
	
	// Retention periods (in days)
	PageViewsRetention      int `json:"page_views_retention" gorm:"default:2555"` // 7 years default
	SessionsRetention       int `json:"sessions_retention" gorm:"default:1095"`   // 3 years default
	EventsRetention         int `json:"events_retention" gorm:"default:1095"`     // 3 years default
	ConsentRetention        int `json:"consent_retention" gorm:"default:2555"`    // 7 years default
	
	// Anonymization settings
	AnonymizeIPAfter       int `json:"anonymize_ip_after" gorm:"default:90"`      // 90 days
	AnonymizeUserAgentAfter int `json:"anonymize_user_agent_after" gorm:"default:365"` // 1 year
	
	// Data processing settings
	AllowDataExport        bool `json:"allow_data_export" gorm:"default:true"`
	AllowDataDeletion      bool `json:"allow_data_deletion" gorm:"default:true"`
	AllowDataPortability   bool `json:"allow_data_portability" gorm:"default:true"`
	
	// Compliance settings
	GDPRCompliant          bool `json:"gdpr_compliant" gorm:"default:true"`
	CCPACompliant          bool `json:"ccpa_compliant" gorm:"default:true"`
	
	CreatedAt              time.Time      `json:"created_at"`
	UpdatedAt              time.Time      `json:"updated_at"`
	DeletedAt              gorm.DeletedAt `json:"-" gorm:"index"`
}

// DataDeletionRequest represents a user's request to delete their data
type DataDeletionRequest struct {
	ID          uint           `json:"id" gorm:"primarykey"`
	WebsiteID   string         `json:"website_id" gorm:"type:varchar(255);not null"`
	VisitorID   string         `json:"visitor_id" gorm:"type:varchar(255);not null"`
	Email       string         `json:"email" gorm:"type:varchar(255)"`
	
	// Request details
	RequestType     string    `json:"request_type" gorm:"type:varchar(50)"` // deletion, portability, rectification
	Reason          string    `json:"reason" gorm:"type:text"`
	Status          string    `json:"status" gorm:"type:varchar(50);default:pending"` // pending, processing, completed, rejected
	
	// Processing
	RequestedAt     time.Time  `json:"requested_at"`
	ProcessedAt     *time.Time `json:"processed_at,omitempty"`
	ProcessedBy     uint       `json:"processed_by,omitempty"`
	Notes           string     `json:"notes" gorm:"type:text"`
	
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `json:"-" gorm:"index"`
}

// PrivacySettings represents website-specific privacy configuration
type PrivacySettings struct {
	ID          uint           `json:"id" gorm:"primarykey"`
	WebsiteID   string         `json:"website_id" gorm:"type:varchar(255);not null"`
	
	// Cookie settings
	ShowCookieBanner        bool `json:"show_cookie_banner" gorm:"default:true"`
	RequireExplicitConsent  bool `json:"require_explicit_consent" gorm:"default:true"`
	AllowRejectAll          bool `json:"allow_reject_all" gorm:"default:true"`
	
	// Data collection settings
	CollectIPAddress        bool `json:"collect_ip_address" gorm:"default:true"`
	CollectUserAgent        bool `json:"collect_user_agent" gorm:"default:true"`
	CollectLocation         bool `json:"collect_location" gorm:"default:true"`
	CollectDeviceInfo       bool `json:"collect_device_info" gorm:"default:true"`
	
	// Privacy policy
	PrivacyPolicyURL        string `json:"privacy_policy_url" gorm:"type:varchar(500)"`
	TermsOfServiceURL       string `json:"terms_of_service_url" gorm:"type:varchar(500)"`
	ContactEmail            string `json:"contact_email" gorm:"type:varchar(255)"`
	
	// Banner customization
	BannerTitle             string `json:"banner_title" gorm:"type:varchar(255);default:We use cookies to enhance your experience"`
	BannerMessage           string `json:"banner_message" gorm:"type:text"`
	AcceptButtonText        string `json:"accept_button_text" gorm:"type:varchar(100);default:Accept All"`
	RejectButtonText        string `json:"reject_button_text" gorm:"type:varchar(100);default:Reject All"`
	SettingsButtonText      string `json:"settings_button_text" gorm:"type:varchar(100);default:Cookie Settings"`
	
	CreatedAt               time.Time      `json:"created_at"`
	UpdatedAt               time.Time      `json:"updated_at"`
	DeletedAt               gorm.DeletedAt `json:"-" gorm:"index"`
}

// PrivacyAuditLog tracks privacy-related actions for compliance
type PrivacyAuditLog struct {
	ID          uint           `json:"id" gorm:"primarykey"`
	WebsiteID   string         `json:"website_id" gorm:"type:varchar(255);not null"`
	UserID      *uint          `json:"user_id,omitempty"`
	VisitorID   string         `json:"visitor_id" gorm:"type:varchar(255)"`
	
	// Action details
	Action          string    `json:"action" gorm:"type:varchar(100);not null"`
	ActionType      string    `json:"action_type" gorm:"type:varchar(50)"` // consent, deletion, export, etc.
	Description     string    `json:"description" gorm:"type:text"`
	
	// Metadata
	IPAddress       string    `json:"ip_address" gorm:"type:varchar(45)"`
	UserAgent       string    `json:"user_agent" gorm:"type:text"`
	RequestData     string    `json:"request_data" gorm:"type:text"` // JSON string
	
	Timestamp       time.Time `json:"timestamp"`
	CreatedAt       time.Time `json:"created_at"`
}
