-- Migration: Add premium feature flags to plans table
-- This migration adds new feature columns to support premium analytics features

-- Add new feature columns to plans table
ALTER TABLE plans 
ADD COLUMN feature_events BOOLEAN DEFAULT FALSE AFTER feature_priority,
ADD COLUMN feature_utm_tracking BOOLEAN DEFAULT FALSE AFTER feature_events,
ADD COLUMN feature_advanced_geo BOOLEAN DEFAULT FALSE AFTER feature_utm_tracking,
ADD COLUMN feature_device_stats BOOLEAN DEFAULT FALSE AFTER feature_advanced_geo;

-- Update existing plans with new features
-- Free plan: No premium features
UPDATE plans SET 
    feature_events = FALSE,
    feature_utm_tracking = FALSE,
    feature_advanced_geo = FALSE,
    feature_device_stats = FALSE
WHERE plan_type = 'free';

-- Pro plan: Enable premium features
UPDATE plans SET 
    feature_events = TRUE,
    feature_utm_tracking = TRUE,
    feature_advanced_geo = TRUE,
    feature_device_stats = TRUE
WHERE plan_type = 'pro';

-- Enterprise plan: Enable all premium features
UPDATE plans SET 
    feature_events = TRUE,
    feature_utm_tracking = TRUE,
    feature_advanced_geo = TRUE,
    feature_device_stats = TRUE
WHERE plan_type = 'enterprise';
