package services

import (
	"context"
	"fmt"

	"github.com/resend/resend-go/v2"
)

type EmailService struct {
	client    *resend.Client
	fromEmail string
	appURL    string
}

func NewEmailService(apiKey, fromEmail, appURL string) *EmailService {
	var client *resend.Client
	if apiKey != "" {
		client = resend.NewClient(apiKey)
	}
	return &EmailService{
		client:    client,
		fromEmail: fromEmail,
		appURL:    appURL,
	}
}

func (s *EmailService) SendPasswordResetEmail(ctx context.Context, toEmail, token string) error {
	if s.client == nil {
		// Log to console in development
		fmt.Printf("[EMAIL] Password reset link: %s/reset-password?token=%s\n", s.appURL, token)
		return nil
	}

	resetURL := fmt.Sprintf("%s/reset-password?token=%s", s.appURL, token)

	params := &resend.SendEmailRequest{
		From:    s.fromEmail,
		To:      []string{toEmail},
		Subject: "Reset Your Password - Keep Notes",
		Html: fmt.Sprintf(`
			<div style="font-family: 'Roboto', Arial, sans-serif; max-width: 600px; margin: 0 auto; padding: 20px;">
				<h1 style="color: #202124; font-size: 24px; font-weight: 500;">Reset Your Password</h1>
				<p style="color: #5f6368; font-size: 14px; line-height: 1.5;">
					You requested to reset your password for Keep Notes. Click the button below to create a new password.
				</p>
				<div style="margin: 30px 0;">
					<a href="%s" style="background-color: #1a73e8; color: white; padding: 12px 24px; text-decoration: none; border-radius: 4px; font-size: 14px; font-weight: 500;">
						Reset Password
					</a>
				</div>
				<p style="color: #5f6368; font-size: 12px; line-height: 1.5;">
					This link will expire in 1 hour. If you didn't request a password reset, you can safely ignore this email.
				</p>
				<hr style="border: none; border-top: 1px solid #e0e0e0; margin: 20px 0;">
				<p style="color: #9e9e9e; font-size: 11px;">
					If the button doesn't work, copy and paste this link into your browser:<br>
					<a href="%s" style="color: #1a73e8;">%s</a>
				</p>
			</div>
		`, resetURL, resetURL, resetURL),
	}

	_, err := s.client.Emails.Send(params)
	return err
}

func (s *EmailService) SendWelcomeEmail(ctx context.Context, toEmail string) error {
	if s.client == nil {
		fmt.Printf("[EMAIL] Welcome email sent to: %s\n", toEmail)
		return nil
	}

	params := &resend.SendEmailRequest{
		From:    s.fromEmail,
		To:      []string{toEmail},
		Subject: "Welcome to Keep Notes",
		Html: fmt.Sprintf(`
			<div style="font-family: 'Roboto', Arial, sans-serif; max-width: 600px; margin: 0 auto; padding: 20px;">
				<h1 style="color: #202124; font-size: 24px; font-weight: 500;">Welcome to Keep Notes!</h1>
				<p style="color: #5f6368; font-size: 14px; line-height: 1.5;">
					Your account has been created successfully. You can now start creating and organizing your notes.
				</p>
				<div style="margin: 30px 0;">
					<a href="%s" style="background-color: #1a73e8; color: white; padding: 12px 24px; text-decoration: none; border-radius: 4px; font-size: 14px; font-weight: 500;">
						Open Keep Notes
					</a>
				</div>
				<p style="color: #5f6368; font-size: 12px; line-height: 1.5;">
					Keep Notes works offline too! Install it as an app on your device for the best experience.
				</p>
			</div>
		`, s.appURL),
	}

	_, err := s.client.Emails.Send(params)
	return err
}

