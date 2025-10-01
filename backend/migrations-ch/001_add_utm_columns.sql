-- Migration: Add UTM tracking columns to ClickHouse page_views table
-- This migration adds UTM campaign tracking fields to support Pro+ analytics features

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

