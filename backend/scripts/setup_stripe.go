package main

import (
	"fmt"
	"log"

	"ghostscript-analytics/internal/config"
	"ghostscript-analytics/internal/database"
	"ghostscript-analytics/internal/services"
)

func main() {
	fmt.Println("🚀 Setting up Stripe integration...")

	// Load configuration first (this loads the .env file)
	cfg := config.Load()

	// Check if Stripe keys are configured
	if cfg.Stripe.SecretKey == "" || cfg.Stripe.PublishableKey == "" {
		fmt.Println("❌ Stripe keys not configured!")
		fmt.Println("\n📋 To set up Stripe:")
		fmt.Println("1. Go to https://dashboard.stripe.com/")
		fmt.Println("2. Create a new account or login")
		fmt.Println("3. Get your API keys from the Developers section")
		fmt.Println("4. Add keys to backend/.env file:")
		fmt.Println("   STRIPE_SECRET_KEY=sk_test_...")
		fmt.Println("   STRIPE_PUBLISHABLE_KEY=pk_test_...")
		fmt.Println("   STRIPE_WEBHOOK_SECRET=whsec_...")
		fmt.Println("\n5. Run this script again after adding the keys")
		return
	}

	// Initialize MySQL database
	if err := database.InitMySQL(cfg); err != nil {
		log.Fatalf("Failed to initialize MySQL: %v", err)
	}

	fmt.Println("✅ Connected to MySQL database")

	// Initialize services
	subscriptionService := services.NewSubscriptionService()
	stripeService := services.NewStripeService(cfg)

	// Initialize default plans
	fmt.Println("📋 Initializing default pricing plans...")
	if err := subscriptionService.InitializeDefaultPlans(); err != nil {
		log.Fatalf("Failed to initialize plans: %v", err)
	}
	fmt.Println("✅ Plans initialized")

	// Sync with Stripe
	fmt.Println("🔄 Syncing products and prices with Stripe...")
	if err := stripeService.SyncProductsAndPrices(); err != nil {
		log.Fatalf("Failed to sync with Stripe: %v", err)
	}
	fmt.Println("✅ Stripe products and prices synced")

	// Display setup information
	fmt.Println("\n🎉 Stripe integration setup complete!")
	fmt.Println("\n📊 Available plans:")

	plans, err := subscriptionService.GetAllPlans()
	if err != nil {
		log.Fatalf("Failed to get plans: %v", err)
	}

	for _, plan := range plans {
		price := "$0.00"
		if plan.Price > 0 {
			price = fmt.Sprintf("$%.2f", float64(plan.Price)/100)
		}
		fmt.Printf("  • %s (%s) - %s/%s\n", plan.Name, plan.PlanType, price, plan.BillingInterval)
		if plan.StripeProductID != "" {
			fmt.Printf("    Stripe Product ID: %s\n", plan.StripeProductID)
		}
		if plan.StripePriceID != "" {
			fmt.Printf("    Stripe Price ID: %s\n", plan.StripePriceID)
		}
	}

	fmt.Println("\n🛠️  Next steps:")
	fmt.Println("1. Set up webhooks in Stripe Dashboard:")
	fmt.Println("   URL: http://your-domain.com/api/v1/stripe/webhook")
	fmt.Println("   Events: checkout.session.completed, customer.subscription.updated, customer.subscription.deleted")
	fmt.Println("2. Update STRIPE_WEBHOOK_SECRET with the webhook signing secret")
	fmt.Println("3. Test the integration with the frontend")
	fmt.Println("\n✨ Your analytics platform is ready for payments!")
}
