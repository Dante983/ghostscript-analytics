package main

import (
	"fmt"
	"log"

	"ghostscript-analytics/internal/config"
	"ghostscript-analytics/internal/database"
	"ghostscript-analytics/internal/services"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize MySQL database
	if err := database.InitMySQL(cfg); err != nil {
		log.Fatalf("Failed to initialize MySQL: %v", err)
	}

	fmt.Println("Connected to MySQL database successfully")

	// Initialize subscription service
	subscriptionService := services.NewSubscriptionService()

	// Initialize default plans
	fmt.Println("Initializing default pricing plans...")
	if err := subscriptionService.InitializeDefaultPlans(); err != nil {
		log.Fatalf("Failed to initialize plans: %v", err)
	}

	fmt.Println("✅ Default pricing plans initialized successfully!")

	// Display the plans
	plans, err := subscriptionService.GetAllPlans()
	if err != nil {
		log.Fatalf("Failed to get plans: %v", err)
	}

	fmt.Printf("\n📋 Created %d pricing plans:\n", len(plans))
	for _, plan := range plans {
		price := "$0.00"
		if plan.Price > 0 {
			price = fmt.Sprintf("$%.2f", float64(plan.Price)/100)
		}
		fmt.Printf("  • %s (%s) - %s/%s\n", plan.Name, plan.PlanType, price, plan.BillingInterval)
		fmt.Printf("    Max Websites: %d, Max Page Views: %d/month\n", plan.MaxWebsites, plan.MaxPageViews)
		fmt.Printf("    Features: Realtime: %v, API: %v, Custom Domain: %v\n",
			plan.FeatureRealtime, plan.FeatureAPI, plan.FeatureCustomDomain)
		fmt.Println()
	}

	fmt.Println("✨ Plans initialization complete!")
}
