package api

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"

	"ghostscript-analytics/internal/config"
	"ghostscript-analytics/internal/models"
	"ghostscript-analytics/internal/services"

	paddle "github.com/PaddleHQ/paddle-go-sdk/v4"
	"github.com/gin-gonic/gin"
)

type BillingHandlers struct {
	subscriptionService     *services.SubscriptionService
	paddleService           *services.PaddleService
	usageEnforcementService *services.UsageEnforcementService
	cfg                     *config.Config
}

func NewBillingHandlers(cfg *config.Config) *BillingHandlers {
	return &BillingHandlers{
		subscriptionService:     services.NewSubscriptionService(),
		paddleService:           services.NewPaddleService(cfg),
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

	session, err := h.paddleService.CreateCheckoutSession(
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
		"checkout_url": session.Checkout.URL,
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

	session, err := h.paddleService.CreateBillingPortalSession(userID.(uint), req.ReturnURL)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"billing_portal_url": session.URLs.General.Overview,
	})
}

// GET /api/v1/checkout/success?transaction_id=xxx
func (h *BillingHandlers) HandleCheckoutSuccess(c *gin.Context) {
	transactionID := c.Query("transaction_id")
	if transactionID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Missing transaction_id"})
		return
	}

	err := h.paddleService.ProcessSuccessfulCheckout(transactionID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process checkout"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Checkout processed successfully",
	})
}

// GET /api/v1/paddle/config
func (h *BillingHandlers) GetPaddleConfig(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"publishable_key": h.cfg.Paddle.PublishableKey,
	})
}

// POST /api/v1/paddle/webhook
func (h *BillingHandlers) HandlePaddleWebhook(c *gin.Context) {
	payload, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to read request body"})
		return
	}

	// Verify webhook signature
	// Parse Paddle webhook event
	var event paddle.GenericEvent
	if err := json.Unmarshal(payload, &event); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid webhook payload"})
		return
	}

	// Verify webhook signature using Paddle SDK
	verifier := paddle.NewWebhookVerifier(h.cfg.Paddle.WebhookSecret)
	ok, err := verifier.Verify(c.Request)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to verify webhook signature"})
		return
	}
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid webhook signature"})
		return
	}

	// Handle the event
	if err := h.paddleService.HandleWebhookEvent(&event); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process webhook"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"received": true})
}

// POST /api/v1/paddle/sync (Admin endpoint)
func (h *BillingHandlers) SyncPaddleProductsAndPrices(c *gin.Context) {
	err := h.paddleService.SyncProductsAndPrices()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to sync Paddle products"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Paddle products and prices synced successfully",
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
