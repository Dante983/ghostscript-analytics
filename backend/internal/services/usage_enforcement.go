package services

import (
	"fmt"
	"log"
	"time"

	"clickalytic-analytics/internal/database"
	"clickalytic-analytics/internal/models"
)

type UsageEnforcementService struct {
	subscriptionService *SubscriptionService
}

func NewUsageEnforcementService() *UsageEnforcementService {
	return &UsageEnforcementService{
		subscriptionService: NewSubscriptionService(),
	}
}

// UsageCheckResult represents the result of a usage limit check
type UsageCheckResult struct {
	Allowed         bool   `json:"allowed"`
	CurrentUsage    int64  `json:"current_usage"`
	Limit           int64  `json:"limit"`
	PercentageUsed  int    `json:"percentage_used"`
	Message         string `json:"message"`
	SuggestedAction string `json:"suggested_action,omitempty"`
	IsNearLimit     bool   `json:"is_near_limit"`
	IsOverLimit     bool   `json:"is_over_limit"`
}

// CheckPageViewLimit verifies if user can track more page views
func (s *UsageEnforcementService) CheckPageViewLimit(userID uint) (*UsageCheckResult, error) {
	// Get user's current subscription and limits
	limits, err := s.subscriptionService.CheckUsageLimits(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to check usage limits: %w", err)
	}

	if limits == nil {
		// No subscription found - default to free limits
		subscription, err := s.subscriptionService.CreateSubscription(userID, models.PlanTypeFree)
		if err != nil {
			return nil, fmt.Errorf("failed to create default subscription: %w", err)
		}

		limits = &models.UsageLimits{
			MaxPageViews:     subscription.Plan.MaxPageViews,
			CurrentPageViews: 0,
			MaxWebsites:      subscription.Plan.MaxWebsites,
			CurrentWebsites:  0,
			CanAddWebsite:    true,
			CanTrackPageView: true,
		}
	}

	percentageUsed := int((float64(limits.CurrentPageViews) / float64(limits.MaxPageViews)) * 100)
	isNearLimit := percentageUsed >= 80 // 80% threshold for warnings
	isOverLimit := limits.CurrentPageViews >= limits.MaxPageViews

	result := &UsageCheckResult{
		Allowed:        !isOverLimit,
		CurrentUsage:   limits.CurrentPageViews,
		Limit:          limits.MaxPageViews,
		PercentageUsed: percentageUsed,
		IsNearLimit:    isNearLimit,
		IsOverLimit:    isOverLimit,
	}

	// Set appropriate messages based on usage
	if isOverLimit {
		result.Message = fmt.Sprintf("Page view limit exceeded (%d/%d). Upgrade your plan to continue tracking.",
			limits.CurrentPageViews, limits.MaxPageViews)
		result.SuggestedAction = "upgrade_plan"
	} else if isNearLimit {
		result.Message = fmt.Sprintf("Approaching page view limit (%d/%d). Consider upgrading soon.",
			limits.CurrentPageViews, limits.MaxPageViews)
		result.SuggestedAction = "consider_upgrade"
	} else {
		result.Message = fmt.Sprintf("Page view usage: %d/%d (%d%%)",
			limits.CurrentPageViews, limits.MaxPageViews, percentageUsed)
	}

	return result, nil
}

// CheckWebsiteLimit verifies if user can create more websites
func (s *UsageEnforcementService) CheckWebsiteLimit(userID uint) (*UsageCheckResult, error) {
	limits, err := s.subscriptionService.CheckUsageLimits(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to check usage limits: %w", err)
	}

	if limits == nil {
		// No subscription found - default to free limits
		subscription, err := s.subscriptionService.CreateSubscription(userID, models.PlanTypeFree)
		if err != nil {
			return nil, fmt.Errorf("failed to create default subscription: %w", err)
		}

		limits = &models.UsageLimits{
			MaxPageViews:     subscription.Plan.MaxPageViews,
			CurrentPageViews: 0,
			MaxWebsites:      subscription.Plan.MaxWebsites,
			CurrentWebsites:  0,
			CanAddWebsite:    true,
			CanTrackPageView: true,
		}
	}

	percentageUsed := int((float64(limits.CurrentWebsites) / float64(limits.MaxWebsites)) * 100)
	isNearLimit := percentageUsed >= 80
	isOverLimit := limits.CurrentWebsites >= limits.MaxWebsites

	result := &UsageCheckResult{
		Allowed:        !isOverLimit,
		CurrentUsage:   int64(limits.CurrentWebsites),
		Limit:          int64(limits.MaxWebsites),
		PercentageUsed: percentageUsed,
		IsNearLimit:    isNearLimit,
		IsOverLimit:    isOverLimit,
	}

	if isOverLimit {
		result.Message = fmt.Sprintf("Website limit reached (%d/%d). Upgrade your plan to add more websites.",
			limits.CurrentWebsites, limits.MaxWebsites)
		result.SuggestedAction = "upgrade_plan"
	} else if isNearLimit {
		result.Message = fmt.Sprintf("Approaching website limit (%d/%d). Consider upgrading soon.",
			limits.CurrentWebsites, limits.MaxWebsites)
		result.SuggestedAction = "consider_upgrade"
	} else {
		result.Message = fmt.Sprintf("Website usage: %d/%d (%d%%)",
			limits.CurrentWebsites, limits.MaxWebsites, percentageUsed)
	}

	return result, nil
}

// EnforcePageViewLimit blocks action if limit is exceeded
func (s *UsageEnforcementService) EnforcePageViewLimit(userID uint) error {
	result, err := s.CheckPageViewLimit(userID)
	if err != nil {
		return err
	}

	if !result.Allowed {
		return fmt.Errorf("page view limit exceeded: %s", result.Message)
	}

	// Log warning if approaching limit
	if result.IsNearLimit {
		log.Printf("Warning: User %d is approaching page view limit (%d%%)", userID, result.PercentageUsed)
	}

	return nil
}

// EnforceWebsiteLimit blocks action if limit is exceeded
func (s *UsageEnforcementService) EnforceWebsiteLimit(userID uint) error {
	result, err := s.CheckWebsiteLimit(userID)
	if err != nil {
		return err
	}

	if !result.Allowed {
		return fmt.Errorf("website limit exceeded: %s", result.Message)
	}

	// Log warning if approaching limit
	if result.IsNearLimit {
		log.Printf("Warning: User %d is approaching website limit (%d%%)", userID, result.PercentageUsed)
	}

	return nil
}

// IncrementPageViewUsage records a new page view and updates usage counters
func (s *UsageEnforcementService) IncrementPageViewUsage(userID uint, websiteTrackingID string) error {
	db := database.GetDB()

	// Handle test environment where database is not initialized
	if db == nil {
		log.Printf("Database not available, skipping usage increment for user %d (test mode)", userID)
		return nil
	}

	// Get website ID from tracking ID
	var website models.Website
	if err := db.Where("tracking_id = ?", websiteTrackingID).First(&website).Error; err != nil {
		return fmt.Errorf("failed to find website with tracking ID %s: %w", websiteTrackingID, err)
	}

	// Update current month's usage
	now := time.Now()
	year := now.Year()
	month := int(now.Month())

	// Find or create usage history record for current month
	var usageHistory models.UsageHistory
	err := db.Where("user_id = ? AND website_id = ? AND year = ? AND month = ?",
		userID, website.ID, year, month).First(&usageHistory).Error

	if err != nil {
		// Create new usage history record
		usageHistory = models.UsageHistory{
			UserID:         userID,
			WebsiteID:      website.ID,
			Year:           year,
			Month:          month,
			PageViews:      1,
			UniqueVisitors: 0, // Will be calculated separately
			Events:         0,
		}
		return db.Create(&usageHistory).Error
	} else {
		// Update existing record
		return db.Model(&usageHistory).Update("page_views", usageHistory.PageViews+1).Error
	}
}

// GetUsageStatus returns comprehensive usage information for a user
func (s *UsageEnforcementService) GetUsageStatus(userID uint) (map[string]*UsageCheckResult, error) {
	pageViewResult, err := s.CheckPageViewLimit(userID)
	if err != nil {
		return nil, err
	}

	websiteResult, err := s.CheckWebsiteLimit(userID)
	if err != nil {
		return nil, err
	}

	return map[string]*UsageCheckResult{
		"page_views": pageViewResult,
		"websites":   websiteResult,
	}, nil
}

// IsGracePeriodActive checks if user is in grace period (allows small buffer)
func (s *UsageEnforcementService) IsGracePeriodActive(userID uint, usageType string) bool {
	// Allow 5% grace period over the limit for premium plans
	subscription, err := s.subscriptionService.GetUserSubscription(userID)
	if err != nil || subscription == nil {
		return false
	}

	// Only premium plans get grace period
	if subscription.Plan.PlanType == models.PlanTypeFree {
		return false
	}

	// Grace period logic could be implemented here
	// For now, return false to enforce strict limits
	return false
}

// ResetUsageCounters resets usage counters (for testing or admin purposes)
func (s *UsageEnforcementService) ResetUsageCounters(userID uint) error {
	db := database.GetDB()

	// Reset current month's usage
	now := time.Now()
	year := now.Year()
	month := int(now.Month())

	return db.Model(&models.UsageHistory{}).
		Where("user_id = ? AND year = ? AND month = ?", userID, year, month).
		Updates(map[string]interface{}{
			"page_views":      0,
			"unique_visitors": 0,
			"events":          0,
		}).Error
}
