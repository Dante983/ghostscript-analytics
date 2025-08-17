#!/bin/bash

echo "Running ClickHouse migrations for analytics database..."

# ClickHouse connection details
CH_HOST="localhost"
CH_PORT="8123"
CH_USER="analytics"
CH_PASS="password123"
CH_DB="analytics"

# Base URL
BASE_URL="http://${CH_USER}:${CH_PASS}@${CH_HOST}:${CH_PORT}/"

echo "Creating analytics.page_views table..."
curl -s "${BASE_URL}" --data-binary "
CREATE TABLE IF NOT EXISTS analytics.page_views (
    id String,
    website_id String,
    session_id String,
    visitor_id String,
    timestamp DateTime('UTC'),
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
    created_at DateTime('UTC') DEFAULT now()
) ENGINE = MergeTree()
PARTITION BY toYYYYMM(timestamp)
ORDER BY (website_id, timestamp, visitor_id)
TTL timestamp + INTERVAL 2 YEAR"

echo "✓ page_views table created"

echo "Creating analytics.events table..."
curl -s "${BASE_URL}" --data-binary "
CREATE TABLE IF NOT EXISTS analytics.events (
    id String,
    website_id String,
    session_id String,
    visitor_id String,
    timestamp DateTime('UTC'),
    event_type String,
    event_name String,
    url String,
    meta_data String,
    created_at DateTime('UTC') DEFAULT now()
) ENGINE = MergeTree()
PARTITION BY toYYYYMM(timestamp)
ORDER BY (website_id, timestamp, event_type)
TTL timestamp + INTERVAL 2 YEAR"

echo "✓ events table created"

echo "Creating analytics.sessions table..."
curl -s "${BASE_URL}" --data-binary "
CREATE TABLE IF NOT EXISTS analytics.sessions (
    id String,
    website_id String,
    visitor_id String,
    start_time DateTime('UTC'),
    end_time Nullable(DateTime('UTC')),
    page_views UInt32,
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
    is_bounce UInt8,
    created_at DateTime('UTC') DEFAULT now(),
    updated_at DateTime('UTC') DEFAULT now()
) ENGINE = ReplacingMergeTree(updated_at)
PARTITION BY toYYYYMM(start_time)
ORDER BY (website_id, id)"

echo "✓ sessions table created"

echo "Creating analytics.daily_stats_mv materialized view..."
curl -s "${BASE_URL}" --data-binary "
CREATE MATERIALIZED VIEW IF NOT EXISTS analytics.daily_stats_mv
ENGINE = SummingMergeTree()
PARTITION BY toYYYYMM(date)
ORDER BY (website_id, date)
AS SELECT
    website_id,
    toDate(timestamp) as date,
    count() as page_views,
    uniq(visitor_id) as unique_visitors,
    uniq(session_id) as sessions
FROM analytics.page_views
GROUP BY website_id, date"

echo "✓ daily_stats_mv materialized view created"

echo "Creating analytics.hourly_stats_mv materialized view..."
curl -s "${BASE_URL}" --data-binary "
CREATE MATERIALIZED VIEW IF NOT EXISTS analytics.hourly_stats_mv
ENGINE = SummingMergeTree()
PARTITION BY toYYYYMM(hour)
ORDER BY (website_id, hour)
AS SELECT
    website_id,
    toStartOfHour(timestamp) as hour,
    count() as page_views,
    uniq(visitor_id) as unique_visitors,
    uniq(session_id) as sessions
FROM analytics.page_views
GROUP BY website_id, hour"

echo "✓ hourly_stats_mv materialized view created"

echo ""
echo "All ClickHouse tables and views created successfully! ✅"
echo ""
echo "Verifying tables exist..."
curl -s "${BASE_URL}?query=SHOW%20TABLES%20FROM%20analytics%20FORMAT%20TSV"
