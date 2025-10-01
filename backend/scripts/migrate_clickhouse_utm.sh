#!/bin/bash

# Migration: Add UTM tracking columns to ClickHouse page_views table
# This script adds UTM campaign tracking fields to support Pro+ analytics features

echo "🔄 Running ClickHouse migration: Add UTM columns to page_views table"

# Check if ClickHouse is accessible
if ! clickhouse-client --query "SELECT 1" > /dev/null 2>&1; then
    echo "❌ Error: Cannot connect to ClickHouse"
    echo "Make sure ClickHouse is running and accessible"
    exit 1
fi

echo "✅ ClickHouse connection successful"

# Run the migration
echo "Adding UTM columns..."

clickhouse-client --multiquery <<-EOSQL
    -- Add UTM tracking columns to page_views table
    ALTER TABLE analytics.page_views 
    ADD COLUMN IF NOT EXISTS utm_source String DEFAULT '';

    ALTER TABLE analytics.page_views 
    ADD COLUMN IF NOT EXISTS utm_medium String DEFAULT '';

    ALTER TABLE analytics.page_views 
    ADD COLUMN IF NOT EXISTS utm_campaign String DEFAULT '';

    ALTER TABLE analytics.page_views 
    ADD COLUMN IF NOT EXISTS utm_content String DEFAULT '';

    ALTER TABLE analytics.page_views 
    ADD COLUMN IF NOT EXISTS utm_term String DEFAULT '';
EOSQL

if [ $? -eq 0 ]; then
    echo "✅ UTM columns added successfully to analytics.page_views table"
    
    # Verify the columns were added
    echo "Verifying columns..."
    clickhouse-client --query "DESCRIBE analytics.page_views" | grep utm || echo "⚠️  Warning: Could not verify UTM columns"
    
    echo "✅ Migration completed successfully"
else
    echo "❌ Migration failed"
    exit 1
fi

