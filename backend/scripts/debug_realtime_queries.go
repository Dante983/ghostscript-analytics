package main

import (
	"context"
	"fmt"
	"log"

	"clickalytic-analytics/internal/config"
	"clickalytic-analytics/internal/database"
)

func main() {
	// Load configuration
	cfg := config.Load()
	cfg.ClickHouse.Port = "8123" // Override port

	// Initialize ClickHouse
	if err := database.InitClickHouse(cfg); err != nil {
		log.Fatalf("Failed to initialize ClickHouse: %v", err)
	}

	client := database.GetClickHouseClient()
	ctx := context.Background()
	websiteID := "demo-website-123"

	fmt.Println("=== DEBUGGING REAL-TIME QUERIES ===")

	// Test 1: Check recent data timestamps
	fmt.Println("\n1. Recent data check:")
	query1 := `
		SELECT 
			timestamp,
			url,
			country,
			referrer
		FROM analytics.page_views 
		WHERE website_id = ? 
		ORDER BY timestamp DESC 
		LIMIT 10
	`

	rows1, err := client.Client.Query(ctx, query1, websiteID)
	if err != nil {
		log.Printf("Query 1 failed: %v", err)
	} else {
		defer rows1.Close()
		fmt.Println("Most recent 10 page views:")
		for rows1.Next() {
			var timestamp, url, country, referrer string
			if err := rows1.Scan(&timestamp, &url, &country, &referrer); err != nil {
				continue
			}
			fmt.Printf("  %s | %s | %s | %s\n", timestamp, url, country, referrer)
		}
	}

	// Test 2: Top pages (2 hours)
	fmt.Println("\n2. Top pages (last 2 hours):")
	query2 := `
		SELECT 
			url,
			COUNT(*) as page_views
		FROM analytics.page_views 
		WHERE website_id = ? 
		AND timestamp >= now() - INTERVAL 2 HOUR
		GROUP BY url 
		ORDER BY page_views DESC 
		LIMIT 5
	`

	rows2, err := client.Client.Query(ctx, query2, websiteID)
	if err != nil {
		log.Printf("Query 2 failed: %v", err)
	} else {
		defer rows2.Close()
		count := 0
		for rows2.Next() {
			var url string
			var pageViews uint64
			if err := rows2.Scan(&url, &pageViews); err != nil {
				continue
			}
			fmt.Printf("  %s: %d views\n", url, pageViews)
			count++
		}
		if count == 0 {
			fmt.Println("  No results found")
		}
	}

	// Test 3: Top countries (2 hours)
	fmt.Println("\n3. Top countries (last 2 hours):")
	query3 := `
		SELECT 
			country,
			COUNT(DISTINCT visitor_id) as visitors
		FROM analytics.page_views 
		WHERE website_id = ? 
		AND timestamp >= now() - INTERVAL 2 HOUR
		AND country != ''
		GROUP BY country 
		ORDER BY visitors DESC 
		LIMIT 5
	`

	rows3, err := client.Client.Query(ctx, query3, websiteID)
	if err != nil {
		log.Printf("Query 3 failed: %v", err)
	} else {
		defer rows3.Close()
		count := 0
		for rows3.Next() {
			var country string
			var visitors uint64
			if err := rows3.Scan(&country, &visitors); err != nil {
				continue
			}
			fmt.Printf("  %s: %d visitors\n", country, visitors)
			count++
		}
		if count == 0 {
			fmt.Println("  No results found")
		}
	}

	// Test 4: Check all data (24 hours) for comparison
	fmt.Println("\n4. Top pages (last 24 hours for comparison):")
	query4 := `
		SELECT 
			url,
			COUNT(*) as page_views
		FROM analytics.page_views 
		WHERE website_id = ? 
		AND timestamp >= now() - INTERVAL 24 HOUR
		GROUP BY url 
		ORDER BY page_views DESC 
		LIMIT 5
	`

	rows4, err := client.Client.Query(ctx, query4, websiteID)
	if err != nil {
		log.Printf("Query 4 failed: %v", err)
	} else {
		defer rows4.Close()
		for rows4.Next() {
			var url string
			var pageViews uint64
			if err := rows4.Scan(&url, &pageViews); err != nil {
				continue
			}
			fmt.Printf("  %s: %d views\n", url, pageViews)
		}
	}

	fmt.Println("\n=== DEBUG COMPLETE ===")
}
