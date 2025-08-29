#!/bin/bash

# ClickHouse initialization script
# This script initializes ClickHouse tables separately from MySQL migrations

set -e

echo "🚀 Initializing ClickHouse tables..."

# Default values
CLICKHOUSE_HOST=${CLICKHOUSE_HOST:-localhost}
CLICKHOUSE_PORT=${CLICKHOUSE_PORT:-8123}
CLICKHOUSE_USER=${CLICKHOUSE_USER:-analytics}
CLICKHOUSE_PASSWORD=${CLICKHOUSE_PASSWORD:-password123}
CLICKHOUSE_DB=${CLICKHOUSE_DB:-analytics}

echo "📊 Connecting to ClickHouse at ${CLICKHOUSE_HOST}:${CLICKHOUSE_PORT}"
echo "👤 User: ${CLICKHOUSE_USER}"
echo "🗄️  Database: ${CLICKHOUSE_DB}"

# Check if ClickHouse is accessible
if ! curl -s "http://${CLICKHOUSE_HOST}:${CLICKHOUSE_PORT}/ping" > /dev/null; then
    echo "❌ Error: Cannot connect to ClickHouse at ${CLICKHOUSE_HOST}:${CLICKHOUSE_PORT}"
    echo "   Make sure ClickHouse is running and accessible"
    exit 1
fi

# Create database if it doesn't exist
echo "🔧 Creating database if it doesn't exist..."
curl -s "http://${CLICKHOUSE_HOST}:${CLICKHOUSE_PORT}/" \
    --data-binary "CREATE DATABASE IF NOT EXISTS ${CLICKHOUSE_DB}"

# Run the initialization SQL
echo "📝 Running ClickHouse initialization SQL..."
curl -s "http://${CLICKHOUSE_HOST}:${CLICKHOUSE_PORT}/" \
    --data-binary "$(cat scripts/init_clickhouse.sql)"

echo "✅ ClickHouse initialization completed successfully!"
echo ""
echo "📊 Tables created:"
echo "   - page_views"
echo "   - events" 
echo "   - sessions"
echo "   - daily_stats_mv (materialized view)"
echo "   - hourly_stats_mv (materialized view)"
echo ""
echo "🔍 You can verify the tables with:"
echo "   curl 'http://${CLICKHOUSE_HOST}:${CLICKHOUSE_PORT}/' --data-binary 'SHOW TABLES FROM ${CLICKHOUSE_DB}'"
