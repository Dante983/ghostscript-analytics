-- Migration: Add UTM tracking columns to ClickHouse page_views table
-- This migration adds UTM campaign tracking fields to support Pro+ analytics features
-- NOTE: This migration needs to be run against ClickHouse, not MySQL
-- Run this manually on ClickHouse: clickhouse-client --query "$(cat 007_add_utm_columns_to_clickhouse.sql)"

-- Add UTM tracking columns to page_views table if they don't exist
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

-- Note: ClickHouse ADD COLUMN IF NOT EXISTS is idempotent, safe to run multiple times

