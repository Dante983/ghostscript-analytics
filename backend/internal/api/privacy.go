package api

import (
	"fmt"
	"net/http"

	"clickalytic-analytics/internal/models"
	"clickalytic-analytics/internal/services"

	"github.com/gin-gonic/gin"
)

// PrivacyHandlers contains all privacy-related HTTP handlers
type PrivacyHandlers struct {
	privacyService *services.PrivacyService
}

// NewPrivacyHandlers creates a new instance of privacy handlers
func NewPrivacyHandlers() *PrivacyHandlers {
	return &PrivacyHandlers{
		privacyService: services.NewPrivacyService(),
	}
}

// ProcessConsent handles visitor consent requests
func (h *PrivacyHandlers) ProcessConsent(c *gin.Context) {
	var req services.ConsentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request data", "details": err.Error()})
		return
	}

	// Get client IP and user agent
	req.IPAddress = getClientIP(c)
	req.UserAgent = c.GetHeader("User-Agent")

	// Process the consent request
	response, err := h.privacyService.ProcessConsent(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process consent", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}

// GetPrivacySettings retrieves privacy settings for a website
func (h *PrivacyHandlers) GetPrivacySettings(c *gin.Context) {
	websiteID := c.Param("websiteId")
	if websiteID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Website ID is required"})
		return
	}

	settings, err := h.privacyService.GetPrivacySettings(websiteID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve privacy settings", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, settings)
}

// UpdatePrivacySettings updates privacy settings for a website
func (h *PrivacyHandlers) UpdatePrivacySettings(c *gin.Context) {
	websiteID := c.Param("websiteId")
	if websiteID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Website ID is required"})
		return
	}

	var settings models.PrivacySettings
	if err := c.ShouldBindJSON(&settings); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request data", "details": err.Error()})
		return
	}

	if err := h.privacyService.UpdatePrivacySettings(websiteID, &settings); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update privacy settings", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Privacy settings updated successfully"})
}

// RequestDataDeletion creates a data deletion request
func (h *PrivacyHandlers) RequestDataDeletion(c *gin.Context) {
	var req struct {
		WebsiteID string `json:"website_id" binding:"required"`
		VisitorID string `json:"visitor_id" binding:"required"`
		Email     string `json:"email" binding:"required,email"`
		Reason    string `json:"reason"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request data", "details": err.Error()})
		return
	}

	deletionRequest, err := h.privacyService.RequestDataDeletion(req.WebsiteID, req.VisitorID, req.Email, req.Reason)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create deletion request", "details": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Data deletion request created successfully",
		"request_id": deletionRequest.ID,
		"status": deletionRequest.Status,
	})
}

// GetPrivacyAuditLog retrieves privacy audit logs for a website
func (h *PrivacyHandlers) GetPrivacyAuditLog(c *gin.Context) {
	websiteID := c.Param("websiteId")
	if websiteID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Website ID is required"})
		return
	}

	// Parse limit parameter
	limit := 100 // default limit
	if limitStr := c.Query("limit"); limitStr != "" {
		if parsed, err := parseUint(limitStr); err == nil && parsed > 0 && parsed <= 1000 {
			limit = int(parsed)
		}
	}

	logs, err := h.privacyService.GetPrivacyAuditLog(websiteID, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve audit logs", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"logs": logs,
		"total": len(logs),
		"limit": limit,
	})
}

// CheckTrackingPermission checks if tracking is allowed for a visitor
func (h *PrivacyHandlers) CheckTrackingPermission(c *gin.Context) {
	websiteID := c.Query("website_id")
	visitorID := c.Query("visitor_id")

	if websiteID == "" || visitorID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Website ID and Visitor ID are required"})
		return
	}

	allowed, err := h.privacyService.CheckTrackingPermission(websiteID, visitorID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to check tracking permission", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"tracking_allowed": allowed,
		"website_id": websiteID,
		"visitor_id": visitorID,
	})
}

// GetPrivacyPolicy generates a privacy policy for a website
func (h *PrivacyHandlers) GetPrivacyPolicy(c *gin.Context) {
	websiteID := c.Param("websiteId")
	if websiteID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Website ID is required"})
		return
	}

	settings, err := h.privacyService.GetPrivacySettings(websiteID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve privacy settings", "details": err.Error()})
		return
	}

	// Generate privacy policy based on settings
	policy := h.generatePrivacyPolicy(settings)

	c.JSON(http.StatusOK, gin.H{
		"privacy_policy": policy,
		"website_id": websiteID,
		"last_updated": settings.UpdatedAt,
	})
}

// generatePrivacyPolicy generates a privacy policy based on privacy settings
func (h *PrivacyHandlers) generatePrivacyPolicy(settings *models.PrivacySettings) map[string]interface{} {
	policy := map[string]interface{}{
		"title": "Privacy Policy",
		"last_updated": settings.UpdatedAt.Format("January 2, 2006"),
		"website_id": settings.WebsiteID,
		"sections": []map[string]interface{}{
			{
				"title": "Information We Collect",
				"content": "We collect the following types of information to provide and improve our analytics services:",
				"items": []string{},
			},
			{
				"title": "How We Use Your Information",
				"content": "We use the collected information to:",
				"items": []string{
					"Analyze website traffic and user behavior",
					"Improve website performance and user experience",
					"Generate analytics reports and insights",
					"Ensure compliance with privacy regulations",
				},
			},
			{
				"title": "Data Retention",
				"content": "We retain your data according to our data retention policy:",
				"items": []string{
					"Page view data: Up to 7 years",
					"Session data: Up to 3 years",
					"Event data: Up to 3 years",
					"Consent records: Up to 7 years",
				},
			},
			{
				"title": "Your Rights",
				"content": "Under applicable privacy laws, you have the right to:",
				"items": []string{
					"Access your personal data",
					"Request correction of your data",
					"Request deletion of your data",
					"Request data portability",
					"Withdraw consent at any time",
					"Opt-out of data collection",
				},
			},
			{
				"title": "Contact Information",
				"content": "If you have any questions about this privacy policy or wish to exercise your rights, please contact us:",
				"items": []string{
					"Email: " + settings.ContactEmail,
					"Website: " + settings.PrivacyPolicyURL,
				},
			},
		},
	}

	// Add data collection details based on settings
	collectionItems := []string{}
	if settings.CollectIPAddress {
		collectionItems = append(collectionItems, "IP address (anonymized after 90 days)")
	}
	if settings.CollectUserAgent {
		collectionItems = append(collectionItems, "Browser and device information")
	}
	if settings.CollectLocation {
		collectionItems = append(collectionItems, "Geographic location (country/region level)")
	}
	if settings.CollectDeviceInfo {
		collectionItems = append(collectionItems, "Device type and screen resolution")
	}

	policy["sections"].([]map[string]interface{})[0]["items"] = collectionItems

	return policy
}

// Helper function to parse uint from string
func parseUint(s string) (uint, error) {
	var result uint
	_, err := fmt.Sscanf(s, "%d", &result)
	return result, err
}

// getClientIP extracts the client IP address from the request
func getClientIP(c *gin.Context) string {
	// Check for forwarded headers first
	if ip := c.GetHeader("X-Forwarded-For"); ip != "" {
		return ip
	}
	if ip := c.GetHeader("X-Real-IP"); ip != "" {
		return ip
	}
	if ip := c.GetHeader("CF-Connecting-IP"); ip != "" {
		return ip
	}
	
	// Fall back to remote address
	return c.ClientIP()
}
