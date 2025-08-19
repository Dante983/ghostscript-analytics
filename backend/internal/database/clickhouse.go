package database

import (
	"context"
	"fmt"
	"log"
	"time"

	"ghostscript-analytics/internal/config"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
)

var clickhouseClient *ClickHouseClient

type ClickHouseClient struct {
	Client   driver.Conn
	Database string
}

func InitClickHouse(cfg *config.Config) error {
	// Use HTTP protocol for port 8123
	dsn := fmt.Sprintf("http://%s:%s@%s:%s/%s",
		cfg.ClickHouse.User,
		cfg.ClickHouse.Password,
		cfg.ClickHouse.Host,
		cfg.ClickHouse.Port,
		cfg.ClickHouse.Database)

	conn, err := clickhouse.Open(&clickhouse.Options{
		Addr: []string{fmt.Sprintf("%s:%s", cfg.ClickHouse.Host, cfg.ClickHouse.Port)},
		Auth: clickhouse.Auth{
			Database: cfg.ClickHouse.Database,
			Username: cfg.ClickHouse.User,
			Password: cfg.ClickHouse.Password,
		},
		Protocol: clickhouse.HTTP,
		Settings: clickhouse.Settings{
			"max_execution_time": 60,
		},
		DialTimeout: 10 * time.Second,
	})

	// Alternative: Try with DSN if the above fails
	if err != nil {
		log.Printf("Failed to connect with options, trying DSN: %s", dsn)
		conn2, err2 := clickhouse.Open(&clickhouse.Options{
			Addr: []string{fmt.Sprintf("%s:%s", cfg.ClickHouse.Host, cfg.ClickHouse.Port)},
			Auth: clickhouse.Auth{
				Database: cfg.ClickHouse.Database,
				Username: cfg.ClickHouse.User,
				Password: cfg.ClickHouse.Password,
			},
			Protocol: clickhouse.HTTP,
			Settings: clickhouse.Settings{
				"max_execution_time": 60,
			},
		})
		if err2 != nil {
			return fmt.Errorf("failed to connect to ClickHouse (HTTP %s:%s): %v", cfg.ClickHouse.Host, cfg.ClickHouse.Port, err2)
		}
		conn = conn2
	}

	if err != nil {
		return fmt.Errorf("failed to connect to ClickHouse: %v", err)
	}

	clickhouseClient = &ClickHouseClient{
		Client:   conn,
		Database: cfg.ClickHouse.Database,
	}

	// Test connection
	ctx := context.Background()
	if err := conn.Ping(ctx); err != nil {
		return fmt.Errorf("failed to ping ClickHouse: %v", err)
	}

	// Test if we can access the analytics database
	testQuery := fmt.Sprintf("SHOW TABLES FROM %s", cfg.ClickHouse.Database)
	rows, err := conn.Query(ctx, testQuery)
	if err != nil {
		return fmt.Errorf("failed to access analytics database: %v", err)
	}
	rows.Close()

	// Run analytics migrations
	if err := runAnalyticsMigrations(ctx); err != nil {
		return fmt.Errorf("failed to run analytics migrations: %v", err)
	}

	log.Printf("ClickHouse connected to '%s' database successfully", cfg.ClickHouse.Database)
	return nil
}

func GetClickHouseClient() *ClickHouseClient {
	return clickhouseClient
}

func runAnalyticsMigrations(ctx context.Context) error {
	migrations := []string{
		// Create optimized page_views table with better indexing
		`CREATE TABLE IF NOT EXISTS analytics.page_views (
			id UUID DEFAULT generateUUIDv4(),
			website_id String,
			session_id String,
			visitor_id String,
			timestamp DateTime64(3),
			url String,
			referrer String,
			user_agent String,
			ip_address String,
			country String,
			region String,
			city String,
			device_type String,
			browser String,
			os String,
			screen_width UInt16,
			screen_height UInt16,
			created_at DateTime64(3) DEFAULT now64()
		) ENGINE = MergeTree()
		PARTITION BY (toYYYYMM(timestamp), website_id)
		ORDER BY (website_id, timestamp, visitor_id, session_id)
		SAMPLE BY visitor_id
		SETTINGS index_granularity = 8192,
				 enable_mixed_granularity_parts = 1,
				 merge_with_ttl_timeout = 3600
		TTL timestamp + INTERVAL 2 YEAR`,

		`CREATE TABLE IF NOT EXISTS analytics.sessions (
			id String,
			website_id String,
			visitor_id String,
			start_time DateTime64(3),
			end_time DateTime64(3),
			page_views UInt32 DEFAULT 1,
			duration UInt32,
			referrer String,
			utm_source String,
			utm_medium String,
			utm_campaign String,
			utm_term String,
			utm_content String,
			country String,
			device_type String,
			browser String,
			os String,
			is_bounce UInt8 DEFAULT 0,
			created_at DateTime64(3) DEFAULT now64(),
			updated_at DateTime64(3) DEFAULT now64()
		) ENGINE = ReplacingMergeTree(updated_at)
		PARTITION BY (toYYYYMM(start_time), website_id)
		ORDER BY (website_id, start_time, visitor_id, id)
		SETTINGS index_granularity = 8192,
				 enable_mixed_granularity_parts = 1
		TTL start_time + INTERVAL 2 YEAR`,

		`CREATE TABLE IF NOT EXISTS analytics.events (
			id UUID DEFAULT generateUUIDv4(),
			website_id String,
			session_id String,
			visitor_id String,
			timestamp DateTime64(3),
			event_type String,
			event_name String,
			url String,
			meta_data String,
			created_at DateTime64(3) DEFAULT now64()
		) ENGINE = MergeTree()
		PARTITION BY (toYYYYMM(timestamp), website_id)
		ORDER BY (website_id, timestamp, event_type, visitor_id)
		SETTINGS index_granularity = 8192,
				 enable_mixed_granularity_parts = 1
		TTL timestamp + INTERVAL 2 YEAR`,

		// Create optimized aggregation tables
		`CREATE TABLE IF NOT EXISTS analytics.daily_stats (
			website_id String,
			date Date,
			page_views UInt64,
			unique_visitors UInt64,
			sessions UInt64,
			bounce_rate Float64,
			avg_session_duration Float64
		) ENGINE = SummingMergeTree()
		PARTITION BY (toYYYYMM(date), website_id)
		ORDER BY (website_id, date)
		SETTINGS index_granularity = 8192
		TTL date + INTERVAL 2 YEAR`,

		`CREATE TABLE IF NOT EXISTS analytics.hourly_stats (
			website_id String,
			hour DateTime,
			page_views UInt64,
			unique_visitors UInt64,
			sessions UInt64,
			bounce_rate Float64
		) ENGINE = SummingMergeTree()
		PARTITION BY (toYYYYMM(hour), website_id)
		ORDER BY (website_id, hour)
		SETTINGS index_granularity = 8192
		TTL hour + INTERVAL 90 DAY`,

		// Create top pages aggregation table for faster queries
		`CREATE TABLE IF NOT EXISTS analytics.top_pages_stats (
			website_id String,
			date Date,
			url String,
			page_views UInt64,
			unique_visitors UInt64,
			bounce_rate Float64,
			avg_time_on_page Float64
		) ENGINE = SummingMergeTree()
		PARTITION BY (toYYYYMM(date), website_id)
		ORDER BY (website_id, date, url)
		SETTINGS index_granularity = 8192
		TTL date + INTERVAL 1 YEAR`,

		// Create geo stats aggregation table
		`CREATE TABLE IF NOT EXISTS analytics.geo_stats (
			website_id String,
			date Date,
			country String,
			region String,
			city String,
			page_views UInt64,
			unique_visitors UInt64,
			sessions UInt64
		) ENGINE = SummingMergeTree()
		PARTITION BY (toYYYYMM(date), website_id)
		ORDER BY (website_id, date, country, region, city)
		SETTINGS index_granularity = 8192
		TTL date + INTERVAL 1 YEAR`,

		// Create materialized views after base tables exist
		`CREATE MATERIALIZED VIEW IF NOT EXISTS analytics.daily_stats_mv TO analytics.daily_stats AS
		SELECT 
			website_id,
			toDate(timestamp) as date,
			count() as page_views,
			uniq(visitor_id) as unique_visitors,
			uniq(session_id) as sessions,
			avg(case when referrer = '' then 1 else 0 end) as bounce_rate
		FROM analytics.page_views 
		GROUP BY website_id, date`,

		`CREATE MATERIALIZED VIEW IF NOT EXISTS analytics.hourly_stats_mv TO analytics.hourly_stats AS
		SELECT 
			website_id,
			toStartOfHour(timestamp) as hour,
			count() as page_views,
			uniq(visitor_id) as unique_visitors,
			uniq(session_id) as sessions
		FROM analytics.page_views 
		GROUP BY website_id, hour`,
	}

	for i, migration := range migrations {
		if err := clickhouseClient.Client.Exec(ctx, migration); err != nil {
			return fmt.Errorf("failed to execute migration %d: %v", i+1, err)
		}
		log.Printf("Executed migration %d successfully", i+1)
	}

	return nil
}

// Legacy function for backwards compatibility
func GetClickHouse() driver.Conn {
	if clickhouseClient != nil {
		return clickhouseClient.Client
	}
	return nil
}
