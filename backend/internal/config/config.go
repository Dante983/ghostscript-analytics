package config

import (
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
	Stripe      StripeConfig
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

type StripeConfig struct {
	SecretKey         string
	PublishableKey    string
	WebhookSecret     string
	PriceIDFree       string
	PriceIDPro        string
	PriceIDEnterprise string
}

func Load() *Config {
	// Load .env file
	if err := godotenv.Load(); err != nil {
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
		Stripe: StripeConfig{
			SecretKey:         getEnv("STRIPE_SECRET_KEY", ""),
			PublishableKey:    getEnv("STRIPE_PUBLISHABLE_KEY", ""),
			WebhookSecret:     getEnv("STRIPE_WEBHOOK_SECRET", ""),
			PriceIDFree:       getEnv("STRIPE_PRICE_ID_FREE", ""),
			PriceIDPro:        getEnv("STRIPE_PRICE_ID_PRO", ""),
			PriceIDEnterprise: getEnv("STRIPE_PRICE_ID_ENTERPRISE", ""),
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
