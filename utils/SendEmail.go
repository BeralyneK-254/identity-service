package utils

import (
	"fmt"
	"net/smtp"
)

// var cfg = config.LoadConfig()

// SendEmail sends an email using the configured SMTP server
func SendEmail(email, subject, body string) error {
	smtpServer := cfg.SMTPServer      //os.Getenv("SMTP_SERVER")
	smtpPort := cfg.SMTPPort          //os.Getenv("SMTP_PORT") // Make port configurable
	smtpUsername := cfg.SenderEmail   //os.Getenv("SENDER_MAIL")
	smtpPassword := cfg.EmailPassword //os.Getenv("MAIL_PASS")

	if smtpPort == "" {
		smtpPort = "587" // Default to port 587 if not set
	}

	// Email headers
	message := fmt.Sprintf(
		"From: %s\r\nTo: %s\r\nSubject: %s\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n%s",
		smtpUsername, email, subject, body,
	)

	// Authentication for SMTP server
	auth := smtp.PlainAuth("", smtpUsername, smtpPassword, smtpServer)

	// Send the email
	err := smtp.SendMail(smtpServer+":"+smtpPort, auth, smtpUsername, []string{email}, []byte(message))
	if err != nil {
		return fmt.Errorf("failed to send email: %w", err)
	}

	return nil
}
