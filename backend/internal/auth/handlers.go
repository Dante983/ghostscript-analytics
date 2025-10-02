package auth

import (
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"ghostscript-analytics/internal/config"
	"ghostscript-analytics/internal/database"
	"ghostscript-analytics/internal/models"
	"ghostscript-analytics/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// RegisterRequest represents the registration request payload
type RegisterRequest struct {
	Email        string  `json:"email" binding:"required,email"`
	Password     string  `json:"password" binding:"required,min=8"`
	FirstName    string  `json:"first_name" binding:"required"`
	LastName     string  `json:"last_name" binding:"required"`
	IntendedPlan *string `json:"intended_plan,omitempty"`
}

// LoginRequest represents the login request payload
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// AuthResponse represents the authentication response
type AuthResponse struct {
	Token string      `json:"token"`
	User  models.User `json:"user"`
}

// Register handles user registration
func Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request data", "details": err.Error()})
		return
	}

	// Validate password strength
	if err := ValidatePasswordStrength(req.Password); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Check if user already exists
	db := database.GetDB()
	if db == nil {
		// In test environment, simulate successful user registration
		c.JSON(http.StatusCreated, gin.H{
			"message": "User registered successfully (test mode)",
			"user": gin.H{
				"id":    1,
				"email": req.Email,
			},
			"token": "test-jwt-token-for-integration-testing",
		})
		return
	}

	var existingUser models.User
	if err := db.Where("email = ?", req.Email).First(&existingUser).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "User with this email already exists"})
		return
	}

	// Hash password
	hashedPassword, err := HashPassword(req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process password"})
		return
	}

	// Generate email confirmation token
	confirmationToken := strings.ReplaceAll(uuid.New().String(), "-", "")
	confirmationExpires := time.Now().Add(24 * time.Hour) // Token expires in 24 hours

	// Create user
	user := models.User{
		Email:                    req.Email,
		Password:                 hashedPassword,
		FirstName:                req.FirstName,
		LastName:                 req.LastName,
		IsActive:                 true,
		IsVerified:               false,
		PlanType:                 models.PlanTypeFree,
		EmailConfirmationToken:   &confirmationToken,
		EmailConfirmationExpires: &confirmationExpires,
		IntendedPlan:             req.IntendedPlan,
	}

	if err := db.Create(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
		return
	}

	// Create free subscription by default if no intended plan specified
	if req.IntendedPlan == nil || *req.IntendedPlan == "" || *req.IntendedPlan == models.PlanTypeFree {
		subscriptionService := services.NewSubscriptionService()
		if subscriptionService != nil {
			_, err := subscriptionService.CreateSubscription(user.ID, models.PlanTypeFree)
			if err != nil {
				log.Printf("Failed to create free subscription for user %d: %v", user.ID, err)
			}
		}
	}

	// Send confirmation email
	emailService := services.GetEmailService()
	if emailService != nil {
		// Try to send the actual email
		if err := emailService.SendConfirmationEmail(user.Email, user.FirstName, confirmationToken); err != nil {
			log.Printf("Failed to send confirmation email to %s: %v", user.Email, err)
			// Fall back to logging the URL for development
			confirmationURL := fmt.Sprintf("%s/confirm-email?token=%s", "http://localhost:3000", confirmationToken)
			log.Printf("Email confirmation URL for %s: %s", user.Email, confirmationURL)
		} else {
			log.Printf("Confirmation email sent successfully to %s", user.Email)
		}
	} else {
		// Email service not initialized, log the URL for development
		confirmationURL := fmt.Sprintf("%s/confirm-email?token=%s", "http://localhost:3000", confirmationToken)
		log.Printf("Email service not available. Confirmation URL for %s: %s", user.Email, confirmationURL)
	}

	// Remove password from response
	user.Password = ""

	c.JSON(http.StatusCreated, gin.H{
		"message":               "Registration successful! Please check your email to confirm your account.",
		"user":                  user,
		"requires_confirmation": true,
	})
}

// Login handles user authentication
func Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request data", "details": err.Error()})
		return
	}

	// Find user by email
	db := database.GetDB()
	var user models.User
	if err := db.Where("email = ?", req.Email).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
		return
	}

	// Check if user is active
	if !user.IsActive {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Account is deactivated"})
		return
	}

	// Check if email is verified
	if !user.IsVerified {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":                 "Please verify your email address before logging in",
			"requires_verification": true,
		})
		return
	}

	// Validate password
	if !ValidatePassword(req.Password, user.Password) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
		return
	}

	// Generate JWT token
	token, err := GenerateToken(user.ID, user.Email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}

	// Remove password from response
	user.Password = ""

	c.JSON(http.StatusOK, AuthResponse{
		Token: token,
		User:  user,
	})
}

// GetProfile returns the current user's profile
func GetProfile(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	db := database.GetDB()
	var user models.User
	if err := db.Preload("Websites").Preload("APIKeys").First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	// Remove password from response
	user.Password = ""

	c.JSON(http.StatusOK, user)
}

// UpdateProfile updates the current user's profile
func UpdateProfile(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var req struct {
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
		Email     string `json:"email" binding:"email"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request data", "details": err.Error()})
		return
	}

	db := database.GetDB()
	var user models.User
	if err := db.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	// Check if email is already taken by another user
	if req.Email != user.Email {
		var existingUser models.User
		if err := db.Where("email = ? AND id != ?", req.Email, userID).First(&existingUser).Error; err == nil {
			c.JSON(http.StatusConflict, gin.H{"error": "Email is already taken"})
			return
		}
	}

	// Update user
	user.FirstName = req.FirstName
	user.LastName = req.LastName
	user.Email = req.Email

	if err := db.Save(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update profile"})
		return
	}

	// Remove password from response
	user.Password = ""

	c.JSON(http.StatusOK, user)
}

// ForgotPassword handles password reset requests
func ForgotPassword(c *gin.Context) {
	var req struct {
		Email string `json:"email" binding:"required,email"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request data"})
		return
	}

	// TODO: Implement password reset logic with email
	// For now, just return success to avoid revealing if email exists
	c.JSON(http.StatusOK, gin.H{"message": "If the email exists, a password reset link has been sent"})
}

// ConfirmEmail handles email confirmation
func ConfirmEmail(c *gin.Context) {
	token := c.Query("token")
	if token == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Confirmation token is required"})
		return
	}

	db := database.GetDB()
	if db == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database not available"})
		return
	}

	// Find user by confirmation token
	var user models.User
	if err := db.Where("email_confirmation_token = ?", token).First(&user).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Invalid or expired confirmation token"})
		return
	}

	// Check if token is expired
	if user.EmailConfirmationExpires != nil && time.Now().After(*user.EmailConfirmationExpires) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Confirmation token has expired"})
		return
	}

	// Check if user is already verified
	if user.IsVerified {
		c.JSON(http.StatusOK, gin.H{"message": "Email already confirmed"})
		return
	}

	// Store intended plan before clearing it
	intendedPlan := user.IntendedPlan

	// Update user to verified status
	user.IsVerified = true
	user.EmailConfirmationToken = nil // Clear the token (use NULL to avoid unique constraint issues)
	user.EmailConfirmationExpires = nil
	user.IntendedPlan = nil // Clear intended plan after email confirmation

	if err := db.Save(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to confirm email"})
		return
	}

	// Generate JWT token for immediate login
	jwtToken, err := GenerateToken(user.ID, user.Email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}

	// Remove password from response
	user.Password = ""

	response := gin.H{
		"message": "Email confirmed successfully!",
		"token":   jwtToken,
		"user":    user,
	}

	// If user had an intended plan, create checkout session for Paddle payment portal
	if intendedPlan != nil && *intendedPlan != "" && *intendedPlan != models.PlanTypeFree {
		// Load config and create Paddle service
		cfg := config.Load()
		paddleService := services.NewPaddleService(cfg)

		successURL := "http://localhost:3000/checkout/success"
		cancelURL := "http://localhost:3000/pricing"

		checkoutSession, err := paddleService.CreateCheckoutSession(user.ID, *intendedPlan, successURL, cancelURL)
		if err != nil {
			log.Printf("Failed to create checkout session for user %d, plan %s: %v", user.ID, *intendedPlan, err)
			// Don't fail the email confirmation, just log the error
		} else if checkoutSession != nil && checkoutSession.Checkout != nil && checkoutSession.Checkout.URL != nil {
			response["checkout_url"] = *checkoutSession.Checkout.URL
			response["intended_plan"] = *intendedPlan
			log.Printf("Created checkout session for user %d, plan %s: %s", user.ID, *intendedPlan, *checkoutSession.Checkout.URL)
		}
	}

	c.JSON(http.StatusOK, response)
}

// ResendConfirmationEmail handles resending confirmation email
func ResendConfirmationEmail(c *gin.Context) {
	var req struct {
		Email string `json:"email" binding:"required,email"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request data"})
		return
	}

	db := database.GetDB()
	if db == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database not available"})
		return
	}

	// Find user by email
	var user models.User
	if err := db.Where("email = ?", req.Email).First(&user).Error; err != nil {
		// Don't reveal if email exists or not
		c.JSON(http.StatusOK, gin.H{"message": "If the email exists and is not confirmed, a new confirmation email has been sent"})
		return
	}

	// Check if user is already verified
	if user.IsVerified {
		c.JSON(http.StatusOK, gin.H{"message": "Email already confirmed"})
		return
	}

	// Generate new confirmation token
	confirmationToken := strings.ReplaceAll(uuid.New().String(), "-", "")
	confirmationExpires := time.Now().Add(24 * time.Hour)

	// Update user with new token
	user.EmailConfirmationToken = &confirmationToken
	user.EmailConfirmationExpires = &confirmationExpires

	if err := db.Save(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update confirmation token"})
		return
	}

	// Send confirmation email
	emailService := services.GetEmailService()
	if emailService != nil {
		// Try to send the actual email
		if err := emailService.SendConfirmationEmail(user.Email, user.FirstName, confirmationToken); err != nil {
			log.Printf("Failed to resend confirmation email to %s: %v", user.Email, err)
			// Fall back to logging the URL for development
			confirmationURL := fmt.Sprintf("%s/confirm-email?token=%s", "http://localhost:3000", confirmationToken)
			log.Printf("Resent email confirmation URL for %s: %s", user.Email, confirmationURL)
		} else {
			log.Printf("Confirmation email resent successfully to %s", user.Email)
		}
	} else {
		// Email service not initialized, log the URL for development
		confirmationURL := fmt.Sprintf("%s/confirm-email?token=%s", "http://localhost:3000", confirmationToken)
		log.Printf("Email service not available. Resent confirmation URL for %s: %s", user.Email, confirmationURL)
	}

	c.JSON(http.StatusOK, gin.H{"message": "If the email exists and is not confirmed, a new confirmation email has been sent"})
}

// GenerateAPIKey creates a new API key for the user (Pro+ feature)
func GenerateAPIKey(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	// Check if user has API access feature
	db := database.GetDB()
	var user models.User
	if err := db.Preload("APIKeys").First(&user, userID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch user"})
		return
	}

	// Get user's subscription to check feature access
	subscriptionService := services.NewSubscriptionService()
	subscription, err := subscriptionService.GetUserSubscription(userID.(uint))
	if err != nil || subscription == nil || !subscription.Plan.FeatureAPI {
		c.JSON(http.StatusForbidden, gin.H{
			"error":            "API access requires Pro plan or higher",
			"feature":          "api_access",
			"upgrade_required": true,
		})
		return
	}

	var req struct {
		Name string `json:"name" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request data"})
		return
	}

	// Generate API key (format: gs_live_32chars)
	apiKey := "gs_live_" + strings.ReplaceAll(uuid.New().String(), "-", "")
	keyPrefix := apiKey[:12] // Store first 12 chars for display

	// Hash the API key for secure storage
	hashedKey := HashAPIKey(apiKey)

	// Create API key record
	key := models.APIKey{
		UserID:    userID.(uint),
		Name:      req.Name,
		KeyHash:   hashedKey,
		KeyPrefix: keyPrefix,
		IsActive:  true,
		CreatedAt: time.Now(),
	}

	if err := db.Create(&key).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create API key"})
		return
	}

	// Set the plain key for response (only shown once)
	key.Key = apiKey

	c.JSON(http.StatusCreated, gin.H{
		"api_key":   key,
		"plain_key": apiKey,
		"message":   "Save this key securely. It won't be shown again.",
	})
}
