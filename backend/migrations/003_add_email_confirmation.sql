-- Add email confirmation fields to users table (if they don't exist)
ALTER TABLE users 
ADD COLUMN IF NOT EXISTS email_confirmation_token VARCHAR(255) UNIQUE,
ADD COLUMN IF NOT EXISTS email_confirmation_expires TIMESTAMP NULL;

-- Create index for faster lookups (if it doesn't exist)
CREATE INDEX IF NOT EXISTS idx_users_email_confirmation_token ON users(email_confirmation_token);
