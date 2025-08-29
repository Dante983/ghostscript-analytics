-- MySQL migration for privacy tables
-- This creates the privacy-related tables in the MySQL database

-- Privacy consents table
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
    INDEX idx_session (session_id),
    INDEX idx_consent_timestamp (consent_timestamp),
    INDEX idx_opt_out (opt_out_timestamp)
);

-- Data retention policies table
CREATE TABLE IF NOT EXISTS data_retention_policies (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    website_id VARCHAR(255) NOT NULL,
    
    -- Retention periods (in days)
    analytics_data_retention INT DEFAULT 730, -- 2 years
    session_data_retention INT DEFAULT 90,   -- 3 months
    user_data_retention INT DEFAULT 2555,    -- 7 years
    log_data_retention INT DEFAULT 365,      -- 1 year
    
    -- Anonymization settings
    anonymize_old_data BOOLEAN DEFAULT TRUE,
    anonymization_method ENUM('hash', 'pseudonymize', 'delete') DEFAULT 'hash',
    
    -- GDPR compliance
    enable_data_portability BOOLEAN DEFAULT TRUE,
    enable_right_to_be_forgotten BOOLEAN DEFAULT TRUE,
    
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    
    UNIQUE KEY unique_website (website_id)
);

-- Data deletion requests table
CREATE TABLE IF NOT EXISTS data_deletion_requests (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    website_id VARCHAR(255) NOT NULL,
    visitor_id VARCHAR(255) NOT NULL,
    email VARCHAR(255) NOT NULL,
    reason TEXT,
    
    -- Request status
    status ENUM('pending', 'processing', 'completed', 'rejected') DEFAULT 'pending',
    request_date TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    processed_date TIMESTAMP NULL,
    processed_by BIGINT UNSIGNED NULL,
    notes TEXT,
    
    -- Processing details
    data_types_requested JSON,
    deletion_method ENUM('anonymize', 'delete', 'export') DEFAULT 'delete',
    
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    
    INDEX idx_website_visitor (website_id, visitor_id),
    INDEX idx_status (status),
    INDEX idx_request_date (request_date)
);

-- Privacy settings table
CREATE TABLE IF NOT EXISTS privacy_settings (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    website_id VARCHAR(255) NOT NULL,
    
    -- Cookie banner settings
    cookie_banner_enabled BOOLEAN DEFAULT TRUE,
    cookie_banner_text TEXT,
    cookie_banner_position ENUM('top', 'bottom', 'left', 'right') DEFAULT 'bottom',
    cookie_banner_theme ENUM('light', 'dark', 'auto') DEFAULT 'auto',
    
    -- Data collection preferences
    collect_ip_addresses BOOLEAN DEFAULT TRUE,
    collect_user_agent BOOLEAN DEFAULT TRUE,
    collect_location_data BOOLEAN DEFAULT FALSE,
    collect_device_info BOOLEAN DEFAULT TRUE,
    
    -- Consent management
    require_explicit_consent BOOLEAN DEFAULT TRUE,
    consent_version VARCHAR(50) DEFAULT '1.0',
    consent_expiry_days INT DEFAULT 365,
    
    -- Contact information
    privacy_contact_email VARCHAR(255),
    privacy_contact_phone VARCHAR(50),
    privacy_policy_url VARCHAR(500),
    
    -- Compliance settings
    gdpr_compliant BOOLEAN DEFAULT TRUE,
    ccpa_compliant BOOLEAN DEFAULT TRUE,
    cookie_law_compliant BOOLEAN DEFAULT TRUE,
    
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    
    UNIQUE KEY unique_website (website_id)
);

-- Privacy audit logs table
CREATE TABLE IF NOT EXISTS privacy_audit_logs (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    website_id VARCHAR(255) NOT NULL,
    visitor_id VARCHAR(255) NULL,
    
    -- Action details
    action VARCHAR(100) NOT NULL,
    description TEXT,
    ip_address VARCHAR(45),
    user_agent TEXT,
    
    -- Request data
    request_data JSON,
    
    -- Timestamp
    timestamp TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    INDEX idx_website (website_id),
    INDEX idx_visitor (visitor_id),
    INDEX idx_action (action),
    INDEX idx_timestamp (timestamp)
);

-- Insert default privacy settings for existing websites
INSERT IGNORE INTO privacy_settings (website_id, cookie_banner_enabled, cookie_banner_text, collect_ip_addresses, collect_user_agent, collect_device_info, require_explicit_consent)
SELECT DISTINCT id, TRUE, 'This website uses cookies to improve your experience. By continuing to use this site, you consent to our use of cookies.', TRUE, TRUE, TRUE, TRUE
FROM websites;

-- Insert default retention policies for existing websites
INSERT IGNORE INTO data_retention_policies (website_id, analytics_data_retention, session_data_retention, user_data_retention, log_data_retention, anonymize_old_data)
SELECT DISTINCT id, 730, 90, 2555, 365, TRUE
FROM websites;
