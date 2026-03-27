// MCP Client for PicoClaw
// Connects to Model Context Protocol servers

package mcp

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// MCPClient connects to MCP servers
type MCPClient struct {
	serverURL string
	transport http.RoundTripper
	client    *http.Client
	tools     []Tool
}

// Tool represents an MCP tool
type Tool struct {
	Name        string
	Description string
	InputSchema map[string]interface{}
}

// MCPRequest represents a request to an MCP server
type MCPRequest struct {
	JSONRPC string      `json:"jsonrpc"`
	Method  string      `json:"method"`
	Params  interface{} `json:"params,omitempty"`
	ID      interface{} `json:"id"`
}

// MCPResponse represents a response from an MCP server
type MCPResponse struct {
	JSONRPC string      `json:"jsonrpc"`
	Result  interface{} `json:"result,omitempty"`
	Error   *MCPError   `json:"error,omitempty"`
	ID      interface{} `json:"id"`
}

// MCPError represents an MCP error
type MCPError struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// NewMCPClient creates a new MCP client
func NewMCPClient(serverURL string) *MCPClient {
	return &MCPClient{
		serverURL:  serverURL,
		transport:  http.DefaultTransport,
		client:     &http.Client{},
		tools:      []Tool{},
	}
}

// Connect connects to the MCP server and discovers tools
func (m *MCPClient) Connect() error {
	// Send initialize request
	req := MCPRequest{
		JSONRPC: "2.0",
		Method:  "initialize",
		Params: map[string]interface{}{
			"protocolVersion": "2024-11-05",
			"capabilities":    map[string]interface{}{},
			"clientInfo": map[string]string{
				"name":    "picoclaw",
				"version": "1.0.0",
			},
		},
		ID: 1,
	}

	resp, err := m.sendRequest(req)
	if err != nil {
		return fmt.Errorf("failed to initialize: %v", err)
	}

	// Then send tools/list to get available tools
	toolsReq := MCPRequest{
		JSONRPC: "2.0",
		Method:  "tools/list",
		ID:      2,
	}

	toolsResp, err := m.sendRequest(toolsReq)
	if err != nil {
		return fmt.Errorf("failed to list tools: %v", err)
	}

	// Parse tools from response
	if toolsResp.Result != nil {
		if resultMap, ok := toolsResp.Result.(map[string]interface{}); ok {
			if tools, ok := resultMap["tools"].([]interface{}); ok {
				for _, t := range tools {
					if toolMap, ok := t.(map[string]interface{}); ok {
						tool := Tool{
							Name:        getString(toolMap, "name"),
							Description: getString(toolMap, "description"),
							InputSchema: getMap(toolMap, "inputSchema"),
						}
						m.tools = append(m.tools, tool)
					}
				}
			}
		}
	}

	fmt.Printf("Connected to MCP server, discovered %d tools\n", len(m.tools))
	return nil
}

// Call calls an MCP tool with the given arguments
func (m *MCPClient) Call(toolName string, args map[string]interface{}) (interface{}, error) {
	req := MCPRequest{
		JSONRPC: "2.0",
		Method:  "tools/call",
		Params: map[string]interface{}{
			"name": toolName,
			"arguments": args,
		},
		ID: 3,
	}

	resp, err := m.sendRequest(req)
	if err != nil {
		return nil, fmt.Errorf("failed to call tool %s: %v", toolName, err)
	}

	if resp.Error != nil {
		return nil, fmt.Errorf("tool error: %s", resp.Error.Message)
	}

	return resp.Result, nil
}

// ListTools returns all available tools
func (m *MCPClient) ListTools() []Tool {
	return m.tools
}

// GetTool returns a specific tool
func (m *MCPClient) GetTool(name string) *Tool {
	for _, tool := range m.tools {
		if tool.Name == name {
			return &tool
		}
	}
	return nil
}

// sendRequest sends a request to the MCP server
func (m *MCPClient) sendRequest(req MCPRequest) (*MCPResponse, error) {
	jsonBody, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %v", err)
	}

	httpReq, err := http.NewRequest("POST", m.serverURL, bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %v", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := m.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("request failed: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %v", err)
	}

	var mcpResp MCPResponse
	if err := json.Unmarshal(body, &mcpResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %v", err)
	}

	return &mcpResp, nil
}

// Helper functions
func getString(m map[string]interface{}, key string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
}

func getMap(m map[string]interface{}, key string) map[string]interface{} {
	if v, ok := m[key].(map[string]interface{}); ok {
		return v
	}
	return nil
}

// MCPManager manages multiple MCP server connections
type MCPManager struct {
	clients map[string]*MCPClient
}

// NewMCPManager creates a new MCP manager
func NewMCPManager() *MCPManager {
	return &MCPManager{
		clients: make(map[string]*MCPClient),
	}
}

// AddServer adds an MCP server
func (m *MCPManager) AddServer(name, url string) error {
	client := NewMCPClient(url)
	if err := client.Connect(); err != nil {
		return fmt.Errorf("failed to connect to %s: %v", name, err)
	}
	m.clients[name] = client
	return nil
}

// GetClient gets an MCP client by name
func (m *MCPManager) GetClient(name string) (*MCPClient, error) {
	client, exists := m.clients[name]
	if !exists {
		return nil, fmt.Errorf("MCP server %s not found", name)
	}
	return client, nil
}

// ListServers lists all connected MCP servers
func (m *MCPManager) ListServers() []string {
	names := make([]string, 0, len(m.clients))
	for name := range m.clients {
		names = append(names, name)
	}
	return names
}