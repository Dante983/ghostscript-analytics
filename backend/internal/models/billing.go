package models

import (
	"time"

	"gorm.io/gorm"
)

// Plan represents a subscription plan (Free, Pro, Enterprise)
type Plan struct {
	ID              uint   `json:"id" gorm:"primarykey"`
	Name            string `json:"name" gorm:"type:varchar(100);not null"`
	DisplayName     string `json:"display_name" gorm:"type:varchar(255);not null"`
	Description     string `json:"description" gorm:"type:text"`
	PlanType        string `json:"plan_type" gorm:"type:varchar(50);uniqueIndex;not null"` // free, pro, enterprise
	Price           int64  `json:"price"`                                                  // in cents (e.g., $9.99 = 999)
	Currency        string `json:"currency" gorm:"type:varchar(3);default:USD"`
	BillingInterval string `json:"billing_interval" gorm:"type:varchar(20);default:monthly"` // monthly, yearly

	// Plan limits
	MaxWebsites   int   `json:"max_websites" gorm:"default:1"`
	MaxPageViews  int64 `json:"max_page_views" gorm:"default:10000"` // per month
	MaxUsers      int   `json:"max_users" gorm:"default:1"`          // team members
	DataRetention int   `json:"data_retention" gorm:"default:12"`    // months

	// Features
	FeatureRealtime     bool `json:"feature_realtime" gorm:"default:true"`
	FeatureAPI          bool `json:"feature_api" gorm:"default:false"`
	FeatureCustomDomain bool `json:"feature_custom_domain" gorm:"default:false"`
	FeatureWhiteLabel   bool `json:"feature_white_label" gorm:"default:false"`
	FeaturePriority     bool `json:"feature_priority" gorm:"default:false"`
	FeatureEvents       bool `json:"feature_events" gorm:"default:false"`
	FeatureUTMTracking  bool `json:"feature_utm_tracking" gorm:"default:false"`
	FeatureAdvancedGeo  bool `json:"feature_advanced_geo" gorm:"default:false"`
	FeatureDeviceStats  bool `json:"feature_device_stats" gorm:"default:false"`

	IsActive  bool           `json:"is_active" gorm:"default:true"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`

	// External IDs
	PaddleProductID string `json:"paddle_product_id,omitempty" gorm:"type:varchar(255)"`
	PaddlePriceID   string `json:"paddle_price_id,omitempty" gorm:"type:varchar(255)"`
}

// Subscription represents a user's subscription to a plan
type Subscription struct {
	ID     uint   `json:"id" gorm:"primarykey"`
	UserID uint   `json:"user_id" gorm:"not null"`
	PlanID uint   `json:"plan_id" gorm:"not null"`
	Status string `json:"status" gorm:"type:varchar(50);default:active"` // active, canceled, past_due, unpaid

	// Billing cycle
	CurrentPeriodStart time.Time  `json:"current_period_start"`
	CurrentPeriodEnd   time.Time  `json:"current_period_end"`
	CancelAt           *time.Time `json:"cancel_at,omitempty"`
	CanceledAt         *time.Time `json:"canceled_at,omitempty"`

	// Usage tracking (reset monthly)
	CurrentPageViews int64     `json:"current_page_views" gorm:"default:0"`
	CurrentWebsites  int       `json:"current_websites" gorm:"default:0"`
	UsageResetAt     time.Time `json:"usage_reset_at"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`

	// Paddle IDs
	PaddleCustomerID     string `json:"paddle_customer_id,omitempty" gorm:"type:varchar(255)"`
	PaddleSubscriptionID string `json:"paddle_subscription_id,omitempty" gorm:"type:varchar(255)"`

	// Relationships
	User     User      `json:"user,omitempty"`
	Plan     Plan      `json:"plan,omitempty"`
	Payments []Payment `json:"payments,omitempty"`
}

// Payment represents a payment transaction
type Payment struct {
	ID             uint `json:"id" gorm:"primarykey"`
	SubscriptionID uint `json:"subscription_id" gorm:"not null"`
	UserID         uint `json:"user_id" gorm:"not null"`

	Amount   int64  `json:"amount"` // in cents
	Currency string `json:"currency" gorm:"type:varchar(3);default:USD"`
	Status   string `json:"status" gorm:"type:varchar(50)"` // succeeded, failed, pending, refunded

	// Payment details
	PaymentMethod string `json:"payment_method" gorm:"type:varchar(50)"` // card, bank_transfer
	Description   string `json:"description" gorm:"type:varchar(255)"`

	// Paddle details
	PaddlePaymentIntentID string `json:"paddle_payment_intent_id,omitempty" gorm:"type:varchar(255)"`
	PaddleChargeID        string `json:"paddle_charge_id,omitempty" gorm:"type:varchar(255)"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`

	// Relationships
	Subscription Subscription `json:"subscription,omitempty"`
	User         User         `json:"user,omitempty"`
}

// UsageHistory tracks monthly usage for analytics and billing
type UsageHistory struct {
	ID        uint `json:"id" gorm:"primarykey"`
	UserID    uint `json:"user_id" gorm:"not null"`
	WebsiteID uint `json:"website_id" gorm:"not null"`

	// Usage period
	Year  int `json:"year" gorm:"not null"`
	Month int `json:"month" gorm:"not null"`

	// Usage metrics
	PageViews      int64 `json:"page_views" gorm:"default:0"`
	UniqueVisitors int64 `json:"unique_visitors" gorm:"default:0"`
	Events         int64 `json:"events" gorm:"default:0"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// Relationships
	User    User    `json:"user,omitempty"`
	Website Website `json:"website,omitempty"`
}

// UsageLimits represents current usage and limits for a user
type UsageLimits struct {
	MaxPageViews     int64 `json:"max_page_views"`
	CurrentPageViews int64 `json:"current_page_views"`
	MaxWebsites      int   `json:"max_websites"`
	CurrentWebsites  int   `json:"current_websites"`
	CanAddWebsite    bool  `json:"can_add_website"`
	CanTrackPageView bool  `json:"can_track_page_view"`
}

// Plan status constants
const (
	SubscriptionStatusActive   = "active"
	SubscriptionStatusCanceled = "canceled"
	SubscriptionStatusPastDue  = "past_due"
	SubscriptionStatusUnpaid   = "unpaid"
	SubscriptionStatusTrialing = "trialing"
)

// Payment status constants
const (
	PaymentStatusSucceeded = "succeeded"
	PaymentStatusFailed    = "failed"
	PaymentStatusPending   = "pending"
	PaymentStatusRefunded  = "refunded"
)

// Plan types are defined in user.go
