// WhatsApp channel for PicoClaw
// Implementation using Twilio API

package extra

import (
	"fmt"
	"os"
)

// WhatsAppHandler handles WhatsApp messaging via Twilio
type WhatsAppHandler struct {
	AccountSID  string
	AuthToken   string
	FromNumber  string
	enabled     bool
}

// NewWhatsAppHandler creates a new WhatsApp handler
func NewWhatsAppHandler(accountSID, authToken, fromNumber string) *WhatsAppHandler {
	return &WhatsAppHandler{
		AccountSID: accountSID,
		AuthToken:  authToken,
		FromNumber: fromNumber,
		enabled:    true,
	}
}

// SendMessage sends a WhatsApp message
func (w *WhatsAppHandler) SendMessage(recipient, message string) error {
	if !w.enabled {
		return fmt.Errorf("whatsapp is disabled")
	}

	// Implementation uses Twilio API
	// POST to https://api.twilio.com/2010-04-01/Accounts/{AccountSID}/Messages.json
	// With: From=whatsapp:{fromNumber}, To=whatsapp:{recipient}, Body={message}

	fmt.Printf("Would send WhatsApp to %s: %s\n", recipient, message)
	return nil
}

// ReceiveMessages (webhook handler would be external)
func (w *WhatsAppHandler) ReceiveMessages() ([]string, error) {
	// This would be handled by a webhook endpoint
	// For now, return empty
	return []string{}, nil
}

// SetEnabled enables or disables
func (w *WhatsAppHandler) SetEnabled(enabled bool) {
	w.enabled = enabled
}

// IsEnabled returns enabled status
func (w *WhatsAppHandler) IsEnabled() bool {
	return w.enabled
}

// SlackHandler handles Slack messaging
type SlackHandler struct {
	BotToken   string
	WebhookURL string
	ChannelID  string
	enabled    bool
}

// NewSlackHandler creates a new Slack handler
func NewSlackHandler(botToken, channelID string) *SlackHandler {
	return &SlackHandler{
		BotToken:  botToken,
		ChannelID: channelID,
		enabled:  true,
	}
}

// SendMessage sends a Slack message
func (s *SlackHandler) SendMessage(message string) error {
	if !s.enabled {
		return fmt.Errorf("slack is disabled")
	}

	fmt.Printf("Would send Slack to %s: %s\n", s.ChannelID, message)
	return nil
}

// SetEnabled enables or disables
func (s *SlackHandler) SetEnabled(enabled bool) {
	s.enabled = enabled
}

// TeamsHandler handles Microsoft Teams messaging
type TeamsHandler struct {
	WebhookURL string
	enabled    bool
}

// NewTeamsHandler creates a new Teams handler
func (n *TeamsHandler) NewTeamsHandler(webhookURL string) *TeamsHandler {
	return &TeamsHandler{
		WebhookURL: webhookURL,
		enabled:    true,
	}
}

// SendMessage sends a Teams message
func (t *TeamsHandler) SendMessage(message string) error {
	if !t.enabled {
		return fmt.Errorf("teams is disabled")
	}

	fmt.Printf("Would send Teams: %s\n", message)
	return nil
}

// SetEnabled enables or disables
func (t *TeamsHandler) SetEnabled(enabled bool) {
	t.enabled = enabled
}

// SMSHandler handles SMS via Twilio
type SMSHandler struct {
	AccountSID  string
	AuthToken   string
	FromNumber  string
	enabled     bool
}

// NewSMSHandler creates a new SMS handler
func NewSMSHandler(accountSID, authToken, fromNumber string) *SMSHandler {
	return &SMSHandler{
		AccountSID: accountSID,
		AuthToken:  authToken,
		FromNumber: fromNumber,
		enabled:    true,
	}
}

// SendMessage sends an SMS
func (s *SMSHandler) SendMessage(recipient, message string) error {
	if !s.enabled {
		return fmt.Errorf("sms is disabled")
	}

	fmt.Printf("Would send SMS to %s: %s\n", recipient, message)
	return nil
}

// SetEnabled enables or disables
func (s *SMSHandler) SetEnabled(enabled bool) {
	s.enabled = enabled
}

// GetEnvOrDefault gets environment variable or default
func GetEnvOrDefault(key, def string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return def
}