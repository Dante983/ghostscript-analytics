package services

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"

	"ghostscript-analytics/internal/config"
	"ghostscript-analytics/internal/database"
	"ghostscript-analytics/internal/models"

	"github.com/stripe/stripe-go/v81"
	billingportalsession "github.com/stripe/stripe-go/v81/billingportal/session"
	checkoutsession "github.com/stripe/stripe-go/v81/checkout/session"
	"github.com/stripe/stripe-go/v81/customer"
	"github.com/stripe/stripe-go/v81/price"
	"github.com/stripe/stripe-go/v81/product"
	"github.com/stripe/stripe-go/v81/subscription"
	"gorm.io/gorm"
)

type StripeService struct {
	cfg                 *config.Config
	db                  *gorm.DB
	subscriptionService *SubscriptionService
}

func NewStripeService(cfg *config.Config) *StripeService {
	// Initialize Stripe
	stripe.Key = cfg.Stripe.SecretKey

	return &StripeService{
		cfg:                 cfg,
		db:                  database.GetDB(),
		subscriptionService: NewSubscriptionService(),
	}
}

// Create Stripe customer for user
func (s *StripeService) CreateCustomer(user *models.User) (*stripe.Customer, error) {
	params := &stripe.CustomerParams{
		Email: stripe.String(user.Email),
		Name:  stripe.String(fmt.Sprintf("%s %s", user.FirstName, user.LastName)),
		Metadata: map[string]string{
			"user_id": fmt.Sprintf("%d", user.ID),
		},
	}

	return customer.New(params)
}

// Create checkout session for subscription
func (s *StripeService) CreateCheckoutSession(userID uint, planType string, successURL, cancelURL string) (*stripe.CheckoutSession, error) {
	// Get the plan
	plan, err := s.subscriptionService.GetPlanByType(planType)
	if err != nil {
		return nil, err
	}

	// Get user
	var user models.User
	if err := s.db.First(&user, userID).Error; err != nil {
		return nil, fmt.Errorf("user not found: %v", err)
	}

	// Get or create Stripe customer
	var stripeCustomerID string
	if subscription, _ := s.subscriptionService.GetUserSubscription(userID); subscription != nil && subscription.StripeCustomerID != "" {
		stripeCustomerID = subscription.StripeCustomerID
	} else {
		stripeCustomer, err := s.CreateCustomer(&user)
		if err != nil {
			return nil, fmt.Errorf("failed to create Stripe customer: %v", err)
		}
		stripeCustomerID = stripeCustomer.ID
	}

	// Validate plan type and get Stripe Price ID
	if planType == models.PlanTypeFree {
		return nil, errors.New("free plan does not require checkout")
	}

	stripePriceID := plan.StripePriceID
	if stripePriceID == "" {
		return nil, fmt.Errorf("stripe price ID not configured for plan: %s", planType)
	}

	// Create checkout session
	params := &stripe.CheckoutSessionParams{
		Customer:   stripe.String(stripeCustomerID),
		SuccessURL: stripe.String(successURL),
		CancelURL:  stripe.String(cancelURL),
		Mode:       stripe.String(string(stripe.CheckoutSessionModeSubscription)),
		LineItems: []*stripe.CheckoutSessionLineItemParams{
			{
				Price:    stripe.String(stripePriceID),
				Quantity: stripe.Int64(1),
			},
		},
		Metadata: map[string]string{
			"user_id":   fmt.Sprintf("%d", userID),
			"plan_type": planType,
		},
		AllowPromotionCodes: stripe.Bool(true),
	}

	return checkoutsession.New(params)
}

// Create billing portal session
func (s *StripeService) CreateBillingPortalSession(userID uint, returnURL string) (*stripe.BillingPortalSession, error) {
	// Get user subscription
	subscription, err := s.subscriptionService.GetUserSubscription(userID)
	if err != nil {
		return nil, err
	}
	if subscription == nil || subscription.StripeCustomerID == "" {
		return nil, errors.New("no Stripe customer found")
	}

	params := &stripe.BillingPortalSessionParams{
		Customer:  stripe.String(subscription.StripeCustomerID),
		ReturnURL: stripe.String(returnURL),
	}

	return billingportalsession.New(params)
}

// Process successful checkout
func (s *StripeService) ProcessSuccessfulCheckout(sessionID string) error {
	// Retrieve the checkout session
	checkoutSession, err := checkoutsession.Get(sessionID, nil)
	if err != nil {
		return fmt.Errorf("failed to retrieve checkout session: %v", err)
	}

	userID := checkoutSession.Metadata["user_id"]
	planType := checkoutSession.Metadata["plan_type"]

	if userID == "" || planType == "" {
		return errors.New("missing user_id or plan_type in session metadata")
	}

	// Convert userID to uint
	var uid uint
	if _, err := fmt.Sscanf(userID, "%d", &uid); err != nil {
		return fmt.Errorf("invalid user_id: %v", err)
	}

	// Get the subscription
	stripeSubscription, err := subscription.Get(checkoutSession.Subscription.ID, nil)
	if err != nil {
		return fmt.Errorf("failed to get Stripe subscription: %v", err)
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

	// Update with Stripe information
	updates := map[string]interface{}{
		"stripe_customer_id":     checkoutSession.Customer.ID,
		"stripe_subscription_id": stripeSubscription.ID,
		"status":                 models.SubscriptionStatusActive,
	}

	if err := s.db.Model(dbSubscription).Updates(updates).Error; err != nil {
		return fmt.Errorf("failed to update subscription: %v", err)
	}

	log.Printf("Successfully processed checkout for user %s, plan %s", userID, planType)
	return nil
}

// Handle Stripe webhook events
func (s *StripeService) HandleWebhookEvent(event stripe.Event) error {
	switch event.Type {
	case "checkout.session.completed":
		return s.handleCheckoutSessionCompleted(event)
	case "customer.subscription.updated":
		return s.handleSubscriptionUpdated(event)
	case "customer.subscription.deleted":
		return s.handleSubscriptionDeleted(event)
	case "invoice.payment_succeeded":
		return s.handlePaymentSucceeded(event)
	case "invoice.payment_failed":
		return s.handlePaymentFailed(event)
	default:
		log.Printf("Unhandled webhook event type: %s", event.Type)
		return nil
	}
}

func (s *StripeService) handleCheckoutSessionCompleted(event stripe.Event) error {
	var session stripe.CheckoutSession
	if err := json.Unmarshal(event.Data.Raw, &session); err != nil {
		return fmt.Errorf("failed to parse checkout session: %v", err)
	}

	return s.ProcessSuccessfulCheckout(session.ID)
}

func (s *StripeService) handleSubscriptionUpdated(event stripe.Event) error {
	var subscription stripe.Subscription
	if err := json.Unmarshal(event.Data.Raw, &subscription); err != nil {
		return fmt.Errorf("failed to parse subscription: %v", err)
	}

	// Find subscription in our database
	var dbSubscription models.Subscription
	if err := s.db.Where("stripe_subscription_id = ?", subscription.ID).First(&dbSubscription).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			log.Printf("Subscription not found in database: %s", subscription.ID)
			return nil
		}
		return err
	}

	// Update status based on Stripe status
	var status string
	switch subscription.Status {
	case stripe.SubscriptionStatusActive:
		status = models.SubscriptionStatusActive
	case stripe.SubscriptionStatusCanceled:
		status = models.SubscriptionStatusCanceled
	case stripe.SubscriptionStatusPastDue:
		status = models.SubscriptionStatusPastDue
	case stripe.SubscriptionStatusUnpaid:
		status = models.SubscriptionStatusUnpaid
	default:
		status = string(subscription.Status)
	}

	return s.db.Model(&dbSubscription).Update("status", status).Error
}

func (s *StripeService) handleSubscriptionDeleted(event stripe.Event) error {
	var subscription stripe.Subscription
	if err := json.Unmarshal(event.Data.Raw, &subscription); err != nil {
		return fmt.Errorf("failed to parse subscription: %v", err)
	}

	// Find and cancel subscription in our database
	var dbSubscription models.Subscription
	if err := s.db.Where("stripe_subscription_id = ?", subscription.ID).First(&dbSubscription).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			log.Printf("Subscription not found in database: %s", subscription.ID)
			return nil
		}
		return err
	}

	return s.db.Model(&dbSubscription).Update("status", models.SubscriptionStatusCanceled).Error
}

func (s *StripeService) handlePaymentSucceeded(event stripe.Event) error {
	var invoice stripe.Invoice
	if err := json.Unmarshal(event.Data.Raw, &invoice); err != nil {
		return fmt.Errorf("failed to parse invoice: %v", err)
	}

	// Find subscription
	var dbSubscription models.Subscription
	if err := s.db.Where("stripe_subscription_id = ?", invoice.Subscription.ID).First(&dbSubscription).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			log.Printf("Subscription not found for invoice: %s", invoice.ID)
			return nil
		}
		return err
	}

	// Create payment record
	payment := &models.Payment{
		SubscriptionID:        dbSubscription.ID,
		UserID:                dbSubscription.UserID,
		Amount:                invoice.AmountPaid,
		Currency:              string(invoice.Currency),
		Status:                models.PaymentStatusSucceeded,
		PaymentMethod:         "stripe",
		Description:           fmt.Sprintf("Subscription payment for period %d", invoice.Lines.Data[0].Period.Start),
		StripePaymentIntentID: invoice.PaymentIntent.ID,
	}

	return s.db.Create(payment).Error
}

func (s *StripeService) handlePaymentFailed(event stripe.Event) error {
	var invoice stripe.Invoice
	if err := json.Unmarshal(event.Data.Raw, &invoice); err != nil {
		return fmt.Errorf("failed to parse invoice: %v", err)
	}

	// Find subscription and update status
	var dbSubscription models.Subscription
	if err := s.db.Where("stripe_subscription_id = ?", invoice.Subscription.ID).First(&dbSubscription).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			log.Printf("Subscription not found for failed invoice: %s", invoice.ID)
			return nil
		}
		return err
	}

	// Update subscription status
	return s.db.Model(&dbSubscription).Update("status", models.SubscriptionStatusPastDue).Error
}

// Sync Stripe products and prices with our database
func (s *StripeService) SyncProductsAndPrices() error {
	// Get all plans from database
	plans, err := s.subscriptionService.GetAllPlans()
	if err != nil {
		return err
	}

	for _, currentPlan := range plans {
		if currentPlan.PlanType == models.PlanTypeFree {
			continue // Skip free plan
		}

		// Create or update Stripe product
		if currentPlan.StripeProductID == "" {
			stripeProduct, err := s.createStripeProduct(&currentPlan)
			if err != nil {
				log.Printf("Failed to create Stripe product for plan %s: %v", currentPlan.Name, err)
				continue
			}
			currentPlan.StripeProductID = stripeProduct.ID
		}

		// Create or update Stripe price
		if currentPlan.StripePriceID == "" {
			stripePrice, err := s.createStripePrice(&currentPlan)
			if err != nil {
				log.Printf("Failed to create Stripe price for plan %s: %v", currentPlan.Name, err)
				continue
			}
			currentPlan.StripePriceID = stripePrice.ID
		}

		// Update plan in database
		s.db.Save(&currentPlan)
	}

	return nil
}

func (s *StripeService) createStripeProduct(plan *models.Plan) (*stripe.Product, error) {
	params := &stripe.ProductParams{
		Name:        stripe.String(plan.Name),
		Description: stripe.String(plan.Description),
		Metadata: map[string]string{
			"plan_id":   fmt.Sprintf("%d", plan.ID),
			"plan_type": plan.PlanType,
		},
	}

	return product.New(params)
}

func (s *StripeService) createStripePrice(plan *models.Plan) (*stripe.Price, error) {
	var recurringInterval stripe.PriceRecurringInterval
	switch plan.BillingInterval {
	case "monthly":
		recurringInterval = stripe.PriceRecurringIntervalMonth
	case "yearly":
		recurringInterval = stripe.PriceRecurringIntervalYear
	default:
		recurringInterval = stripe.PriceRecurringIntervalMonth
	}

	params := &stripe.PriceParams{
		Product:    stripe.String(plan.StripeProductID),
		UnitAmount: stripe.Int64(plan.Price),
		Currency:   stripe.String(plan.Currency),
		Recurring: &stripe.PriceRecurringParams{
			Interval: stripe.String(string(recurringInterval)),
		},
		Metadata: map[string]string{
			"plan_id":   fmt.Sprintf("%d", plan.ID),
			"plan_type": plan.PlanType,
		},
	}

	return price.New(params)
}
