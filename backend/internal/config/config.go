package config

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Port        string
	GinMode     string
	JWTSecret   string
	Database    DatabaseConfig
	ClickHouse  ClickHouseConfig
	Redis       RedisConfig
	Paddle      PaddleConfig
	Email       EmailConfig
	CORSOrigins []string
	// Tracking configuration
	AllowedOrigins []string
}

type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
}

type ClickHouseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Database string
}

type RedisConfig struct {
	Host     string
	Port     string
	Password string
}

type PaddleConfig struct {
	SecretKey         string
	PublishableKey    string
	WebhookSecret     string
	PriceIDFree       string
	PriceIDPro        string
	PriceIDEnterprise string
	Environment       string // "sandbox" or "production"
}

type EmailConfig struct {
	SMTPHost     string
	SMTPPort     string
	SMTPUsername string
	SMTPPassword string
	FromEmail    string
	FromName     string
	BaseURL      string
}

func Load() *Config {
	// Load .env file - try multiple possible paths
	envPaths := []string{
		".env",           // Current directory
		"../.env",        // Parent directory
		"../../.env",     // Grandparent directory
		"./backend/.env", // Backend subdirectory
	}

	loaded := false
	for _, path := range envPaths {
		if err := godotenv.Load(path); err == nil {
			log.Printf("Loaded .env file from: %s", path)
			loaded = true
			break
		}
	}

	if !loaded {
		log.Println("No .env file found, using environment variables")
	}

	return &Config{
		Port:      getEnv("PORT", "8000"),
		GinMode:   getEnv("GIN_MODE", "debug"),
		JWTSecret: getEnv("JWT_SECRET", "default-secret-change-me"),
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "3306"),
			User:     getEnv("DB_USER", "ghostscript"),
			Password: getEnv("DB_PASSWORD", "password123"),
			Name:     getEnv("DB_NAME", "ghostscript"),
		},
		ClickHouse: ClickHouseConfig{
			Host:     getEnv("CLICKHOUSE_HOST", "localhost"),
			Port:     getEnv("CLICKHOUSE_PORT", "8123"),
			User:     getEnv("CLICKHOUSE_USER", "analytics"),
			Password: getEnv("CLICKHOUSE_PASSWORD", "password123"),
			Database: getEnv("CLICKHOUSE_DB", "analytics"),
		},
		Redis: RedisConfig{
			Host:     getEnv("REDIS_HOST", "localhost"),
			Port:     getEnv("REDIS_PORT", "6379"),
			Password: getEnv("REDIS_PASSWORD", ""),
		},
		Paddle: PaddleConfig{
			SecretKey:         getEnv("PADDLE_SECRET_KEY", ""),
			PublishableKey:    getEnv("PADDLE_PUBLISHABLE_KEY", ""),
			WebhookSecret:     getEnv("PADDLE_WEBHOOK_SECRET", ""),
			PriceIDFree:       getEnv("PADDLE_PRICE_ID_FREE", ""),
			PriceIDPro:        getEnv("PADDLE_PRICE_ID_PRO", ""),
			PriceIDEnterprise: getEnv("PADDLE_PRICE_ID_ENTERPRISE", ""),
			Environment:       getEnv("PADDLE_ENVIRONMENT", "sandbox"),
		},
		Email: EmailConfig{
			SMTPHost:     getEnv("SMTP_HOST", "smtp.gmail.com"),
			SMTPPort:     getEnv("SMTP_PORT", "587"),
			SMTPUsername: getEnv("SMTP_USERNAME", ""),
			SMTPPassword: getEnv("SMTP_PASSWORD", ""),
			FromEmail:    getEnv("FROM_EMAIL", "noreply@ghostscript-analytics.com"),
			FromName:     getEnv("FROM_NAME", "Ghostscript Analytics"),
			BaseURL:      getEnv("BASE_URL", "http://localhost:3000"),
		},
		CORSOrigins: strings.Split(getEnv("CORS_ORIGINS", "http://localhost:3000"), ","),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// Validate checks if all required configuration is present
func (c *Config) Validate() error {
	var errors []string

	// Check critical environment variables
	if c.JWTSecret == "default-secret-change-me" {
		errors = append(errors, "JWT_SECRET must be set to a secure value")
	}

	// Check Paddle configuration
	if c.Paddle.SecretKey == "" {
		errors = append(errors, "PADDLE_SECRET_KEY is required")
	}
	if c.Paddle.PublishableKey == "" {
		errors = append(errors, "PADDLE_PUBLISHABLE_KEY is required")
	}
	if c.Paddle.WebhookSecret == "" {
		errors = append(errors, "PADDLE_WEBHOOK_SECRET is required")
	}

	// Validate Paddle environment
	if c.Paddle.Environment != "sandbox" && c.Paddle.Environment != "production" {
		errors = append(errors, "PADDLE_ENVIRONMENT must be either 'sandbox' or 'production'")
	}

	// Check if we're in production mode
	if c.Paddle.Environment == "production" {
		// Additional production checks
		if c.GinMode == "debug" {
			errors = append(errors, "GIN_MODE should be 'release' in production")
		}
		if c.JWTSecret == "default-secret-change-me" {
			errors = append(errors, "JWT_SECRET must be changed from default in production")
		}
	}

	if len(errors) > 0 {
		return fmt.Errorf("configuration validation failed:\n- %s", strings.Join(errors, "\n- "))
	}

	return nil
}
