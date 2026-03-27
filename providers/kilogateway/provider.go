// Kilo Gateway provider for PicoClaw
// Adds support for kilocode/kilo models

package kilogateway

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// KiloGatewayProvider implements the LLMProvider interface for Kilo Gateway
type KiloGatewayProvider struct {
	APIKey     string
	BaseURL    string
	Model      string
	MaxTokens  int
	Temperature float64
}

// KiloGatewayRequest represents the request body for Kilo Gateway
type KiloGatewayRequest struct {
	Model       string                   `json:"model"`
	Messages    []map[string]string     `json:"messages"`
	MaxTokens   int                      `json:"max_tokens,omitempty"`
	Temperature float64                  `json:"temperature,omitempty"`
	Stream     bool                      `json:"stream,omitempty"`
}

// KiloGatewayResponse represents the response from Kilo Gateway
type KiloGatewayResponse struct {
	ID      string `json:"id"`
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	} `json:"usage"`
}

// NewKiloGatewayProvider creates a new Kilo Gateway provider
func NewKiloGatewayProvider(apiKey, model string) *KiloGatewayProvider {
	return &KiloGatewayProvider{
		APIKey:     apiKey,
		BaseURL:    "https://api.kilocode.io/v1",
		Model:      model,
		MaxTokens:  8192,
		Temperature: 0.7,
	}
}

// Complete sends a chat completion request to Kilo Gateway
func (k *KiloGatewayProvider) Complete(prompt string) (string, error) {
	messages := []map[string]string{
		{"role": "user", "content": prompt},
	}

	reqBody := KiloGatewayRequest{
		Model:       k.Model,
		Messages:    messages,
		MaxTokens:   k.MaxTokens,
		Temperature: k.Temperature,
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %v", err)
	}

	req, err := http.NewRequest("POST", k.BaseURL+"/chat/completions", bytes.NewBuffer(jsonBody))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+k.APIKey)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("API error: %s - %s", resp.Status, string(body))
	}

	var response KiloGatewayResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return "", fmt.Errorf("failed to decode response: %v", err)
	}

	if len(response.Choices) == 0 {
		return "", fmt.Errorf("no response choices")
	}

	return response.Choices[0].Message.Content, nil
}

// CompleteStream sends a streaming chat completion request
func (k *KiloGatewayProvider) CompleteStream(prompt string, callback func(string)) error {
	messages := []map[string]string{
		{"role": "user", "content": prompt},
	}

	reqBody := KiloGatewayRequest{
		Model:       k.Model,
		Messages:    messages,
		MaxTokens:   k.MaxTokens,
		Temperature: k.Temperature,
		Stream:      true,
	}

	jsonBody, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest("POST", k.BaseURL+"/chat/completions", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+k.APIKey)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	buf := make([]byte, 1024)
	for {
		n, err := resp.Body.Read(buf)
		if n > 0 {
			text := string(buf[:n])
			// Parse SSE stream - look for "content" fields
			if strings.Contains(text, "content") {
				callback(text)
			}
		}
		if err != nil {
			break
		}
	}

	return nil
}

// SetModel sets the model to use
func (k *KiloGatewayProvider) SetModel(model string) {
	k.Model = model
}

// SetMaxTokens sets the maximum tokens for responses
func (k *KiloGatewayProvider) SetMaxTokens(maxTokens int) {
	k.MaxTokens = maxTokens
}

// SetTemperature sets the temperature for responses
func (k *KiloGatewayProvider) SetTemperature(temp float64) {
	k.Temperature = temp
}

// GetModel returns the current model
func (k *KiloGatewayProvider) GetModel() string {
	return k.Model
}