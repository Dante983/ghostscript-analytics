package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"clickalytic-analytics/internal/config"
	"clickalytic-analytics/internal/database"
	"clickalytic-analytics/internal/models"

	paddle "github.com/PaddleHQ/paddle-go-sdk/v4"
	"gorm.io/gorm"
)

type PaddleService struct {
	cfg                 *config.Config
	db                  *gorm.DB
	subscriptionService *SubscriptionService
	client              *paddle.SDK
}

func NewPaddleService(cfg *config.Config) *PaddleService {
	// Determine Paddle base URL based on environment
	var baseURL string
	if cfg.Paddle.Environment == "production" {
		baseURL = paddle.ProductionBaseURL
	} else {
		baseURL = paddle.SandboxBaseURL
	}

	// Initialize Paddle client
	client, err := paddle.New(
		cfg.Paddle.SecretKey,
		paddle.WithBaseURL(baseURL),
	)
	if err != nil {
		log.Printf("Warning: Failed to initialize Paddle client: %v", err)
		// Return service without client for now
		return &PaddleService{
			cfg:                 cfg,
			db:                  database.GetDB(),
			subscriptionService: NewSubscriptionService(),
			client:              nil,
		}
	}

	return &PaddleService{
		cfg:                 cfg,
		db:                  database.GetDB(),
		subscriptionService: NewSubscriptionService(),
		client:              client,
	}
}

// Create Paddle customer for user
func (s *PaddleService) CreateCustomer(user *models.User) (*paddle.Customer, error) {
	if s.client == nil {
		return nil, errors.New("paddle client not initialized")
	}

	ctx := context.Background()
	name := fmt.Sprintf("%s %s", user.FirstName, user.LastName)
	customer, err := s.client.CreateCustomer(ctx, &paddle.CreateCustomerRequest{
		Email: user.Email,
		Name:  &name,
		CustomData: map[string]any{
			"user_id": fmt.Sprintf("%d", user.ID),
		},
	})
	if err != nil {
		// Log the error for debugging
		log.Printf("Paddle customer creation error: %v", err)

		// Check if the error is "customer already exists"
		if strings.Contains(err.Error(), "customer_already_exists") || strings.Contains(err.Error(), "customer email conflicts") {
			log.Printf("Detected customer already exists error, looking up existing customer by email")

			// Try to get the existing customer by email
			existingCustomer, lookupErr := s.getCustomerByEmail(user.Email)
			if lookupErr != nil {
				log.Printf("Failed to lookup existing customer: %v", lookupErr)
				return nil, fmt.Errorf("failed to create Paddle customer and lookup existing customer failed: %v (lookup error: %v)", err, lookupErr)
			}

			if existingCustomer != nil {
				log.Printf("Found existing customer with ID: %s", existingCustomer.ID)
				return existingCustomer, nil
			}

			// If we can't find the customer by email, try to extract ID from error message as fallback
			log.Printf("Customer not found by email, attempting to extract ID from error message")
			if strings.Contains(err.Error(), "customer of id") {
				parts := strings.Split(err.Error(), "customer of id ")
				if len(parts) > 1 {
					customerID := strings.TrimSpace(parts[1])
					log.Printf("Extracted customer ID: %s", customerID)
					// Return a customer object with the existing ID
					name := fmt.Sprintf("%s %s", user.FirstName, user.LastName)
					return &paddle.Customer{
						ID:    customerID,
						Email: user.Email,
						Name:  &name,
					}, nil
				}
			}

			return nil, fmt.Errorf("failed to create Paddle customer and could not retrieve existing customer: %v", err)
		}
		return nil, fmt.Errorf("failed to create Paddle customer: %v", err)
	}

	return customer, nil
}

// Get existing Paddle customer by email
func (s *PaddleService) getCustomerByEmail(email string) (*paddle.Customer, error) {
	if s.client == nil {
		return nil, errors.New("paddle client not initialized")
	}

	ctx := context.Background()

	// List customers with the specific email
	customers, err := s.client.ListCustomers(ctx, &paddle.ListCustomersRequest{
		Email: []string{email},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list customers: %v", err)
	}

	// Get the first customer from the collection
	firstResult := customers.Next(ctx)
	if !firstResult.Ok() {
		if err := firstResult.Err(); err != nil {
			return nil, fmt.Errorf("failed to get customer from collection: %v", err)
		}
		return nil, nil // No customer found with this email
	}

	// Return the first customer found (should be only one due to email uniqueness)
	return firstResult.Value(), nil
}

// Create checkout session for subscription
func (s *PaddleService) CreateCheckoutSession(userID uint, planType string, successURL, cancelURL string) (*paddle.Transaction, error) {
	log.Printf("=== CreateCheckoutSession called: userID=%d, planType=%s ===", userID, planType)

	if s.client == nil {
		return nil, errors.New("paddle client not initialized")
	}

	// Get the plan
	plan, err := s.subscriptionService.GetPlanByType(planType)
	if err != nil {
		log.Printf("Error getting plan %s: %v", planType, err)
		return nil, err
	}
	log.Printf("Retrieved plan %s: ID=%d, PaddlePriceID='%s', PaddleProductID='%s'", planType, plan.ID, plan.PaddlePriceID, plan.PaddleProductID)

	// Get user
	var user models.User
	if err := s.db.First(&user, userID).Error; err != nil {
		return nil, fmt.Errorf("user not found: %v", err)
	}

	// Get or create Paddle customer
	var paddleCustomerID string

	// First check if user already has a Paddle customer ID
	if user.PaddleCustomerID != "" {
		paddleCustomerID = user.PaddleCustomerID
	} else if subscription, _ := s.subscriptionService.GetUserSubscription(userID); subscription != nil && subscription.PaddleCustomerID != "" {
		paddleCustomerID = subscription.PaddleCustomerID
		// Update user record with the customer ID
		s.db.Model(&user).Update("paddle_customer_id", paddleCustomerID)
	} else {
		// Check if user already has a Paddle customer by email
		existingCustomer, err := s.getCustomerByEmail(user.Email)
		if err == nil && existingCustomer != nil {
			paddleCustomerID = existingCustomer.ID
			// Update user and subscription with the existing customer ID
			s.db.Model(&user).Update("paddle_customer_id", paddleCustomerID)
			if subscription != nil {
				s.db.Model(subscription).Update("paddle_customer_id", paddleCustomerID)
			}
		} else {
			// Create new customer only if one doesn't exist
			paddleCustomer, err := s.CreateCustomer(&user)
			if err != nil {
				return nil, fmt.Errorf("failed to create Paddle customer: %v", err)
			}
			paddleCustomerID = paddleCustomer.ID
			// Store the customer ID in the user record
			s.db.Model(&user).Update("paddle_customer_id", paddleCustomerID)
		}
	}

	// Validate plan type and get Paddle Price ID
	if planType == models.PlanTypeFree {
		return nil, errors.New("free plan does not require checkout")
	}

	paddlePriceID := plan.PaddlePriceID
	log.Printf("Plan %s - Paddle Price ID: '%s', Product ID: '%s'", planType, paddlePriceID, plan.PaddleProductID)

	if paddlePriceID == "" {
		return nil, fmt.Errorf("paddle price ID not configured for plan: %s", planType)
	}

	// Create transaction with checkout
	ctx := context.Background()

	collectionMode := paddle.CollectionModeAutomatic

	transaction, err := s.client.CreateTransaction(ctx, &paddle.CreateTransactionRequest{
		CustomerID: &paddleCustomerID,
		Items: []paddle.CreateTransactionItems{
			*paddle.NewCreateTransactionItemsTransactionItemFromCatalog(&paddle.TransactionItemFromCatalog{
				PriceID:  paddlePriceID,
				Quantity: 1,
			}),
		},
		CustomData: map[string]any{
			"user_id":     fmt.Sprintf("%d", userID),
			"plan_type":   planType,
			"success_url": successURL,
			"cancel_url":  cancelURL,
		},
		CollectionMode: &collectionMode,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create transaction: %v", err)
	}

	// Log what Paddle returned
	checkoutURL := "nil"
	if transaction.Checkout != nil && transaction.Checkout.URL != nil {
		checkoutURL = *transaction.Checkout.URL
	}
	log.Printf("Paddle transaction created - ID: %s, Checkout URL: %s", transaction.ID, checkoutURL)

	// Ensure the checkout URL is present
	if transaction.Checkout == nil || (transaction.Checkout.URL != nil && *transaction.Checkout.URL == "") {
		return nil, fmt.Errorf("checkout URL not generated by Paddle")
	}

	return transaction, nil
}

// Helper function to convert billing interval to Paddle interval
func getPaddleInterval(billingInterval string) paddle.Interval {
	switch billingInterval {
	case "monthly":
		return paddle.IntervalMonth
	case "yearly":
		return paddle.IntervalYear
	default:
		return paddle.IntervalMonth
	}
}

// Create billing portal session
func (s *PaddleService) CreateBillingPortalSession(userID uint, returnURL string) (*paddle.CustomerPortalSession, error) {
	if s.client == nil {
		return nil, errors.New("paddle client not initialized")
	}

	// Get user subscription
	subscription, err := s.subscriptionService.GetUserSubscription(userID)
	if err != nil {
		return nil, err
	}
	if subscription == nil || subscription.PaddleCustomerID == "" {
		return nil, errors.New("no Paddle customer found")
	}

	ctx := context.Background()
	session, err := s.client.CreateCustomerPortalSession(ctx, &paddle.CreateCustomerPortalSessionRequest{
		CustomerID: subscription.PaddleCustomerID,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create customer portal session: %v", err)
	}

	return session, nil
}

// Process successful checkout
func (s *PaddleService) ProcessSuccessfulCheckout(transactionID string) error {
	if s.client == nil {
		return errors.New("paddle client not initialized")
	}

	ctx := context.Background()

	// Retrieve the transaction
	transaction, err := s.client.GetTransaction(ctx, &paddle.GetTransactionRequest{
		TransactionID: transactionID,
	})
	if err != nil {
		return fmt.Errorf("failed to retrieve transaction: %v", err)
	}

	userID := ""
	planType := ""

	// Extract custom data
	if transaction.CustomData != nil {
		if uid, ok := transaction.CustomData["user_id"].(string); ok {
			userID = uid
		}
		if pt, ok := transaction.CustomData["plan_type"].(string); ok {
			planType = pt
		}
	}

	if userID == "" || planType == "" {
		return errors.New("missing user_id or plan_type in transaction metadata")
	}

	// Convert userID to uint
	var uid uint
	if _, err := fmt.Sscanf(userID, "%d", &uid); err != nil {
		return fmt.Errorf("invalid user_id: %v", err)
	}

	// Get the plan for the purchased plan type
	plan, err := s.subscriptionService.GetPlanByType(planType)
	if err != nil {
		return fmt.Errorf("failed to get plan %s: %v", planType, err)
	}

	// Update or create subscription in our database
	dbSubscription, err := s.subscriptionService.GetUserSubscription(uid)
	if err != nil {
		return err
	}

	if dbSubscription == nil {
		// Create new subscription
		dbSubscription, err = s.subscriptionService.CreateSubscription(uid, planType)
		if err != nil {
			return err
		}
	}

	// Update with Paddle information AND correct plan
	updates := map[string]interface{}{
		"paddle_customer_id":     transaction.CustomerID,
		"paddle_subscription_id": transaction.ID, // Use transaction ID as subscription ID for now
		"plan_id":                plan.ID,        // Update to the correct plan
		"status":                 models.SubscriptionStatusActive,
	}

	if err := s.db.Model(dbSubscription).Updates(updates).Error; err != nil {
		return fmt.Errorf("failed to update subscription: %v", err)
	}

	// Also update the user's plan type
	if err := s.db.Model(&models.User{}).Where("id = ?", uid).Update("plan_type", planType).Error; err != nil {
		return fmt.Errorf("failed to update user plan type: %v", err)
	}

	log.Printf("Successfully processed checkout for user %s, plan %s (plan_id: %d)", userID, planType, plan.ID)
	return nil
}

// Handle Paddle webhook events
func (s *PaddleService) HandleWebhookEvent(event *paddle.GenericEvent) error {
	if s.client == nil {
		return errors.New("paddle client not initialized")
	}

	switch event.EventType {
	case "subscription.created":
		return s.handleSubscriptionCreated(event)
	case "subscription.updated":
		return s.handleSubscriptionUpdated(event)
	case "subscription.cancelled":
		return s.handleSubscriptionCancelled(event)
	case "transaction.completed":
		return s.handleTransactionCompleted(event)
	case "transaction.failed":
		return s.handleTransactionFailed(event)
	default:
		log.Printf("Unhandled webhook event type: %s", event.EventType)
		return nil
	}
}

func (s *PaddleService) handleSubscriptionCreated(event *paddle.GenericEvent) error {
	var subscription paddle.Subscription
	if data, ok := event.Data.([]byte); ok {
		if err := json.Unmarshal(data, &subscription); err != nil {
			return fmt.Errorf("failed to parse subscription: %v", err)
		}
	} else {
		return fmt.Errorf("invalid event data type")
	}

	// Find subscription in our database and update status
	var dbSubscription models.Subscription
	if err := s.db.Where("paddle_subscription_id = ?", subscription.ID).First(&dbSubscription).Error; err != nil {
		log.Printf("Subscription not found in database: %s", subscription.ID)
		return nil
	}

	return s.db.Model(&dbSubscription).Update("status", models.SubscriptionStatusActive).Error
}

func (s *PaddleService) handleSubscriptionUpdated(event *paddle.GenericEvent) error {
	var subscription paddle.Subscription
	if data, ok := event.Data.([]byte); ok {
		if err := json.Unmarshal(data, &subscription); err != nil {
			return fmt.Errorf("failed to parse subscription: %v", err)
		}
	} else {
		return fmt.Errorf("invalid event data type")
	}

	// Find subscription in our database
	var dbSubscription models.Subscription
	if err := s.db.Where("paddle_subscription_id = ?", subscription.ID).First(&dbSubscription).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			log.Printf("Subscription not found in database: %s", subscription.ID)
			return nil
		}
		return err
	}

	// Update status based on Paddle status
	var status string
	switch subscription.Status {
	case "active":
		status = models.SubscriptionStatusActive
	case "cancelled":
		status = models.SubscriptionStatusCanceled
	case "past_due":
		status = models.SubscriptionStatusPastDue
	case "unpaid":
		status = models.SubscriptionStatusUnpaid
	default:
		status = string(subscription.Status)
	}

	return s.db.Model(&dbSubscription).Update("status", status).Error
}

func (s *PaddleService) handleSubscriptionCancelled(event *paddle.GenericEvent) error {
	var subscription paddle.Subscription
	if data, ok := event.Data.([]byte); ok {
		if err := json.Unmarshal(data, &subscription); err != nil {
			return fmt.Errorf("failed to parse subscription: %v", err)
		}
	} else {
		return fmt.Errorf("invalid event data type")
	}

	// Find and cancel subscription in our database
	var dbSubscription models.Subscription
	if err := s.db.Where("paddle_subscription_id = ?", subscription.ID).First(&dbSubscription).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			log.Printf("Subscription not found in database: %s", subscription.ID)
			return nil
		}
		return err
	}

	// Update subscription to free plan and keep it active
	now := time.Now()

	// First update the plan_id explicitly using raw SQL to ensure it works
	if err := s.db.Exec("UPDATE subscriptions SET plan_id = ? WHERE id = ?", 1, dbSubscription.ID).Error; err != nil {
		return fmt.Errorf("failed to update plan_id: %v", err)
	}

	// Then update other fields using raw SQL to avoid GORM overriding plan_id
	if err := s.db.Exec("UPDATE subscriptions SET status = ?, canceled_at = ?, updated_at = ? WHERE id = ?",
		models.SubscriptionStatusActive, &now, &now, dbSubscription.ID).Error; err != nil {
		return fmt.Errorf("failed to update subscription: %v", err)
	}

	// Update user plan type to free
	if err := s.db.Model(&models.User{}).Where("id = ?", dbSubscription.UserID).Update("plan_type", models.PlanTypeFree).Error; err != nil {
		return fmt.Errorf("failed to update user plan type: %v", err)
	}

	return nil
}

func (s *PaddleService) handleTransactionCompleted(event *paddle.GenericEvent) error {
	var transaction paddle.Transaction
	if data, ok := event.Data.([]byte); ok {
		if err := json.Unmarshal(data, &transaction); err != nil {
			return fmt.Errorf("failed to parse transaction: %v", err)
		}
	} else {
		return fmt.Errorf("invalid event data type")
	}

	// Find subscription
	var dbSubscription models.Subscription
	if err := s.db.Where("paddle_subscription_id = ?", transaction.ID).First(&dbSubscription).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			log.Printf("Subscription not found for transaction: %s", transaction.ID)
			return nil
		}
		return err
	}

	// Create payment record
	payment := &models.Payment{
		SubscriptionID:        dbSubscription.ID,
		UserID:                dbSubscription.UserID,
		Amount:                parseAmount(transaction.Details.Totals.Total),
		Currency:              string(transaction.CurrencyCode),
		Status:                models.PaymentStatusSucceeded,
		PaymentMethod:         "paddle",
		Description:           fmt.Sprintf("Subscription payment for transaction %s", transaction.ID),
		PaddlePaymentIntentID: transaction.ID,
	}

	return s.db.Create(payment).Error
}

func (s *PaddleService) handleTransactionFailed(event *paddle.GenericEvent) error {
	var transaction paddle.Transaction
	if data, ok := event.Data.([]byte); ok {
		if err := json.Unmarshal(data, &transaction); err != nil {
			return fmt.Errorf("failed to parse transaction: %v", err)
		}
	} else {
		return fmt.Errorf("invalid event data type")
	}

	// Find subscription and update status
	var dbSubscription models.Subscription
	if err := s.db.Where("paddle_subscription_id = ?", transaction.ID).First(&dbSubscription).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			log.Printf("Subscription not found for failed transaction: %s", transaction.ID)
			return nil
		}
		return err
	}

	// Update subscription status
	return s.db.Model(&dbSubscription).Update("status", models.SubscriptionStatusPastDue).Error
}

// Sync Paddle products and prices with our database
func (s *PaddleService) SyncProductsAndPrices() error {
	if s.client == nil {
		return errors.New("paddle client not initialized")
	}

	// Get all plans from database
	plans, err := s.subscriptionService.GetAllPlans()
	if err != nil {
		return err
	}

	ctx := context.Background()

	for _, currentPlan := range plans {
		if currentPlan.PlanType == models.PlanTypeFree {
			continue // Skip free plan
		}

		// Create or update Paddle product
		if currentPlan.PaddleProductID == "" {
			paddleProduct, err := s.createPaddleProduct(ctx, &currentPlan)
			if err != nil {
				log.Printf("Failed to create Paddle product for plan %s: %v", currentPlan.Name, err)
				continue
			}
			currentPlan.PaddleProductID = paddleProduct.ID
		}

		// Create or update Paddle price
		if currentPlan.PaddlePriceID == "" {
			paddlePrice, err := s.createPaddlePrice(ctx, &currentPlan)
			if err != nil {
				log.Printf("Failed to create Paddle price for plan %s: %v", currentPlan.Name, err)
				continue
			}
			currentPlan.PaddlePriceID = paddlePrice.ID
		}

		// Update plan in database
		s.db.Save(&currentPlan)
	}

	return nil
}

func (s *PaddleService) createPaddleProduct(ctx context.Context, plan *models.Plan) (*paddle.Product, error) {
	product, err := s.client.CreateProduct(ctx, &paddle.CreateProductRequest{
		Name:        plan.Name,
		Description: &plan.Description,
		TaxCategory: paddle.TaxCategoryStandard,
		CustomData: map[string]any{
			"plan_id":   fmt.Sprintf("%d", plan.ID),
			"plan_type": plan.PlanType,
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create Paddle product: %v", err)
	}

	log.Printf("Created Paddle product: %s", product.ID)
	return product, nil
}

func (s *PaddleService) createPaddlePrice(ctx context.Context, plan *models.Plan) (*paddle.Price, error) {

	price, err := s.client.CreatePrice(ctx, &paddle.CreatePriceRequest{
		ProductID:   plan.PaddleProductID,
		Description: plan.Description,
		UnitPrice: paddle.Money{
			Amount:       fmt.Sprintf("%d", plan.Price),
			CurrencyCode: paddle.CurrencyCode(plan.Currency),
		},
		BillingCycle: &paddle.Duration{
			Frequency: 1,
			Interval:  getPaddleInterval(plan.BillingInterval),
		},
		CustomData: map[string]any{
			"plan_id":   fmt.Sprintf("%d", plan.ID),
			"plan_type": plan.PlanType,
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create Paddle price: %v", err)
	}

	log.Printf("Created Paddle price: %s", price.ID)
	return price, nil
}

// Helper function to parse amount string to int64
func parseAmount(amountStr string) int64 {
	if amountStr == "" {
		return 0
	}
	// Remove any non-numeric characters and parse
	var amount int64
	fmt.Sscanf(amountStr, "%d", &amount)
	return amount
}
