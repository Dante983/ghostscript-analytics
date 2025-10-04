package main

import (
	"log"

	"clickalytic-analytics/internal/config"
	"clickalytic-analytics/internal/database"
	"clickalytic-analytics/internal/models"

	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	// Load configuration
	cfg := config.Load()

	// Initialize MySQL database
	if err := database.InitMySQL(cfg); err != nil {
		log.Fatalf("Failed to initialize MySQL: %v", err)
	}

	// Get database connection for demo website creation
	db := database.GetDB()

	// Check if demo website already exists
	var existingWebsite models.Website
	if err := db.Where("tracking_id = ?", "gs_demo_website_123").First(&existingWebsite).Error; err == nil {
		log.Printf("Demo website already exists: %s (ID: %d)", existingWebsite.Name, existingWebsite.ID)
		return
	}

	// Create demo website manually
	demoWebsite := models.Website{
		UserID:     1, // Assuming user ID 1 exists
		Name:       "Demo Website",
		Domain:     "localhost",
		TrackingID: "gs_demo_website_123",
		IsActive:   true,
	}

	if err := db.Create(&demoWebsite).Error; err != nil {
		log.Fatalf("Failed to create demo website: %v", err)
	}

	log.Printf("Demo website created successfully!")
	log.Printf("- Name: %s", demoWebsite.Name)
	log.Printf("- Domain: %s", demoWebsite.Domain)
	log.Printf("- Tracking ID: %s", demoWebsite.TrackingID)
	log.Printf("- ID: %d", demoWebsite.ID)
	log.Println()
	log.Println("You can now test tracking with the demo website!")
	log.Println("Visit: http://localhost:5173/test-tracking.html")
}
