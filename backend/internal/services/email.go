package services

import (
	"bytes"
	"crypto/tls"
	"fmt"
	"html/template"
	"net/smtp"
	"strconv"

	"ghostscript-analytics/internal/config"
)

type EmailService struct {
	config *config.EmailConfig
}

type EmailTemplate struct {
	Subject string
	Body    string
}

func NewEmailService(cfg *config.EmailConfig) *EmailService {
	return &EmailService{
		config: cfg,
	}
}

// SendEmail sends an email using SMTP
func (es *EmailService) SendEmail(to, subject, body string) error {
	// Create the email message
	message := fmt.Sprintf("To: %s\r\n", to)
	message += fmt.Sprintf("From: %s <%s>\r\n", es.config.FromName, es.config.FromEmail)
	message += fmt.Sprintf("Subject: %s\r\n", subject)
	message += "MIME-Version: 1.0\r\n"
	message += "Content-Type: text/html; charset=UTF-8\r\n"
	message += "\r\n"
	message += body

	// Set up authentication
	auth := smtp.PlainAuth("", es.config.SMTPUsername, es.config.SMTPPassword, es.config.SMTPHost)

	// Convert port to int
	port, err := strconv.Atoi(es.config.SMTPPort)
	if err != nil {
		return fmt.Errorf("invalid SMTP port: %v", err)
	}

	// Send the email
	addr := fmt.Sprintf("%s:%d", es.config.SMTPHost, port)

	// Use different methods based on port
	if port == 465 {
		// SSL connection for port 465
		return es.sendEmailSSL(addr, auth, es.config.FromEmail, []string{to}, []byte(message))
	} else {
		// TLS connection for port 587
		err = smtp.SendMail(addr, auth, es.config.FromEmail, []string{to}, []byte(message))
		if err != nil {
			return fmt.Errorf("failed to send email: %v", err)
		}
	}

	return nil
}

// sendEmailSSL sends email using SSL connection (port 465)
func (es *EmailService) sendEmailSSL(addr string, auth smtp.Auth, from string, to []string, msg []byte) error {
	// Connect to the server with SSL
	conn, err := tls.Dial("tcp", addr, &tls.Config{
		ServerName:         es.config.SMTPHost,
		InsecureSkipVerify: false,
	})
	if err != nil {
		return fmt.Errorf("failed to connect to SMTP server: %v", err)
	}
	defer conn.Close()

	// Create SMTP client
	client, err := smtp.NewClient(conn, es.config.SMTPHost)
	if err != nil {
		return fmt.Errorf("failed to create SMTP client: %v", err)
	}
	defer client.Quit()

	// Authenticate
	if err = client.Auth(auth); err != nil {
		return fmt.Errorf("SMTP authentication failed: %v", err)
	}

	// Set sender
	if err = client.Mail(from); err != nil {
		return fmt.Errorf("failed to set sender: %v", err)
	}

	// Set recipients
	for _, addr := range to {
		if err = client.Rcpt(addr); err != nil {
			return fmt.Errorf("failed to set recipient %s: %v", addr, err)
		}
	}

	// Send email data
	writer, err := client.Data()
	if err != nil {
		return fmt.Errorf("failed to get data writer: %v", err)
	}

	_, err = writer.Write(msg)
	if err != nil {
		return fmt.Errorf("failed to write email data: %v", err)
	}

	err = writer.Close()
	if err != nil {
		return fmt.Errorf("failed to close data writer: %v", err)
	}

	return nil
}

// SendConfirmationEmail sends an email confirmation to the user
func (es *EmailService) SendConfirmationEmail(to, firstName, confirmationToken string) error {
	confirmationURL := fmt.Sprintf("%s/confirm-email?token=%s", es.config.BaseURL, confirmationToken)

	tmpl := EmailTemplate{
		Subject: "Confirm Your Email - Ghostscript Analytics",
		Body:    es.generateConfirmationEmailHTML(firstName, confirmationURL),
	}

	return es.SendEmail(to, tmpl.Subject, tmpl.Body)
}

// generateConfirmationEmailHTML generates the HTML content for the confirmation email
func (es *EmailService) generateConfirmationEmailHTML(firstName, confirmationURL string) string {
	htmlTemplate := `
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Confirm Your Email</title>
    <style>
        body {
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Oxygen, Ubuntu, Cantarell, sans-serif;
            line-height: 1.6;
            color: #333;
            max-width: 600px;
            margin: 0 auto;
            padding: 20px;
            background-color: #f4f4f4;
        }
        .container {
            background-color: white;
            padding: 40px;
            border-radius: 8px;
            box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
        }
        .header {
            text-align: center;
            margin-bottom: 30px;
        }
        .logo {
            font-size: 24px;
            font-weight: bold;
            color: #2563eb;
            margin-bottom: 10px;
        }
        .title {
            font-size: 28px;
            font-weight: 600;
            color: #1f2937;
            margin-bottom: 20px;
        }
        .content {
            margin-bottom: 30px;
        }
        .button {
            display: inline-block;
            background-color: #2563eb;
            color: white;
            padding: 12px 30px;
            text-decoration: none;
            border-radius: 6px;
            font-weight: 600;
            margin: 20px 0;
        }
        .button:hover {
            background-color: #1d4ed8;
        }
        .footer {
            margin-top: 40px;
            padding-top: 20px;
            border-top: 1px solid #e5e7eb;
            font-size: 14px;
            color: #6b7280;
            text-align: center;
        }
        .warning {
            background-color: #fef3c7;
            border: 1px solid #f59e0b;
            border-radius: 6px;
            padding: 15px;
            margin: 20px 0;
            color: #92400e;
        }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <div class="logo">Ghostscript Analytics</div>
        </div>
        
        <h1 class="title">Confirm Your Email Address</h1>
        
        <div class="content">
            <p>Hi {{.FirstName}},</p>
            
            <p>Thank you for signing up for Ghostscript Analytics! To complete your registration and start tracking your website analytics, please confirm your email address by clicking the button below:</p>
            
            <div style="text-align: center;">
                <a href="{{.ConfirmationURL}}" class="button">Confirm Email Address</a>
            </div>
            
            <p>If the button doesn't work, you can also copy and paste this link into your browser:</p>
            <p style="word-break: break-all; color: #2563eb;">{{.ConfirmationURL}}</p>
            
            <div class="warning">
                <strong>Important:</strong> This confirmation link will expire in 24 hours for security reasons. If you don't confirm your email within this time, you'll need to register again.
            </div>
            
            <p>If you didn't create an account with Ghostscript Analytics, please ignore this email.</p>
        </div>
        
        <div class="footer">
            <p>This email was sent to you because you registered for an account at Ghostscript Analytics.</p>
            <p>© 2025 Ghostscript Analytics. All rights reserved.</p>
        </div>
    </div>
</body>
</html>`

	tmpl, err := template.New("confirmation").Parse(htmlTemplate)
	if err != nil {
		return fmt.Sprintf("Error generating email template: %v", err)
	}

	var buf bytes.Buffer
	data := struct {
		FirstName       string
		ConfirmationURL string
	}{
		FirstName:       firstName,
		ConfirmationURL: confirmationURL,
	}

	if err := tmpl.Execute(&buf, data); err != nil {
		return fmt.Sprintf("Error executing email template: %v", err)
	}

	return buf.String()
}
