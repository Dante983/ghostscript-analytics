-- Add email confirmation fields to users table (if they don't exist)
-- Check if email_confirmation_token column exists, if not add it
SET @sql = (SELECT IF(
    (SELECT COUNT(*) FROM INFORMATION_SCHEMA.COLUMNS 
     WHERE TABLE_SCHEMA = DATABASE() 
     AND TABLE_NAME = 'users' 
     AND COLUMN_NAME = 'email_confirmation_token') = 0,
    'ALTER TABLE users ADD COLUMN email_confirmation_token VARCHAR(255) UNIQUE',
    'SELECT "Column email_confirmation_token already exists" as message'
));
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- Check if email_confirmation_expires column exists, if not add it
SET @sql = (SELECT IF(
    (SELECT COUNT(*) FROM INFORMATION_SCHEMA.COLUMNS 
     WHERE TABLE_SCHEMA = DATABASE() 
     AND TABLE_NAME = 'users' 
     AND COLUMN_NAME = 'email_confirmation_expires') = 0,
    'ALTER TABLE users ADD COLUMN email_confirmation_expires TIMESTAMP NULL',
    'SELECT "Column email_confirmation_expires already exists" as message'
));
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- Create index for faster lookups (if it doesn't exist)
SET @sql = (SELECT IF(
    (SELECT COUNT(*) FROM INFORMATION_SCHEMA.STATISTICS 
     WHERE TABLE_SCHEMA = DATABASE() 
     AND TABLE_NAME = 'users' 
     AND INDEX_NAME = 'idx_users_email_confirmation_token') = 0,
    'CREATE INDEX idx_users_email_confirmation_token ON users(email_confirmation_token)',
    'SELECT "Index idx_users_email_confirmation_token already exists" as message'
));
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;
