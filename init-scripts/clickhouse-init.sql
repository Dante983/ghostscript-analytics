-- ClickHouse initialization script for Clickalytic Analytics
-- This script will be automatically run when the ClickHouse container starts

-- Create the analytics database if it doesn't exist
CREATE DATABASE IF NOT EXISTS analytics;

-- Use the analytics database
USE analytics;

-- ClickHouse table for storing page views (optimized version from backend code)
CREATE TABLE IF NOT EXISTS analytics.page_views (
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
TTL timestamp + INTERVAL 2 YEAR;

-- ClickHouse table for storing sessions (optimized version)
CREATE TABLE IF NOT EXISTS analytics.sessions (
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
TTL start_time + INTERVAL 2 YEAR;

-- ClickHouse table for storing events (optimized version)
CREATE TABLE IF NOT EXISTS analytics.events (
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
TTL timestamp + INTERVAL 2 YEAR;

-- Create optimized aggregation tables
CREATE TABLE IF NOT EXISTS analytics.daily_stats (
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
TTL date + INTERVAL 2 YEAR;

CREATE TABLE IF NOT EXISTS analytics.hourly_stats (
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
TTL hour + INTERVAL 90 DAY;

-- Create materialized views for real-time aggregation
CREATE MATERIALIZED VIEW IF NOT EXISTS analytics.daily_stats_mv TO analytics.daily_stats AS
SELECT
    website_id,
    toDate(timestamp) as date,
    count() as page_views,
    uniq(visitor_id) as unique_visitors,
    uniq(session_id) as sessions,
    countIf(page_views = 1) / count() * 100 as bounce_rate,
    avg(duration) as avg_session_duration
FROM page_views pv
LEFT JOIN sessions s ON pv.session_id = s.id
GROUP BY website_id, date;

CREATE MATERIALIZED VIEW IF NOT EXISTS analytics.hourly_stats_mv TO analytics.hourly_stats AS
SELECT
    website_id,
    toStartOfHour(timestamp) as hour,
    count() as page_views,
    uniq(visitor_id) as unique_visitors,
    uniq(session_id) as sessions,
    countIf(page_views = 1) / count() * 100 as bounce_rate
FROM page_views pv
LEFT JOIN sessions s ON pv.session_id = s.id
GROUP BY website_id, hour;
