package main

import (
	"fmt"
	"log"

	"ghostscript-analytics/internal/config"
	"ghostscript-analytics/internal/services"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize email service
	services.InitEmailService(cfg)
	emailService := services.GetEmailService()

	if emailService == nil {
		log.Fatal("Email service not initialized")
	}

	// Test sending an email
	testEmail := "savicn209+test@gmail.com"
	testName := "Test User"
	testToken := "test-token-123"

	fmt.Printf("Testing email service...\n")
	fmt.Printf("SMTP Host: %s\n", cfg.Email.SMTPHost)
	fmt.Printf("SMTP Port: %s\n", cfg.Email.SMTPPort)
	fmt.Printf("SMTP Username: %s\n", cfg.Email.SMTPUsername)
	fmt.Printf("From Email: %s\n", cfg.Email.FromEmail)
	fmt.Printf("Base URL: %s\n", cfg.Email.BaseURL)

	err := emailService.SendConfirmationEmail(testEmail, testName, testToken)
	if err != nil {
		log.Printf("Email test failed: %v", err)
	} else {
		log.Printf("Email test successful! Check %s for the confirmation email.", testEmail)
	}
}
