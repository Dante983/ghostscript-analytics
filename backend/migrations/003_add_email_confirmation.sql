-- Add email confirmation fields to users table
ALTER TABLE users 
ADD COLUMN email_confirmation_token VARCHAR(255) UNIQUE,
ADD COLUMN email_confirmation_expires TIMESTAMP NULL;

-- Create index for faster lookups
CREATE INDEX idx_users_email_confirmation_token ON users(email_confirmation_token);
