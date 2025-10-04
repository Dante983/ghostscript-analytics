package services

import (
	"clickalytic-analytics/internal/config"
)

var emailService *EmailService

// InitEmailService initializes the global email service
func InitEmailService(cfg *config.Config) {
	emailService = NewEmailService(&cfg.Email)
}

// GetEmailService returns the global email service instance
func GetEmailService() *EmailService {
	return emailService
}
