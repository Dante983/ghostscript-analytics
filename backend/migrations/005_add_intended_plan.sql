-- Migration: Add intended_plan column to users table
-- This column stores the plan a user selected during registration
-- and is cleared after email confirmation and subscription creation

-- Check if intended_plan column exists, if not add it
SET @sql = (SELECT IF(
    (SELECT COUNT(*) FROM INFORMATION_SCHEMA.COLUMNS 
     WHERE TABLE_SCHEMA = DATABASE() 
     AND TABLE_NAME = 'users' 
     AND COLUMN_NAME = 'intended_plan') = 0,
    'ALTER TABLE users ADD COLUMN intended_plan VARCHAR(50) NULL',
    'SELECT "Column intended_plan already exists" as message'
));
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- Create index for performance when querying by intended_plan (if it doesn't exist)
SET @sql = (SELECT IF(
    (SELECT COUNT(*) FROM INFORMATION_SCHEMA.STATISTICS 
     WHERE TABLE_SCHEMA = DATABASE() 
     AND TABLE_NAME = 'users' 
     AND INDEX_NAME = 'idx_users_intended_plan') = 0,
    'CREATE INDEX idx_users_intended_plan ON users(intended_plan)',
    'SELECT "Index idx_users_intended_plan already exists" as message'
));
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;
