package services

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"clickalytic-analytics/internal/database"
	"clickalytic-analytics/internal/models"

	"github.com/go-redis/redis/v8"
)

type CacheService struct {
	redis  *redis.Client
	prefix string
}

func NewCacheService() *CacheService {
	return &CacheService{
		redis:  database.GetRedis(),
		prefix: "gs:",
	}
}

// Cache keys constants
const (
	// Analytics cache keys
	CacheKeyRealtimeStats     = "realtime:%s"     // website_id
	CacheKeyDashboardData     = "dashboard:%s:%s" // website_id:period
	CacheKeyPageAnalytics     = "pages:%s:%s"     // website_id:period
	CacheKeyTrafficSources    = "traffic:%s:%s"   // website_id:period
	CacheKeyDeviceAnalytics   = "devices:%s:%s"   // website_id:period
	CacheKeyAnalyticsOverview = "overview:%s:%s"  // website_id:period

	// User and subscription cache keys
	CacheKeyUserSubscription  = "subscription:%d"     // user_id
	CacheKeyUsageLimits       = "usage:%d"            // user_id
	CacheKeyWebsitesByUser    = "websites:%d"         // user_id
	CacheKeyWebsiteByTracking = "website:tracking:%s" // tracking_id

	// Popular data cache keys
	CacheKeyTopPages     = "top_pages:%s:%s"     // website_id:period
	CacheKeyTopCountries = "top_countries:%s:%s" // website_id:period
	CacheKeyTopReferrers = "top_referrers:%s:%s" // website_id:period

	// Config cache keys
	CacheKeyPlans        = "plans"
	CacheKeyPaddleConfig = "paddle_config"
)

// Cache TTL constants
const (
	TTLRealtime     = 30 * time.Second // Real-time data updates frequently
	TTLShort        = 5 * time.Minute  // Quick changing data
	TTLMedium       = 30 * time.Minute // Medium changing data
	TTLLong         = 2 * time.Hour    // Slow changing data
	TTLVeryLong     = 24 * time.Hour   // Nearly static data
	TTLSubscription = 1 * time.Hour    // User subscription data
	TTLUsage        = 15 * time.Minute // Usage limits data
)

func (c *CacheService) key(format string, args ...interface{}) string {
	if len(args) == 0 {
		return c.prefix + format
	}
	return c.prefix + fmt.Sprintf(format, args...)
}

// Generic cache operations

func (c *CacheService) Get(ctx context.Context, key string, dest interface{}) error {
	if c.redis == nil {
		return ErrCacheNotFound
	}

	fullKey := c.key("%s", key)
	val, err := c.redis.Get(ctx, fullKey).Result()
	if err != nil {
		if err == redis.Nil {
			return ErrCacheNotFound
		}
		return fmt.Errorf("cache get error: %w", err)
	}

	return json.Unmarshal([]byte(val), dest)
}

func (c *CacheService) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	if c.redis == nil {
		return nil // Gracefully fail when Redis is not available
	}

	fullKey := c.key("%s", key)
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("cache marshal error: %w", err)
	}

	return c.redis.Set(ctx, fullKey, data, ttl).Err()
}

func (c *CacheService) Delete(ctx context.Context, key string) error {
	if c.redis == nil {
		return nil
	}

	fullKey := c.key("%s", key)
	return c.redis.Del(ctx, fullKey).Err()
}

func (c *CacheService) DeletePattern(ctx context.Context, pattern string) error {
	if c.redis == nil {
		return nil
	}

	fullPattern := c.key("%s", pattern)
	keys, err := c.redis.Keys(ctx, fullPattern).Result()
	if err != nil {
		return err
	}

	if len(keys) > 0 {
		return c.redis.Del(ctx, keys...).Err()
	}

	return nil
}

// Analytics-specific cache methods

func (c *CacheService) GetRealtimeStats(ctx context.Context, websiteID string) (*models.RealtimeStats, error) {
	var stats models.RealtimeStats
	key := fmt.Sprintf(CacheKeyRealtimeStats, websiteID)
	err := c.Get(ctx, key, &stats)
	return &stats, err
}

func (c *CacheService) SetRealtimeStats(ctx context.Context, websiteID string, stats *models.RealtimeStats) error {
	key := fmt.Sprintf(CacheKeyRealtimeStats, websiteID)
	return c.Set(ctx, key, stats, TTLRealtime)
}

func (c *CacheService) GetDashboardData(ctx context.Context, websiteID, period string) (*models.DashboardData, error) {
	var data models.DashboardData
	key := fmt.Sprintf(CacheKeyDashboardData, websiteID, period)
	err := c.Get(ctx, key, &data)
	return &data, err
}

func (c *CacheService) SetDashboardData(ctx context.Context, websiteID, period string, data *models.DashboardData) error {
	key := fmt.Sprintf(CacheKeyDashboardData, websiteID, period)
	return c.Set(ctx, key, data, TTLMedium)
}

func (c *CacheService) GetAnalyticsOverview(ctx context.Context, websiteID, period string) (*models.AnalyticsOverview, error) {
	var overview models.AnalyticsOverview
	key := fmt.Sprintf(CacheKeyAnalyticsOverview, websiteID, period)
	err := c.Get(ctx, key, &overview)
	return &overview, err
}

func (c *CacheService) SetAnalyticsOverview(ctx context.Context, websiteID, period string, overview *models.AnalyticsOverview) error {
	key := fmt.Sprintf(CacheKeyAnalyticsOverview, websiteID, period)
	return c.Set(ctx, key, overview, TTLMedium)
}

// User and subscription cache methods

func (c *CacheService) GetUserSubscription(ctx context.Context, userID uint) (*models.Subscription, error) {
	var subscription models.Subscription
	key := fmt.Sprintf(CacheKeyUserSubscription, userID)
	err := c.Get(ctx, key, &subscription)
	return &subscription, err
}

func (c *CacheService) SetUserSubscription(ctx context.Context, userID uint, subscription *models.Subscription) error {
	key := fmt.Sprintf(CacheKeyUserSubscription, userID)
	return c.Set(ctx, key, subscription, TTLSubscription)
}

func (c *CacheService) GetUsageLimits(ctx context.Context, userID uint) (*models.UsageLimits, error) {
	var limits models.UsageLimits
	key := fmt.Sprintf(CacheKeyUsageLimits, userID)
	err := c.Get(ctx, key, &limits)
	return &limits, err
}

func (c *CacheService) SetUsageLimits(ctx context.Context, userID uint, limits *models.UsageLimits) error {
	key := fmt.Sprintf(CacheKeyUsageLimits, userID)
	return c.Set(ctx, key, limits, TTLUsage)
}

func (c *CacheService) GetWebsiteByTrackingID(ctx context.Context, trackingID string) (*models.Website, error) {
	var website models.Website
	key := fmt.Sprintf(CacheKeyWebsiteByTracking, trackingID)
	err := c.Get(ctx, key, &website)
	return &website, err
}

func (c *CacheService) SetWebsiteByTrackingID(ctx context.Context, trackingID string, website *models.Website) error {
	key := fmt.Sprintf(CacheKeyWebsiteByTracking, trackingID)
	return c.Set(ctx, key, website, TTLLong)
}

func (c *CacheService) GetWebsitesByUser(ctx context.Context, userID uint) ([]models.Website, error) {
	var websites []models.Website
	key := fmt.Sprintf(CacheKeyWebsitesByUser, userID)
	err := c.Get(ctx, key, &websites)
	return websites, err
}

func (c *CacheService) SetWebsitesByUser(ctx context.Context, userID uint, websites []models.Website) error {
	key := fmt.Sprintf(CacheKeyWebsitesByUser, userID)
	return c.Set(ctx, key, websites, TTLLong)
}

// Popular data cache methods

func (c *CacheService) GetTopPages(ctx context.Context, websiteID, period string) ([]models.PageStats, error) {
	var pages []models.PageStats
	key := fmt.Sprintf(CacheKeyTopPages, websiteID, period)
	err := c.Get(ctx, key, &pages)
	return pages, err
}

func (c *CacheService) SetTopPages(ctx context.Context, websiteID, period string, pages []models.PageStats) error {
	key := fmt.Sprintf(CacheKeyTopPages, websiteID, period)
	return c.Set(ctx, key, pages, TTLMedium)
}

func (c *CacheService) GetTopCountries(ctx context.Context, websiteID, period string) ([]models.CountryStats, error) {
	var countries []models.CountryStats
	key := fmt.Sprintf(CacheKeyTopCountries, websiteID, period)
	err := c.Get(ctx, key, &countries)
	return countries, err
}

func (c *CacheService) SetTopCountries(ctx context.Context, websiteID, period string, countries []models.CountryStats) error {
	key := fmt.Sprintf(CacheKeyTopCountries, websiteID, period)
	return c.Set(ctx, key, countries, TTLMedium)
}

func (c *CacheService) GetTopReferrers(ctx context.Context, websiteID, period string) ([]models.ReferrerStats, error) {
	var referrers []models.ReferrerStats
	key := fmt.Sprintf(CacheKeyTopReferrers, websiteID, period)
	err := c.Get(ctx, key, &referrers)
	return referrers, err
}

func (c *CacheService) SetTopReferrers(ctx context.Context, websiteID, period string, referrers []models.ReferrerStats) error {
	key := fmt.Sprintf(CacheKeyTopReferrers, websiteID, period)
	return c.Set(ctx, key, referrers, TTLMedium)
}

// Config cache methods

func (c *CacheService) GetPlans(ctx context.Context) ([]models.Plan, error) {
	var plans []models.Plan
	err := c.Get(ctx, CacheKeyPlans, &plans)
	return plans, err
}

func (c *CacheService) SetPlans(ctx context.Context, plans []models.Plan) error {
	return c.Set(ctx, CacheKeyPlans, plans, TTLVeryLong)
}

// Cache invalidation methods

func (c *CacheService) InvalidateWebsiteCache(ctx context.Context, websiteID string) error {
	// Invalidate all cache keys related to a website
	patterns := []string{
		fmt.Sprintf("realtime:%s", websiteID),
		fmt.Sprintf("dashboard:%s:*", websiteID),
		fmt.Sprintf("pages:%s:*", websiteID),
		fmt.Sprintf("traffic:%s:*", websiteID),
		fmt.Sprintf("devices:%s:*", websiteID),
		fmt.Sprintf("overview:%s:*", websiteID),
		fmt.Sprintf("top_pages:%s:*", websiteID),
		fmt.Sprintf("top_countries:%s:*", websiteID),
		fmt.Sprintf("top_referrers:%s:*", websiteID),
	}

	for _, pattern := range patterns {
		if err := c.DeletePattern(ctx, pattern); err != nil {
			return err
		}
	}

	return nil
}

func (c *CacheService) InvalidateUserCache(ctx context.Context, userID uint) error {
	// Invalidate all cache keys related to a user
	patterns := []string{
		fmt.Sprintf("subscription:%d", userID),
		fmt.Sprintf("usage:%d", userID),
		fmt.Sprintf("websites:%d", userID),
	}

	for _, pattern := range patterns {
		if err := c.Delete(ctx, pattern); err != nil {
			return err
		}
	}

	return nil
}

// Cache warming methods

func (c *CacheService) WarmupWebsiteCache(ctx context.Context, websiteID string) error {
	// This method can be called periodically to preload frequently accessed data
	// Implementation would depend on your specific analytics services
	// For now, this is a placeholder
	return nil
}

// Cache statistics

func (c *CacheService) GetCacheStats(ctx context.Context) (map[string]interface{}, error) {
	info := c.redis.Info(ctx, "memory", "stats")
	result, err := info.Result()
	if err != nil {
		return nil, err
	}

	// Parse Redis INFO response and return relevant statistics
	stats := map[string]interface{}{
		"redis_info": result,
		"timestamp":  time.Now().Unix(),
	}

	return stats, nil
}

// Custom error for cache misses
var ErrCacheNotFound = fmt.Errorf("cache: key not found")

// Helper method to check if error is cache miss
func IsCacheMiss(err error) bool {
	return err == ErrCacheNotFound
}
