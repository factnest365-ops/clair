// Sub-agent system for PicoClaw
// Allows spawning isolated agent sessions

package agents

import (
	"fmt"
	"sync"
	"time"
)

// SubAgent represents an isolated agent session
type SubAgent struct {
	ID          string
	Name        string
	ParentID    string
	Workspace   string
	Model       string
	CreatedAt   time.Time
	LastActive  time.Time
	State       map[string]interface{}
	History     []Message
	Isolated    bool
	finished    bool
	result      interface{}
}

// Message represents a chat message
type Message struct {
	Role    string
	Content string
	Time    time.Time
}

// SessionManager manages multiple sub-agents
type SessionManager struct {
	sessions map[string]*SubAgent
	mu       sync.RWMutex
	parentID string
}

// NewSessionManager creates a new session manager
func NewSessionManager(parentID string) *SessionManager {
	return &SessionManager{
		sessions: make(map[string]*SubAgent),
		parentID: parentID,
	}
}

// Spawn creates a new sub-agent session
func (sm *SessionManager) Spawn(config SpawnConfig) (*SubAgent, error) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	agent := &SubAgent{
		ID:         generateID(),
		Name:       config.Name,
		ParentID:   sm.parentID,
		Workspace:  config.Workspace,
		Model:      config.Model,
		CreatedAt:  time.Now(),
		LastActive: time.Now(),
		State:      make(map[string]interface{}),
		History:    []Message{},
		Isolated:   config.Isolated,
	}

	sm.sessions[agent.ID] = agent
	return agent, nil
}

// Get retrieves a sub-agent by ID
func (sm *SessionManager) Get(id string) (*SubAgent, error) {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	agent, exists := sm.sessions[id]
	if !exists {
		return nil, fmt.Errorf("session %s not found", id)
	}
	return agent, nil
}

// List returns all active sub-agents
func (sm *SessionManager) List() []*SubAgent {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	agents := make([]*SubAgent, 0, len(sm.sessions))
	for _, agent := range sm.sessions {
		if !agent.finished {
			agents = append(agents, agent)
		}
	}
	return agents
}

// AddMessage adds a message to a sub-agent's history
func (sm *SessionManager) AddMessage(agentID string, msg Message) error {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	agent, exists := sm.sessions[agentID]
	if !exists {
		return fmt.Errorf("session %s not found", agentID)
	}

	agent.History = append(agent.History, msg)
	agent.LastActive = time.Now()
	return nil
}

// SetState sets a state value for a sub-agent
func (sm *SessionManager) SetState(agentID string, key string, value interface{}) error {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	agent, exists := sm.sessions[agentID]
	if !exists {
		return fmt.Errorf("session %s not found", agentID)
	}

	agent.State[key] = value
	return nil
}

// GetState gets a state value
func (sm *SessionManager) GetState(agentID, key string) (interface{}, error) {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	agent, exists := sm.sessions[agentID]
	if !exists {
		return nil, fmt.Errorf("session %s not found", agentID)
	}

	val, exists := agent.State[key]
	if !exists {
		return nil, fmt.Errorf("key %s not found in state", key)
	}
	return val, nil
}

// Complete marks a sub-agent as complete and sets result
func (sm *SessionManager) Complete(agentID string, result interface{}) error {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	agent, exists := sm.sessions[agentID]
	if !exists {
		return fmt.Errorf("session %s not found", agentID)
	}

	agent.finished = true
	agent.result = result
	agent.LastActive = time.Now()
	return nil
}

// GetResult gets the result of a completed sub-agent
func (sm *SessionManager) GetResult(agentID string) (interface{}, error) {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	agent, exists := sm.sessions[agentID]
	if !exists {
		return nil, fmt.Errorf("session %s not found", agentID)
	}

	if !agent.finished {
		return nil, fmt.Errorf("session %s not finished yet", agentID)
	}

	return agent.result, nil
}

// Kill terminates a sub-agent session
func (sm *SessionManager) Kill(agentID string) error {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	agent, exists := sm.sessions[agentID]
	if !exists {
		return fmt.Errorf("session %s not found", agentID)
	}

	agent.finished = true
	return nil
}

// Count returns the number of active sessions
func (sm *SessionManager) Count() int {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	count := 0
	for _, agent := range sm.sessions {
		if !agent.finished {
			count++
		}
	}
	return count
}

// SpawnConfig is the configuration for spawning a sub-agent
type SpawnConfig struct {
	Name       string
	Workspace  string
	Model      string
	Isolated   bool
	ParentCtx  string // Context from parent to copy
}

// generateID generates a unique session ID
func generateID() string {
	return fmt.Sprintf("sub_%d_%s", time.Now().Unix(), randomString(8))
}

// randomString generates a random string
func randomString(n int) string {
	const chars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	result := make([]byte, n)
	for i := range result {
		result[i] = chars[time.Now().UnixNano()%int64(len(chars))]
		time.Sleep(time.Nanosecond)
	}
	return string(result)
}