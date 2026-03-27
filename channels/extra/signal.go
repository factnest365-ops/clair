// Signal channel for PicoClaw
// Implementation using signal-cli

package extra

import (
	"fmt"
	"os/exec"
	"strings"
)

// SignalHandler handles Signal messaging
type SignalHandler struct {
	phoneNumber string
	enabled     bool
}

// NewSignalHandler creates a new Signal handler
func NewSignalHandler(phoneNumber string) *SignalHandler {
	return &SignalHandler{
		phoneNumber: phoneNumber,
		enabled:    true,
	}
}

// SendMessage sends a message via Signal
func (s *SignalHandler) SendMessage(recipient, message string) error {
	if !s.enabled {
		return fmt.Errorf("signal is disabled")
	}

	// Use signal-cli to send message
	cmd := exec.Command("signal-cli", "-u", s.phoneNumber, "send", "-m", message, recipient)
	output, err := cmd.CombinedOutput()

	if err != nil {
		return fmt.Errorf("failed to send signal: %v - %s", err, string(output))
	}

	return nil
}

// ReceiveMessages checks for new messages (polling)
func (s *SignalHandler) ReceiveMessages() ([]string, error) {
	if !s.enabled {
		return nil, fmt.Errorf("signal is disabled")
	}

	// Use signal-cli to receive messages
	cmd := exec.Command("signal-cli", "-u", s.phoneNumber, "receive", "--json")
	output, err := cmd.Output()

	if err != nil {
		return nil, fmt.Errorf("failed to receive signal: %v", err)
	}

	// Parse JSON output and extract messages
	var messages []string
	// Simple parsing - in production use proper JSON parsing
	if len(output) > 0 {
		messages = strings.Split(string(output), "\n")
	}

	return messages, nil
}

// SetEnabled enables or disables the handler
func (s *SignalHandler) SetEnabled(enabled bool) {
	s.enabled = enabled
}

// IsEnabled returns whether the handler is enabled
func (s *SignalHandler) IsEnabled() bool {
	return s.enabled
}

// GetPhoneNumber returns the phone number
func (s *SignalHandler) GetPhoneNumber() string {
	return s.phoneNumber
}