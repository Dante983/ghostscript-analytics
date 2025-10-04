package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"clickalytic-analytics/internal/config"
	"clickalytic-analytics/internal/database"
	"clickalytic-analytics/internal/models"
	"clickalytic-analytics/internal/services"
)

func main() {
	fmt.Println("🧪 Usage Limits Testing Script")
	fmt.Println("================================")

	// Load config
	cfg := config.Load()

	// Initialize database connections
	database.InitMySQL(cfg)
	database.InitClickHouse(cfg)

	// Find a demo user and website
	db := database.GetDB()
	var user models.User
	if err := db.Where("email = ?", "john@example.com").First(&user).Error; err != nil {
		log.Fatal("Demo user not found. Please create a demo user first: go run scripts/create_demo_website.go")
	}

	var website models.Website
	if err := db.Where("user_id = ?", user.ID).First(&website).Error; err != nil {
		log.Fatal("Demo website not found. Please create a demo website first: go run scripts/create_demo_website.go")
	}

	fmt.Printf("Testing with user: %s %s (ID: %d)\n", user.FirstName, user.LastName, user.ID)
	fmt.Printf("Testing with website: %s (Tracking ID: %s)\n", website.Name, website.TrackingID)
	fmt.Println()

	// Create services
	enforcementService := services.NewUsageEnforcementService()
	subscriptionService := services.NewSubscriptionService()

	// Show current subscription info
	subscription, err := subscriptionService.GetUserSubscription(user.ID)
	if err != nil || subscription == nil {
		fmt.Println("❌ No subscription found for user")
		return
	}

	fmt.Printf("Current Plan: %s\n", subscription.Plan.Name)
	fmt.Printf("Max Page Views: %d\n", subscription.Plan.MaxPageViews)
	fmt.Printf("Max Websites: %d\n", subscription.Plan.MaxWebsites)
	fmt.Println()

	// Test current usage limits
	fmt.Println("📊 Current Usage Status:")
	fmt.Println("------------------------")

	pageViewResult, err := enforcementService.CheckPageViewLimit(user.ID)
	if err != nil {
		log.Printf("Error checking page view limit: %v", err)
	} else {
		fmt.Printf("Page Views: %d/%d (%d%%) - %s\n",
			pageViewResult.CurrentUsage, pageViewResult.Limit,
			pageViewResult.PercentageUsed, getStatusEmoji(pageViewResult))
	}

	websiteResult, err := enforcementService.CheckWebsiteLimit(user.ID)
	if err != nil {
		log.Printf("Error checking website limit: %v", err)
	} else {
		fmt.Printf("Websites: %d/%d (%d%%) - %s\n",
			websiteResult.CurrentUsage, websiteResult.Limit,
			websiteResult.PercentageUsed, getStatusEmoji(websiteResult))
	}
	fmt.Println()

	// Interactive testing menu
	for {
		fmt.Println("🎮 Test Options:")
		fmt.Println("1. Simulate page views (send tracking requests)")
		fmt.Println("2. Reset usage counters")
		fmt.Println("3. Check usage status")
		fmt.Println("4. Test website creation limit")
		fmt.Println("5. Exit")
		fmt.Print("Enter choice (1-5): ")

		var choice string
		fmt.Scanln(&choice)

		switch choice {
		case "1":
			simulatePageViews(website.TrackingID)
		case "2":
			resetUsage(enforcementService, user.ID)
		case "3":
			checkUsageStatus(enforcementService, user.ID)
		case "4":
			testWebsiteCreation(user.ID)
		case "5":
			fmt.Println("👋 Goodbye!")
			return
		default:
			fmt.Println("❌ Invalid choice")
		}
		fmt.Println()
	}
}

func getStatusEmoji(result *services.UsageCheckResult) string {
	if result.IsOverLimit {
		return "🚫 BLOCKED"
	} else if result.IsNearLimit {
		return "⚠️  WARNING"
	}
	return "✅ OK"
}

func simulatePageViews(trackingID string) {
	fmt.Print("How many page views to simulate? (1-100): ")
	var count int
	fmt.Scanln(&count)

	if count < 1 || count > 100 {
		fmt.Println("❌ Invalid count. Using 10.")
		count = 10
	}

	fmt.Printf("🚀 Simulating %d page views...\n", count)

	for i := 0; i < count; i++ {
		// Create a page view request
		pageView := map[string]interface{}{
			"tracking_id":   trackingID,
			"url":           fmt.Sprintf("https://example.com/page-%d", i+1),
			"title":         fmt.Sprintf("Test Page %d", i+1),
			"referrer":      "https://google.com",
			"user_agent":    "Mozilla/5.0 (Test Browser)",
			"language":      "en-US",
			"screen_width":  1920,
			"screen_height": 1080,
			"timestamp":     time.Now().Unix(),
		}

		// Send to tracking endpoint
		jsonData, _ := json.Marshal(pageView)
		resp, err := http.Post("http://localhost:8000/api/v1/track/pageview",
			"application/json", bytes.NewBuffer(jsonData))

		if err != nil {
			fmt.Printf("❌ Request %d failed: %v\n", i+1, err)
			continue
		}

		// Read response
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()

		var response map[string]interface{}
		json.Unmarshal(body, &response)

		if resp.StatusCode == 200 && response["success"] == true {
			fmt.Printf("✅ Page view %d tracked successfully\n", i+1)
		} else {
			// Check if limit was exceeded
			if limitExceeded, exists := response["limit_exceeded"]; exists && limitExceeded == true {
				fmt.Printf("🚫 Page view %d BLOCKED - Limit exceeded: %s\n", i+1, response["message"])
			} else {
				fmt.Printf("❌ Page view %d failed: %s\n", i+1, response["message"])
			}
		}

		// Small delay to avoid overwhelming the server
		time.Sleep(100 * time.Millisecond)
	}

	fmt.Printf("✅ Completed simulating %d page views\n", count)
}

func resetUsage(enforcementService *services.UsageEnforcementService, userID uint) {
	fmt.Print("Are you sure you want to reset usage counters? (y/N): ")
	var confirm string
	fmt.Scanln(&confirm)

	if confirm == "y" || confirm == "Y" {
		if err := enforcementService.ResetUsageCounters(userID); err != nil {
			fmt.Printf("❌ Failed to reset usage: %v\n", err)
		} else {
			fmt.Println("✅ Usage counters reset successfully")
		}
	} else {
		fmt.Println("❌ Reset cancelled")
	}
}

func checkUsageStatus(enforcementService *services.UsageEnforcementService, userID uint) {
	fmt.Println("📊 Checking current usage status...")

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

func testWebsiteCreation(userID uint) {
	fmt.Println("🌐 Testing website creation limit...")

	websiteService := services.NewWebsiteService()

	// Try to create a test website
	req := services.CreateWebsiteRequest{
		Name:   fmt.Sprintf("Test Website %d", time.Now().Unix()),
		Domain: fmt.Sprintf("test%d.example.com", time.Now().Unix()),
	}

	website, err := websiteService.CreateWebsite(userID, req)
	if err != nil {
		fmt.Printf("🚫 Website creation BLOCKED: %s\n", err.Error())
	} else {
		fmt.Printf("✅ Website created successfully: %s (ID: %d)\n", website.Name, website.ID)

		// Clean up - delete the test website
		websiteService.DeleteWebsite(userID, website.ID)
		fmt.Println("🗑️  Test website cleaned up")
	}
}
