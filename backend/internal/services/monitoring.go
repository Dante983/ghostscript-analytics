package services

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"runtime"
	"sync"
	"time"

	"clickalytic-analytics/internal/database"

	"github.com/go-redis/redis/v8"
)

// MonitoringService provides application monitoring and metrics collection
type MonitoringService struct {
	redis      *redis.Client
	metrics    *Metrics
	metricsMux sync.RWMutex
	alerts     chan Alert
	stopChan   chan bool
}

// Metrics holds various application metrics
type Metrics struct {
	// Performance metrics
	RequestCount        uint64        `json:"request_count"`
	AverageResponseTime time.Duration `json:"average_response_time"`
	ErrorRate           float64       `json:"error_rate"`

	// Resource usage
	MemoryUsage MemoryStats `json:"memory_usage"`
	CPUUsage    float64     `json:"cpu_usage"`

	// Database metrics
	DatabaseConnections DatabaseStats `json:"database_connections"`
	QueryPerformance    QueryStats    `json:"query_performance"`

	// Cache metrics
	CacheHitRate float64 `json:"cache_hit_rate"`
	CacheSize    int64   `json:"cache_size"`

	// Business metrics
	ActiveWebsites int64 `json:"active_websites"`
	TotalPageViews int64 `json:"total_page_views"`
	ActiveUsers    int64 `json:"active_users"`

	// System health
	Uptime          time.Duration `json:"uptime"`
	LastHealthCheck time.Time     `json:"last_health_check"`

	Timestamp time.Time `json:"timestamp"`
}

type MemoryStats struct {
	Allocated      uint64 `json:"allocated"`       // Bytes allocated
	TotalAllocated uint64 `json:"total_allocated"` // Total bytes allocated (cumulative)
	SystemMemory   uint64 `json:"system_memory"`   // Bytes obtained from OS
	NumGC          uint32 `json:"num_gc"`          // Number of GC runs
	GCPauseTime    uint64 `json:"gc_pause_time"`   // Total GC pause time in nanoseconds
}

type DatabaseStats struct {
	MySQL      ConnectionPool `json:"mysql"`
	ClickHouse ConnectionPool `json:"clickhouse"`
	Redis      ConnectionPool `json:"redis"`
}

type ConnectionPool struct {
	Open        int           `json:"open"`
	Idle        int           `json:"idle"`
	InUse       int           `json:"in_use"`
	MaxOpen     int           `json:"max_open"`
	MaxIdle     int           `json:"max_idle"`
	MaxLifetime time.Duration `json:"max_lifetime"`
}

type QueryStats struct {
	SlowQueries    int64         `json:"slow_queries"`
	AverageLatency time.Duration `json:"average_latency"`
	QueriesPerSec  float64       `json:"queries_per_second"`
}

type Alert struct {
	Level     AlertLevel  `json:"level"`
	Component string      `json:"component"`
	Message   string      `json:"message"`
	Timestamp time.Time   `json:"timestamp"`
	Metadata  interface{} `json:"metadata,omitempty"`
}

type AlertLevel string

const (
	AlertLevelInfo     AlertLevel = "info"
	AlertLevelWarning  AlertLevel = "warning"
	AlertLevelError    AlertLevel = "error"
	AlertLevelCritical AlertLevel = "critical"
)

// Thresholds for monitoring alerts
const (
	MemoryThresholdMB       = 500  // Alert if memory usage > 500MB
	ErrorRateThreshold      = 0.05 // Alert if error rate > 5%
	ResponseTimeThresholdMs = 1000 // Alert if avg response time > 1s
	CacheHitRateThreshold   = 0.8  // Alert if cache hit rate < 80%
	SlowQueryThresholdMs    = 5000 // Alert if query takes > 5s
)

func NewMonitoringService() *MonitoringService {
	return &MonitoringService{
		redis:    database.GetRedis(),
		metrics:  &Metrics{},
		alerts:   make(chan Alert, 100),
		stopChan: make(chan bool),
	}
}

// Start begins the monitoring service
func (m *MonitoringService) Start(ctx context.Context) error {
	log.Println("Starting monitoring service...")

	// Start metrics collection goroutine
	go m.collectMetrics(ctx)

	// Start alert processing goroutine
	go m.processAlerts(ctx)

	// Start health check goroutine
	go m.healthCheck(ctx)

	return nil
}

// Stop stops the monitoring service
func (m *MonitoringService) Stop() {
	log.Println("Stopping monitoring service...")
	close(m.stopChan)
}

// GetMetrics returns current metrics
func (m *MonitoringService) GetMetrics() *Metrics {
	m.metricsMux.RLock()
	defer m.metricsMux.RUnlock()

	// Create a copy to avoid race conditions
	metricsCopy := *m.metrics
	return &metricsCopy
}

// collectMetrics periodically collects system metrics
func (m *MonitoringService) collectMetrics(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second) // Collect metrics every 30 seconds
	defer ticker.Stop()

	startTime := time.Now()

	for {
		select {
		case <-ctx.Done():
			return
		case <-m.stopChan:
			return
		case <-ticker.C:
			m.updateMetrics(startTime)
		}
	}
}

// updateMetrics updates all metrics
func (m *MonitoringService) updateMetrics(startTime time.Time) {
	m.metricsMux.Lock()
	defer m.metricsMux.Unlock()

	// Update memory metrics
	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)

	m.metrics.MemoryUsage = MemoryStats{
		Allocated:      memStats.Alloc,
		TotalAllocated: memStats.TotalAlloc,
		SystemMemory:   memStats.Sys,
		NumGC:          memStats.NumGC,
		GCPauseTime:    memStats.PauseTotalNs,
	}

	// Update system metrics
	m.metrics.Uptime = time.Since(startTime)
	m.metrics.LastHealthCheck = time.Now()

	// Update database connection metrics
	m.updateDatabaseMetrics()

	// Update cache metrics
	m.updateCacheMetrics()

	// Update business metrics
	m.updateBusinessMetrics()

	m.metrics.Timestamp = time.Now()

	// Check for alerts
	m.checkAlerts()

	// Store metrics in Redis for persistence
	m.storeMetrics()
}

// updateDatabaseMetrics updates database-related metrics
func (m *MonitoringService) updateDatabaseMetrics() {
	// MySQL stats
	if db := database.GetDB(); db != nil {
		if sqlDB, err := db.DB(); err == nil {
			stats := sqlDB.Stats()
			m.metrics.DatabaseConnections.MySQL = ConnectionPool{
				Open:        stats.OpenConnections,
				Idle:        stats.Idle,
				InUse:       stats.InUse,
				MaxOpen:     stats.MaxOpenConnections,
				MaxIdle:     0, // Not available in sql.DBStats
				MaxLifetime: 0, // Not available in sql.DBStats
			}
		}
	}

	// ClickHouse stats - simplified for now
	if ch := database.GetClickHouseClient(); ch != nil {
		m.metrics.DatabaseConnections.ClickHouse = ConnectionPool{
			Open:    1, // Simplified
			MaxOpen: 10,
		}
	}

	// Redis stats
	if m.redis != nil {
		poolStats := m.redis.PoolStats()
		m.metrics.DatabaseConnections.Redis = ConnectionPool{
			Open:    int(poolStats.TotalConns),
			Idle:    int(poolStats.IdleConns),
			InUse:   int(poolStats.TotalConns - poolStats.IdleConns),
			MaxOpen: 100, // Default pool size
		}
	}
}

// updateCacheMetrics updates cache-related metrics
func (m *MonitoringService) updateCacheMetrics() {
	if m.redis == nil {
		return
	}

	ctx := context.Background()

	// Get cache info
	_, err := m.redis.Info(ctx, "memory", "stats").Result()
	if err != nil {
		log.Printf("Error getting Redis info: %v", err)
		return
	}

	// Parse basic cache metrics (simplified)
	// In a real implementation, you'd parse the INFO response properly
	m.metrics.CacheSize = 1024 * 1024 // Placeholder - 1MB
	m.metrics.CacheHitRate = 0.85     // Placeholder - 85%
}

// updateBusinessMetrics updates business-related metrics
func (m *MonitoringService) updateBusinessMetrics() {
	ctx := context.Background()

	// Count active websites (simplified query)
	if ch := database.GetClickHouseClient(); ch != nil {
		var activeWebsites int64
		err := ch.Client.QueryRow(ctx, `
			SELECT COUNT(DISTINCT website_id) 
			FROM analytics.page_views 
			WHERE timestamp >= now() - INTERVAL 24 HOUR
		`).Scan(&activeWebsites)

		if err == nil {
			m.metrics.ActiveWebsites = activeWebsites
		}

		// Total page views in last 24h
		var totalPageViews int64
		err = ch.Client.QueryRow(ctx, `
			SELECT COUNT(*) 
			FROM analytics.page_views 
			WHERE timestamp >= now() - INTERVAL 24 HOUR
		`).Scan(&totalPageViews)

		if err == nil {
			m.metrics.TotalPageViews = totalPageViews
		}

		// Active users (simplified)
		var activeUsers int64
		err = ch.Client.QueryRow(ctx, `
			SELECT COUNT(DISTINCT visitor_id) 
			FROM analytics.page_views 
			WHERE timestamp >= now() - INTERVAL 5 MINUTE
		`).Scan(&activeUsers)

		if err == nil {
			m.metrics.ActiveUsers = activeUsers
		}
	}
}

// checkAlerts checks metrics against thresholds and generates alerts
func (m *MonitoringService) checkAlerts() {
	// Memory usage alert
	if m.metrics.MemoryUsage.Allocated > MemoryThresholdMB*1024*1024 {
		m.sendAlert(Alert{
			Level:     AlertLevelWarning,
			Component: "memory",
			Message:   fmt.Sprintf("High memory usage: %.2f MB", float64(m.metrics.MemoryUsage.Allocated)/(1024*1024)),
			Timestamp: time.Now(),
			Metadata:  m.metrics.MemoryUsage,
		})
	}

	// Error rate alert
	if m.metrics.ErrorRate > ErrorRateThreshold {
		m.sendAlert(Alert{
			Level:     AlertLevelError,
			Component: "api",
			Message:   fmt.Sprintf("High error rate: %.2f%%", m.metrics.ErrorRate*100),
			Timestamp: time.Now(),
		})
	}

	// Cache hit rate alert
	if m.metrics.CacheHitRate < CacheHitRateThreshold {
		m.sendAlert(Alert{
			Level:     AlertLevelWarning,
			Component: "cache",
			Message:   fmt.Sprintf("Low cache hit rate: %.2f%%", m.metrics.CacheHitRate*100),
			Timestamp: time.Now(),
		})
	}

	// Database connection alert
	mysqlPool := m.metrics.DatabaseConnections.MySQL
	if mysqlPool.InUse > 0 && float64(mysqlPool.InUse)/float64(mysqlPool.MaxOpen) > 0.8 {
		m.sendAlert(Alert{
			Level:     AlertLevelWarning,
			Component: "database",
			Message:   fmt.Sprintf("High MySQL connection usage: %d/%d", mysqlPool.InUse, mysqlPool.MaxOpen),
			Timestamp: time.Now(),
		})
	}
}

// sendAlert sends an alert to the alerts channel
func (m *MonitoringService) sendAlert(alert Alert) {
	select {
	case m.alerts <- alert:
		// Alert sent successfully
	default:
		// Alert channel is full, log the alert
		log.Printf("Alert channel full, logging alert: %s - %s", alert.Level, alert.Message)
	}
}

// processAlerts processes alerts from the alerts channel
func (m *MonitoringService) processAlerts(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-m.stopChan:
			return
		case alert := <-m.alerts:
			m.handleAlert(alert)
		}
	}
}

// handleAlert handles a single alert
func (m *MonitoringService) handleAlert(alert Alert) {
	// Log the alert
	log.Printf("[%s] %s: %s", alert.Level, alert.Component, alert.Message)

	// Store alert in Redis for later retrieval
	alertKey := fmt.Sprintf("alerts:%s:%d", alert.Level, alert.Timestamp.Unix())
	alertJSON, _ := json.Marshal(alert)

	if m.redis != nil {
		ctx := context.Background()
		m.redis.Set(ctx, alertKey, alertJSON, 7*24*time.Hour) // Keep alerts for 7 days

		// Also add to a sorted set for easy querying
		m.redis.ZAdd(ctx, "alerts:recent", &redis.Z{
			Score:  float64(alert.Timestamp.Unix()),
			Member: alertKey,
		})

		// Keep only recent alerts in the sorted set (last 24 hours)
		cutoff := time.Now().Add(-24 * time.Hour).Unix()
		m.redis.ZRemRangeByScore(ctx, "alerts:recent", "-inf", fmt.Sprintf("%d", cutoff))
	}

	// For critical alerts, you might want to send notifications
	if alert.Level == AlertLevelCritical {
		m.sendCriticalNotification(alert)
	}
}

// sendCriticalNotification sends critical alert notifications
func (m *MonitoringService) sendCriticalNotification(alert Alert) {
	// In a real implementation, this would send emails, Slack messages, etc.
	log.Printf("CRITICAL ALERT: %s - %s", alert.Component, alert.Message)
}

// storeMetrics stores current metrics in Redis
func (m *MonitoringService) storeMetrics() {
	if m.redis == nil {
		return
	}

	ctx := context.Background()
	metricsJSON, err := json.Marshal(m.metrics)
	if err != nil {
		log.Printf("Error marshaling metrics: %v", err)
		return
	}

	// Store current metrics
	m.redis.Set(ctx, "metrics:current", metricsJSON, time.Hour)

	// Store in time series for historical data
	timestamp := time.Now().Unix()
	m.redis.ZAdd(ctx, "metrics:history", &redis.Z{
		Score:  float64(timestamp),
		Member: metricsJSON,
	})

	// Keep only last 24 hours of historical data
	cutoff := time.Now().Add(-24 * time.Hour).Unix()
	m.redis.ZRemRangeByScore(ctx, "metrics:history", "-inf", fmt.Sprintf("%d", cutoff))
}

// healthCheck performs periodic health checks
func (m *MonitoringService) healthCheck(ctx context.Context) {
	ticker := time.NewTicker(1 * time.Minute) // Health check every minute
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-m.stopChan:
			return
		case <-ticker.C:
			m.performHealthCheck()
		}
	}
}

// performHealthCheck performs a health check on all components
func (m *MonitoringService) performHealthCheck() {
	ctx := context.Background()

	// Check MySQL
	if db := database.GetDB(); db != nil {
		if sqlDB, err := db.DB(); err != nil || sqlDB.Ping() != nil {
			m.sendAlert(Alert{
				Level:     AlertLevelError,
				Component: "mysql",
				Message:   "MySQL connection failed",
				Timestamp: time.Now(),
			})
		}
	}

	// Check ClickHouse
	if ch := database.GetClickHouseClient(); ch != nil {
		if err := ch.Client.Ping(ctx); err != nil {
			m.sendAlert(Alert{
				Level:     AlertLevelError,
				Component: "clickhouse",
				Message:   "ClickHouse connection failed",
				Timestamp: time.Now(),
			})
		}
	}

	// Check Redis
	if m.redis != nil {
		if err := m.redis.Ping(ctx).Err(); err != nil {
			m.sendAlert(Alert{
				Level:     AlertLevelError,
				Component: "redis",
				Message:   "Redis connection failed",
				Timestamp: time.Now(),
			})
		}
	}
}

// GetRecentAlerts retrieves recent alerts
func (m *MonitoringService) GetRecentAlerts(limit int64) ([]Alert, error) {
	if m.redis == nil {
		return nil, fmt.Errorf("redis not available")
	}

	ctx := context.Background()

	// Get recent alert keys
	alertKeys, err := m.redis.ZRevRange(ctx, "alerts:recent", 0, limit-1).Result()
	if err != nil {
		return nil, err
	}

	alerts := make([]Alert, 0, len(alertKeys))

	for _, key := range alertKeys {
		alertJSON, err := m.redis.Get(ctx, key).Result()
		if err != nil {
			continue
		}

		var alert Alert
		if err := json.Unmarshal([]byte(alertJSON), &alert); err != nil {
			continue
		}

		alerts = append(alerts, alert)
	}

	return alerts, nil
}

// GetHistoricalMetrics retrieves historical metrics
func (m *MonitoringService) GetHistoricalMetrics(hours int) ([]Metrics, error) {
	if m.redis == nil {
		return nil, fmt.Errorf("redis not available")
	}

	ctx := context.Background()

	// Calculate time range
	endTime := time.Now().Unix()
	startTime := time.Now().Add(-time.Duration(hours) * time.Hour).Unix()

	// Get metrics from time range
	metricsJSON, err := m.redis.ZRangeByScore(ctx, "metrics:history", &redis.ZRangeBy{
		Min: fmt.Sprintf("%d", startTime),
		Max: fmt.Sprintf("%d", endTime),
	}).Result()

	if err != nil {
		return nil, err
	}

	metrics := make([]Metrics, 0, len(metricsJSON))

	for _, jsonData := range metricsJSON {
		var metric Metrics
		if err := json.Unmarshal([]byte(jsonData), &metric); err != nil {
			continue
		}
		metrics = append(metrics, metric)
	}

	return metrics, nil
}
