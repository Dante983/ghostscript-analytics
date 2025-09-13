-- Fix unique constraint issue with email_confirmation_token
-- Update existing empty string tokens to NULL to avoid constraint violations

-- First, update any existing empty string tokens to NULL
UPDATE users SET email_confirmation_token = NULL WHERE email_confirmation_token = '';

-- Drop the existing unique index if it exists
SET @sql = (SELECT IF(
    (SELECT COUNT(*) FROM INFORMATION_SCHEMA.STATISTICS 
     WHERE TABLE_SCHEMA = DATABASE() 
     AND TABLE_NAME = 'users' 
     AND INDEX_NAME = 'idx_users_email_confirmation_token') > 0,
    'DROP INDEX idx_users_email_confirmation_token ON users',
    'SELECT "Index idx_users_email_confirmation_token does not exist" as message'
));
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- Drop the existing unique constraint if it exists (GORM might have created it differently)
SET @sql = (SELECT IF(
    (SELECT COUNT(*) FROM INFORMATION_SCHEMA.STATISTICS 
     WHERE TABLE_SCHEMA = DATABASE() 
     AND TABLE_NAME = 'users' 
     AND INDEX_NAME = 'uni_users_email_confirmation_token') > 0,
    'DROP INDEX uni_users_email_confirmation_token ON users',
    'SELECT "Index uni_users_email_confirmation_token does not exist" as message'
));
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- Recreate the unique index, allowing NULLs (MySQL unique indexes ignore NULL values)
CREATE UNIQUE INDEX idx_users_email_confirmation_token ON users(email_confirmation_token);
