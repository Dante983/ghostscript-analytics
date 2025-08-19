package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"ghostscript-analytics/internal/config"
	"ghostscript-analytics/internal/database"
	"ghostscript-analytics/internal/models"
	"ghostscript-analytics/internal/services"
)

func main() {
	fmt.Println("🧪 Testing Page View Tracking")
	fmt.Println("=============================")

	// Load config
	cfg := config.Load()

	// Initialize database connections
	database.InitMySQL(cfg)
	database.InitClickHouse(cfg)

	// Initialize services
	enforcementService := services.NewUsageEnforcementService()

	// Get user
	db := database.GetDB()
	var user models.User
	if err := db.Where("email = ?", "john@example.com").First(&user).Error; err != nil {
		log.Fatal("Demo user not found. Please create a demo user first: go run scripts/create_demo_website.go")
	}

	// Get website
	var website models.Website
	if err := db.Where("user_id = ?", user.ID).First(&website).Error; err != nil {
		log.Fatal("Demo website not found")
	}

	fmt.Printf("Testing with user: %s %s (ID: %d)\n", user.FirstName, user.LastName, user.ID)
	fmt.Printf("Testing with website: %s (Tracking ID: %s)\n\n", website.Name, website.TrackingID)

	// Check initial usage
	fmt.Println("📊 Initial Usage Status:")
	checkUsageStatus(enforcementService, user.ID)

	// Test page view tracking by making direct HTTP requests
	fmt.Println("\n🚀 Simulating page views...")
	trackingData := map[string]interface{}{
		"page":              "/",
		"title":             "Home Page",
		"referrer":          "",
		"user_agent":        "Mozilla/5.0 (Test Browser)",
		"screen_resolution": "1920x1080",
	}

	for i := 1; i <= 5; i++ {
		// Create tracking request
		jsonData, _ := json.Marshal(trackingData)

		// Make HTTP request to tracking endpoint
		url := fmt.Sprintf("http://localhost:8000/track/%s", website.TrackingID)
		req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
		if err != nil {
			fmt.Printf("❌ Error creating request %d: %v\n", i, err)
			continue
		}

		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("User-Agent", "Mozilla/5.0 (Test Browser)")

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			fmt.Printf("❌ Error sending request %d: %v\n", i, err)
			continue
		}

		if resp.StatusCode == 200 {
			fmt.Printf("✅ Page view %d tracked successfully\n", i)
		} else {
			fmt.Printf("❌ Page view %d failed with status: %d\n", i, resp.StatusCode)
		}
		resp.Body.Close()

		// Small delay between requests
		time.Sleep(100 * time.Millisecond)
	}

	// Wait a moment for processing
	fmt.Println("\n⏳ Waiting for processing...")
	time.Sleep(2 * time.Second)

	// Check final usage
	fmt.Println("\n📊 Final Usage Status:")
	checkUsageStatus(enforcementService, user.ID)

	fmt.Println("\n✅ Test completed!")
}

func checkUsageStatus(enforcementService *services.UsageEnforcementService, userID uint) {
	status, err := enforcementService.GetUsageStatus(userID)
	if err != nil {
		fmt.Printf("❌ Failed to get usage status: %v\n", err)
		return
	}

	if pageViews, exists := status["page_views"]; exists {
		fmt.Printf("📄 Page Views: %d/%d (%d%%) - %s\n",
			pageViews.CurrentUsage, pageViews.Limit, pageViews.PercentageUsed, getStatusEmoji(pageViews))
		if pageViews.Message != "" {
			fmt.Printf("   Message: %s\n", pageViews.Message)
		}
	}

	if websites, exists := status["websites"]; exists {
		fmt.Printf("🌐 Websites: %d/%d (%d%%) - %s\n",
			websites.CurrentUsage, websites.Limit, websites.PercentageUsed, getStatusEmoji(websites))
		if websites.Message != "" {
			fmt.Printf("   Message: %s\n", websites.Message)
		}
	}
}

func getStatusEmoji(result *services.UsageCheckResult) string {
	if result.IsOverLimit {
		return "🚫 OVER LIMIT"
	}
	if result.IsNearLimit {
		return "⚠️ NEAR LIMIT"
	}
	return "✅ OK"
}
