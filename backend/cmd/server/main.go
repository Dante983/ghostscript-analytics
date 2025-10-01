package main

import (
	"fmt"
	"log"

	"ghostscript-analytics/internal/api"
	"ghostscript-analytics/internal/config"
	"ghostscript-analytics/internal/database"
	"ghostscript-analytics/internal/services"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		log.Fatalf("Configuration validation failed: %v", err)
	}

	// Initialize MySQL
	if err := database.InitMySQL(cfg); err != nil {
		log.Fatalf("Failed to initialize MySQL: %v", err)
	}

	// Run database migrations automatically
	log.Println("🔄 Running database migrations...")
	db := database.GetDB()
	migrationService := database.NewMigrationService(db)
	if err := migrationService.RunMigrations(); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}
	log.Println("✅ Database migrations completed")

	// Initialize ClickHouse
	if err := database.InitClickHouse(cfg); err != nil {
		log.Fatalf("Failed to initialize ClickHouse: %v", err)
	}

	// Run ClickHouse migrations automatically
	log.Println("🔄 Running ClickHouse migrations...")
	chConn := database.GetClickHouse()
	chMigrationService := database.NewClickHouseMigrationService(chConn)
	if err := chMigrationService.RunMigrations(); err != nil {
		log.Fatalf("Failed to run ClickHouse migrations: %v", err)
	}
	log.Println("✅ ClickHouse migrations completed")

	// Initialize Redis
	if err := database.InitRedis(cfg); err != nil {
		log.Fatalf("Failed to initialize Redis: %v", err)
	}

	// Initialize Email Service
	services.InitEmailService(cfg)
	log.Println("✅ Email service initialized")

	// Setup routes
	router := api.SetupRoutes(cfg)

	// Start server
	addr := fmt.Sprintf(":%s", cfg.Port)
	log.Printf("Starting server on %s", addr)

	if err := router.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
