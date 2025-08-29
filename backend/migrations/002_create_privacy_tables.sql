-- Migration: Create privacy tables for GDPR/CCPA compliance
-- Created: 2024-01-XX
-- Description: Adds privacy consent, settings, and audit tables

-- Create privacy_consents table
CREATE TABLE IF NOT EXISTS privacy_consents (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    website_id VARCHAR(255) NOT NULL,
    visitor_id VARCHAR(255) NOT NULL,
    session_id VARCHAR(255) NOT NULL,
    
    -- Consent types
    analytics_consent BOOLEAN DEFAULT FALSE,
    marketing_consent BOOLEAN DEFAULT FALSE,
    necessary_consent BOOLEAN DEFAULT TRUE,
    preferences_consent BOOLEAN DEFAULT FALSE,
    
    -- Consent metadata
    consent_version VARCHAR(50),
    consent_timestamp TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    ip_address VARCHAR(45),
    user_agent TEXT,
    
    -- Opt-out tracking
    opt_out_timestamp TIMESTAMP NULL,
    opt_out_reason VARCHAR(255),
    
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    
    INDEX idx_website_visitor (website_id, visitor_id),
    INDEX idx_consent_timestamp (consent_timestamp),
    INDEX idx_deleted_at (deleted_at)
);

-- Create data_retention_policies table
CREATE TABLE IF NOT EXISTS data_retention_policies (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    website_id VARCHAR(255) NOT NULL UNIQUE,
    
    -- Retention periods (in days)
    page_views_retention INT DEFAULT 2555, -- 7 years
    sessions_retention INT DEFAULT 1095,   -- 3 years
    events_retention INT DEFAULT 1095,     -- 3 years
    consent_retention INT DEFAULT 2555,    -- 7 years
    
    -- Anonymization settings
    anonymize_ip_after INT DEFAULT 90,      -- 90 days
    anonymize_user_agent_after INT DEFAULT 365, -- 1 year
    
    -- Data processing settings
    allow_data_export BOOLEAN DEFAULT TRUE,
    allow_data_deletion BOOLEAN DEFAULT TRUE,
    allow_data_portability BOOLEAN DEFAULT TRUE,
    
    -- Compliance settings
    gdpr_compliant BOOLEAN DEFAULT TRUE,
    ccpa_compliant BOOLEAN DEFAULT TRUE,
    
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    
    INDEX idx_website_id (website_id),
    INDEX idx_deleted_at (deleted_at)
);

-- Create data_deletion_requests table
CREATE TABLE IF NOT EXISTS data_deletion_requests (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    website_id VARCHAR(255) NOT NULL,
    visitor_id VARCHAR(255) NOT NULL,
    email VARCHAR(255),
    
    -- Request details
    request_type VARCHAR(50), -- deletion, portability, rectification
    reason TEXT,
    status VARCHAR(50) DEFAULT 'pending', -- pending, processing, completed, rejected
    
    -- Processing
    requested_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    processed_at TIMESTAMP NULL,
    processed_by BIGINT UNSIGNED,
    notes TEXT,
    
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    
    INDEX idx_website_id (website_id),
    INDEX idx_visitor_id (visitor_id),
    INDEX idx_status (status),
    INDEX idx_requested_at (requested_at),
    INDEX idx_deleted_at (deleted_at)
);

-- Create privacy_settings table
CREATE TABLE IF NOT EXISTS privacy_settings (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    website_id VARCHAR(255) NOT NULL UNIQUE,
    
    -- Cookie settings
    show_cookie_banner BOOLEAN DEFAULT TRUE,
    require_explicit_consent BOOLEAN DEFAULT TRUE,
    allow_reject_all BOOLEAN DEFAULT TRUE,
    
    -- Data collection settings
    collect_ip_address BOOLEAN DEFAULT TRUE,
    collect_user_agent BOOLEAN DEFAULT TRUE,
    collect_location BOOLEAN DEFAULT TRUE,
    collect_device_info BOOLEAN DEFAULT TRUE,
    
    -- Privacy policy
    privacy_policy_url VARCHAR(500),
    terms_of_service_url VARCHAR(500),
    contact_email VARCHAR(255),
    
    -- Banner customization
    banner_title VARCHAR(255) DEFAULT 'We use cookies to enhance your experience',
    banner_message TEXT DEFAULT 'This website uses cookies to analyze traffic and personalize content. You can choose which types of cookies to allow.',
    accept_button_text VARCHAR(100) DEFAULT 'Accept All',
    reject_button_text VARCHAR(100) DEFAULT 'Reject All',
    settings_button_text VARCHAR(100) DEFAULT 'Cookie Settings',
    
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    
    INDEX idx_website_id (website_id),
    INDEX idx_deleted_at (deleted_at)
);

-- Create privacy_audit_logs table
CREATE TABLE IF NOT EXISTS privacy_audit_logs (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    website_id VARCHAR(255) NOT NULL,
    user_id BIGINT UNSIGNED NULL,
    visitor_id VARCHAR(255),
    
    -- Action details
    action VARCHAR(100) NOT NULL,
    action_type VARCHAR(50), -- consent, deletion, export, etc.
    description TEXT,
    
    -- Metadata
    ip_address VARCHAR(45),
    user_agent TEXT,
    request_data TEXT, -- JSON string
    
    timestamp TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    INDEX idx_website_id (website_id),
    INDEX idx_visitor_id (visitor_id),
    INDEX idx_action_type (action_type),
    INDEX idx_timestamp (timestamp),
    INDEX idx_created_at (created_at)
);

-- Insert default privacy settings for existing websites
INSERT IGNORE INTO privacy_settings (website_id, created_at, updated_at)
SELECT DISTINCT tracking_id, NOW(), NOW()
FROM websites
WHERE tracking_id IS NOT NULL;

-- Insert default retention policies for existing websites
INSERT IGNORE INTO data_retention_policies (website_id, created_at, updated_at)
SELECT DISTINCT tracking_id, NOW(), NOW()
FROM websites
WHERE tracking_id IS NOT NULL;
