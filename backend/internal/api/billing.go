package api

import (
	"io"
	"net/http"
	"strconv"

	"ghostscript-analytics/internal/config"
	"ghostscript-analytics/internal/models"
	"ghostscript-analytics/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/stripe/stripe-go/v81/webhook"
)

type BillingHandlers struct {
	subscriptionService     *services.SubscriptionService
	stripeService           *services.StripeService
	usageEnforcementService *services.UsageEnforcementService
	cfg                     *config.Config
}

func NewBillingHandlers(cfg *config.Config) *BillingHandlers {
	return &BillingHandlers{
		subscriptionService:     services.NewSubscriptionService(),
		stripeService:           services.NewStripeService(cfg),
		usageEnforcementService: services.NewUsageEnforcementService(),
		cfg:                     cfg,
	}
}

// GET /api/v1/plans
func (h *BillingHandlers) GetPlans(c *gin.Context) {
	plans, err := h.subscriptionService.GetAllPlans()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get plans"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"plans": plans,
		"count": len(plans),
	})
}

// GET /api/v1/subscription
func (h *BillingHandlers) GetSubscription(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found"})
		return
	}

	subscription, err := h.subscriptionService.GetUserSubscription(userID.(uint))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get subscription"})
		return
	}

	if subscription == nil {
		c.JSON(http.StatusOK, gin.H{
			"subscription": nil,
			"message":      "No active subscription found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"subscription": subscription,
	})
}

// POST /api/v1/subscription
type CreateSubscriptionRequest struct {
	PlanType string `json:"plan_type" binding:"required"`
}

func (h *BillingHandlers) CreateSubscription(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found"})
		return
	}

	var req CreateSubscriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request data"})
		return
	}

	// Validate plan type
	if req.PlanType != models.PlanTypeFree && req.PlanType != models.PlanTypePro && req.PlanType != models.PlanTypeEnterprise {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid plan type"})
		return
	}

	subscription, err := h.subscriptionService.CreateSubscription(userID.(uint), req.PlanType)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"subscription": subscription,
		"message":      "Subscription created successfully",
	})
}

// PUT /api/v1/subscription/upgrade
type UpgradeSubscriptionRequest struct {
	PlanType string `json:"plan_type" binding:"required"`
}

func (h *BillingHandlers) UpgradeSubscription(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found"})
		return
	}

	var req UpgradeSubscriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request data"})
		return
	}

	// Validate plan type
	if req.PlanType != models.PlanTypeFree && req.PlanType != models.PlanTypePro && req.PlanType != models.PlanTypeEnterprise {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid plan type"})
		return
	}

	subscription, err := h.subscriptionService.UpgradeSubscription(userID.(uint), req.PlanType)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"subscription": subscription,
		"message":      "Subscription upgraded successfully",
	})
}

// DELETE /api/v1/subscription
func (h *BillingHandlers) CancelSubscription(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found"})
		return
	}

	err := h.subscriptionService.CancelSubscription(userID.(uint))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Subscription canceled successfully",
	})
}

// GET /api/v1/subscription/usage
func (h *BillingHandlers) GetUsageLimits(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found"})
		return
	}

	limits, err := h.subscriptionService.CheckUsageLimits(userID.(uint))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to check usage limits"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"usage_limits": limits,
	})
}

// GET /api/v1/subscription/usage/history
func (h *BillingHandlers) GetUsageHistory(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found"})
		return
	}

	monthsParam := c.DefaultQuery("months", "12")
	months, err := strconv.Atoi(monthsParam)
	if err != nil || months < 1 || months > 24 {
		months = 12 // Default to 12 months
	}

	history, err := h.subscriptionService.GetUsageHistory(userID.(uint), months)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get usage history"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"usage_history": history,
		"count":         len(history),
	})
}

// GET /api/v1/subscription/billing
func (h *BillingHandlers) GetBillingInfo(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found"})
		return
	}

	subscription, err := h.subscriptionService.GetUserSubscription(userID.(uint))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get subscription"})
		return
	}

	if subscription == nil {
		c.JSON(http.StatusOK, gin.H{
			"subscription":      nil,
			"next_billing_date": nil,
			"amount":            0,
			"currency":          "USD",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"subscription":      subscription,
		"next_billing_date": subscription.CurrentPeriodEnd,
		"amount":            subscription.Plan.Price,
		"currency":          subscription.Plan.Currency,
	})
}

// POST /api/v1/plans/initialize (Admin endpoint)
func (h *BillingHandlers) InitializePlans(c *gin.Context) {
	// This could be protected by admin middleware
	err := h.subscriptionService.InitializeDefaultPlans()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to initialize plans"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Plans initialized successfully",
	})
}

// POST /api/v1/checkout/session
type CreateCheckoutSessionRequest struct {
	PlanType   string `json:"plan_type" binding:"required"`
	SuccessURL string `json:"success_url" binding:"required"`
	CancelURL  string `json:"cancel_url" binding:"required"`
}

func (h *BillingHandlers) CreateCheckoutSession(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found"})
		return
	}

	var req CreateCheckoutSessionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request data"})
		return
	}

	// Validate plan type
	if req.PlanType != models.PlanTypePro && req.PlanType != models.PlanTypeEnterprise {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid plan type for checkout"})
		return
	}

	session, err := h.stripeService.CreateCheckoutSession(
		userID.(uint),
		req.PlanType,
		req.SuccessURL,
		req.CancelURL,
	)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"checkout_url": session.URL,
		"session_id":   session.ID,
	})
}

// POST /api/v1/billing/portal
type CreateBillingPortalRequest struct {
	ReturnURL string `json:"return_url" binding:"required"`
}

func (h *BillingHandlers) CreateBillingPortalSession(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found"})
		return
	}

	var req CreateBillingPortalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request data"})
		return
	}

	session, err := h.stripeService.CreateBillingPortalSession(userID.(uint), req.ReturnURL)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"billing_portal_url": session.URL,
	})
}

// GET /api/v1/checkout/success?session_id=xxx
func (h *BillingHandlers) HandleCheckoutSuccess(c *gin.Context) {
	sessionID := c.Query("session_id")
	if sessionID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Missing session_id"})
		return
	}

	err := h.stripeService.ProcessSuccessfulCheckout(sessionID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process checkout"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Checkout processed successfully",
	})
}

// GET /api/v1/stripe/config
func (h *BillingHandlers) GetStripeConfig(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"publishable_key": h.cfg.Stripe.PublishableKey,
	})
}

// POST /api/v1/stripe/webhook
func (h *BillingHandlers) HandleStripeWebhook(c *gin.Context) {
	payload, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to read request body"})
		return
	}

	// Verify webhook signature
	event, err := webhook.ConstructEvent(payload, c.GetHeader("Stripe-Signature"), h.cfg.Stripe.WebhookSecret)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid webhook signature"})
		return
	}

	// Handle the event
	if err := h.stripeService.HandleWebhookEvent(event); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process webhook"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"received": true})
}

// POST /api/v1/stripe/sync (Admin endpoint)
func (h *BillingHandlers) SyncStripeProductsAndPrices(c *gin.Context) {
	err := h.stripeService.SyncProductsAndPrices()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to sync Stripe products"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Stripe products and prices synced successfully",
	})
}

// GET /api/v1/subscription/usage/status
func (h *BillingHandlers) GetUsageStatus(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found"})
		return
	}

	status, err := h.usageEnforcementService.GetUsageStatus(userID.(uint))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get usage status"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"usage_status": status,
	})
}
