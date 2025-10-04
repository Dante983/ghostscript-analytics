package main

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"time"

	"clickalytic-analytics/internal/config"
	"clickalytic-analytics/internal/database"

	"github.com/google/uuid"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize ClickHouse
	if err := database.InitClickHouse(cfg); err != nil {
		log.Fatalf("Failed to initialize ClickHouse: %v", err)
	}

	client := database.GetClickHouseClient()
	ctx := context.Background()

	log.Println("Generating sample analytics data...")

	// Sample data configuration
	websiteID := "demo-website-123"
	countries := []string{"United States", "United Kingdom", "Germany", "France", "Canada", "Australia", "Japan", "Brazil"}
	browsers := []string{"Chrome", "Firefox", "Safari", "Edge", "Opera"}
	os := []string{"Windows", "macOS", "Linux", "iOS", "Android"}
	deviceTypes := []string{"desktop", "mobile", "tablet"}
	pages := []string{"/", "/about", "/products", "/contact", "/blog", "/pricing", "/docs", "/support"}
	referrers := []string{
		"https://google.com",
		"https://facebook.com",
		"https://twitter.com",
		"https://linkedin.com",
		"",
		"https://github.com",
		"https://reddit.com",
	}

	// Generate data for the last 24 hours
	endTime := time.Now()
	startTime := endTime.Add(-24 * time.Hour)

	// Generate 1000 page views
	for i := 0; i < 1000; i++ {
		// Random timestamp within the last 24 hours
		randomDuration := time.Duration(rand.Int63n(int64(24 * time.Hour)))
		timestamp := startTime.Add(randomDuration)

		// Create page view data
		pageView := map[string]interface{}{
			"id":            uuid.New().String(),
			"website_id":    websiteID,
			"session_id":    uuid.New().String(),
			"visitor_id":    uuid.New().String(),
			"timestamp":     timestamp,
			"url":           "https://example.com" + pages[rand.Intn(len(pages))],
			"referrer":      referrers[rand.Intn(len(referrers))],
			"user_agent":    "Mozilla/5.0 (compatible; SampleBot/1.0)",
			"ip_address":    generateRandomIP(),
			"country":       countries[rand.Intn(len(countries))],
			"region":        "Sample Region",
			"city":          "Sample City",
			"device_type":   deviceTypes[rand.Intn(len(deviceTypes))],
			"browser":       browsers[rand.Intn(len(browsers))],
			"os":            os[rand.Intn(len(os))],
			"screen_width":  uint16(1920),
			"screen_height": uint16(1080),
			"created_at":    timestamp,
		}

		// Insert into ClickHouse
		err := client.Client.AsyncInsert(ctx, `
			INSERT INTO analytics.page_views (
				id, website_id, session_id, visitor_id, timestamp, url, referrer,
				user_agent, ip_address, country, region, city, device_type,
				browser, os, screen_width, screen_height, created_at
			) VALUES (
				?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?
			)`,
			false,
			pageView["id"], pageView["website_id"], pageView["session_id"],
			pageView["visitor_id"], pageView["timestamp"], pageView["url"],
			pageView["referrer"], pageView["user_agent"], pageView["ip_address"],
			pageView["country"], pageView["region"], pageView["city"],
			pageView["device_type"], pageView["browser"], pageView["os"],
			pageView["screen_width"], pageView["screen_height"], pageView["created_at"],
		)

		if err != nil {
			log.Printf("Failed to insert page view: %v", err)
		}

		if (i+1)%100 == 0 {
			log.Printf("Inserted %d page views", i+1)
		}
	}

	// Generate some real-time data (last 5 minutes) for active visitors
	realtimeStart := endTime.Add(-5 * time.Minute)
	for i := 0; i < 50; i++ {
		randomDuration := time.Duration(rand.Int63n(int64(5 * time.Minute)))
		timestamp := realtimeStart.Add(randomDuration)

		pageView := map[string]interface{}{
			"id":            uuid.New().String(),
			"website_id":    websiteID,
			"session_id":    uuid.New().String(),
			"visitor_id":    uuid.New().String(),
			"timestamp":     timestamp,
			"url":           "https://example.com" + pages[rand.Intn(len(pages))],
			"referrer":      referrers[rand.Intn(len(referrers))],
			"user_agent":    "Mozilla/5.0 (compatible; SampleBot/1.0)",
			"ip_address":    generateRandomIP(),
			"country":       countries[rand.Intn(len(countries))],
			"region":        "Sample Region",
			"city":          "Sample City",
			"device_type":   deviceTypes[rand.Intn(len(deviceTypes))],
			"browser":       browsers[rand.Intn(len(browsers))],
			"os":            os[rand.Intn(len(os))],
			"screen_width":  uint16(1920),
			"screen_height": uint16(1080),
			"created_at":    timestamp,
		}

		err := client.Client.AsyncInsert(ctx, `
			INSERT INTO analytics.page_views (
				id, website_id, session_id, visitor_id, timestamp, url, referrer,
				user_agent, ip_address, country, region, city, device_type,
				browser, os, screen_width, screen_height, created_at
			) VALUES (
				?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?
			)`,
			false,
			pageView["id"], pageView["website_id"], pageView["session_id"],
			pageView["visitor_id"], pageView["timestamp"], pageView["url"],
			pageView["referrer"], pageView["user_agent"], pageView["ip_address"],
			pageView["country"], pageView["region"], pageView["city"],
			pageView["device_type"], pageView["browser"], pageView["os"],
			pageView["screen_width"], pageView["screen_height"], pageView["created_at"],
		)

		if err != nil {
			log.Printf("Failed to insert real-time page view: %v", err)
		}
	}

	log.Println("Sample data generation completed!")
	log.Printf("Generated data for website ID: %s", websiteID)
	log.Println("You can now test the real-time dashboard")
}

func generateRandomIP() string {
	return fmt.Sprintf("%d.%d.%d.%d",
		rand.Intn(255), rand.Intn(255), rand.Intn(255), rand.Intn(255))
}
