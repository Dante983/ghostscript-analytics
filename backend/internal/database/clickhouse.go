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

var ClickHouseDB driver.Conn

func InitClickHouse(cfg *config.Config) error {
	conn, err := clickhouse.Open(&clickhouse.Options{
		Addr: []string{fmt.Sprintf("%s:%s", cfg.ClickHouse.Host, cfg.ClickHouse.Port)},
		Auth: clickhouse.Auth{
			Database: cfg.ClickHouse.Database,
			Username: cfg.ClickHouse.User,
			Password: cfg.ClickHouse.Password,
		},
		Settings: clickhouse.Settings{
			"max_execution_time": 60,
		},
		DialTimeout: 5 * time.Second,
	})

	if err != nil {
		return fmt.Errorf("failed to connect to ClickHouse: %v", err)
	}

	ClickHouseDB = conn

	// Test connection
	ctx := context.Background()
	if err := conn.Ping(ctx); err != nil {
		return fmt.Errorf("failed to ping ClickHouse: %v", err)
	}

	// Create database if not exists
	if err := createDatabase(ctx, cfg.ClickHouse.Database); err != nil {
		return fmt.Errorf("failed to create database: %v", err)
	}

	// Run analytics migrations
	if err := runAnalyticsMigrations(ctx); err != nil {
		return fmt.Errorf("failed to run analytics migrations: %v", err)
	}

	log.Println("ClickHouse database connected and migrated successfully")
	return nil
}

func createDatabase(ctx context.Context, dbName string) error {
	query := fmt.Sprintf("CREATE DATABASE IF NOT EXISTS %s", dbName)
	return ClickHouseDB.Exec(ctx, query)
}

func runAnalyticsMigrations(ctx context.Context) error {
	migrations := []string{
		// Create base tables first
		`CREATE TABLE IF NOT EXISTS page_views (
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
		PARTITION BY toYYYYMM(timestamp)
		ORDER BY (website_id, timestamp, visitor_id)
		TTL timestamp + INTERVAL 2 YEAR`,

		`CREATE TABLE IF NOT EXISTS sessions (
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
		PARTITION BY toYYYYMM(start_time)
		ORDER BY (website_id, start_time, id)
		TTL start_time + INTERVAL 2 YEAR`,

		`CREATE TABLE IF NOT EXISTS events (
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
		PARTITION BY toYYYYMM(timestamp)
		ORDER BY (website_id, timestamp, event_type)
		TTL timestamp + INTERVAL 2 YEAR`,

		// Create aggregation tables
		`CREATE TABLE IF NOT EXISTS daily_stats (
			website_id String,
			date Date,
			page_views UInt64,
			unique_visitors UInt64,
			sessions UInt64,
			bounce_rate Float64
		) ENGINE = SummingMergeTree()
		PARTITION BY toYYYYMM(date)
		ORDER BY (website_id, date)
		TTL date + INTERVAL 2 YEAR`,

		`CREATE TABLE IF NOT EXISTS hourly_stats (
			website_id String,
			hour DateTime,
			page_views UInt64,
			unique_visitors UInt64,
			sessions UInt64
		) ENGINE = SummingMergeTree()
		PARTITION BY toYYYYMM(hour)
		ORDER BY (website_id, hour)
		TTL hour + INTERVAL 90 DAY`,

		// Create materialized views after base tables exist
		`CREATE MATERIALIZED VIEW IF NOT EXISTS daily_stats_mv TO daily_stats AS
		SELECT 
			website_id,
			toDate(timestamp) as date,
			count() as page_views,
			uniq(visitor_id) as unique_visitors,
			uniq(session_id) as sessions,
			avg(case when referrer = '' then 1 else 0 end) as bounce_rate
		FROM page_views 
		GROUP BY website_id, date`,

		`CREATE MATERIALIZED VIEW IF NOT EXISTS hourly_stats_mv TO hourly_stats AS
		SELECT 
			website_id,
			toStartOfHour(timestamp) as hour,
			count() as page_views,
			uniq(visitor_id) as unique_visitors,
			uniq(session_id) as sessions
		FROM page_views 
		GROUP BY website_id, hour`,
	}

	for i, migration := range migrations {
		if err := ClickHouseDB.Exec(ctx, migration); err != nil {
			return fmt.Errorf("failed to execute migration %d: %v", i+1, err)
		}
	}

	return nil
}

func GetClickHouse() driver.Conn {
	return ClickHouseDB
}
