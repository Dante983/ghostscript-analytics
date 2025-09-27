-- Migration: Add premium feature flags to plans table
-- This migration adds new feature columns to support premium analytics features

-- Check if feature_events column exists, if not add it
SET @sql = (SELECT IF(
    (SELECT COUNT(*) FROM INFORMATION_SCHEMA.COLUMNS 
     WHERE TABLE_SCHEMA = DATABASE() 
     AND TABLE_NAME = 'plans' 
     AND COLUMN_NAME = 'feature_events') = 0,
    'ALTER TABLE plans ADD COLUMN feature_events BOOLEAN DEFAULT FALSE AFTER feature_priority',
    'SELECT "Column feature_events already exists" as message'
));
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- Check if feature_utm_tracking column exists, if not add it
SET @sql = (SELECT IF(
    (SELECT COUNT(*) FROM INFORMATION_SCHEMA.COLUMNS 
     WHERE TABLE_SCHEMA = DATABASE() 
     AND TABLE_NAME = 'plans' 
     AND COLUMN_NAME = 'feature_utm_tracking') = 0,
    'ALTER TABLE plans ADD COLUMN feature_utm_tracking BOOLEAN DEFAULT FALSE AFTER feature_events',
    'SELECT "Column feature_utm_tracking already exists" as message'
));
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- Check if feature_advanced_geo column exists, if not add it
SET @sql = (SELECT IF(
    (SELECT COUNT(*) FROM INFORMATION_SCHEMA.COLUMNS 
     WHERE TABLE_SCHEMA = DATABASE() 
     AND TABLE_NAME = 'plans' 
     AND COLUMN_NAME = 'feature_advanced_geo') = 0,
    'ALTER TABLE plans ADD COLUMN feature_advanced_geo BOOLEAN DEFAULT FALSE AFTER feature_utm_tracking',
    'SELECT "Column feature_advanced_geo already exists" as message'
));
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- Check if feature_device_stats column exists, if not add it
SET @sql = (SELECT IF(
    (SELECT COUNT(*) FROM INFORMATION_SCHEMA.COLUMNS 
     WHERE TABLE_SCHEMA = DATABASE() 
     AND TABLE_NAME = 'plans' 
     AND COLUMN_NAME = 'feature_device_stats') = 0,
    'ALTER TABLE plans ADD COLUMN feature_device_stats BOOLEAN DEFAULT FALSE AFTER feature_advanced_geo',
    'SELECT "Column feature_device_stats already exists" as message'
));
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- Update existing plans with new features (only if columns were added)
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
