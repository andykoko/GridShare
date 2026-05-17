// Package websocket provides WebSocket message types for GridShare.
package websocket

import (
	"encoding/json"
	"time"
)

// Message represents a WebSocket message.
type Message struct {
	Type      string      `json:"type"`
	Payload   interface{} `json:"payload"`
	TargetID  string      `json:"target_id,omitempty"`
	Timestamp time.Time    `json:"timestamp"`
}

// ParseMessage parses a WebSocket message from bytes.
func ParseMessage(data []byte) (*Message, error) {
	var msg Message
	if err := json.Unmarshal(data, &msg); err != nil {
		return nil, err
	}

	if msg.Timestamp.IsZero() {
		msg.Timestamp = time.Now()
	}

	return &msg, nil
}

// ToJSON serializes a message to JSON.
func (m *Message) ToJSON() ([]byte, error) {
	if m.Timestamp.IsZero() {
		m.Timestamp = time.Now()
	}
	return json.Marshal(m)
}

// NewLogMessage creates a new log message.
func NewLogMessage(taskID string, level string, message string) *Message {
	return &Message{
		Type: "log",
		Payload: map[string]interface{}{
			"task_id":   taskID,
			"level":     level,
			"message":   message,
			"timestamp": time.Now(),
		},
		TargetID:  taskID,
		Timestamp: time.Now(),
	}
}

// NewStatusUpdateMessage creates a new status update message.
func NewStatusUpdateMessage(taskID string, status string, details interface{}) *Message {
	return &Message{
		Type: "status_update",
		Payload: map[string]interface{}{
			"task_id":   taskID,
			"status":    status,
			"details":   details,
			"timestamp": time.Now(),
		},
		TargetID:  taskID,
		Timestamp: time.Now(),
	}
}

// NewCommandMessage creates a new command message.
func NewCommandMessage(nodeID string, command string, args interface{}) *Message {
	return &Message{
		Type: "command",
		Payload: map[string]interface{}{
			"command":   command,
			"args":      args,
			"timestamp": time.Now(),
		},
		TargetID:  nodeID,
		Timestamp: time.Now(),
	}
}

// NewHeartbeatMessage creates a new heartbeat message.
func NewHeartbeatMessage() *Message {
	return &Message{
		Type:      "heartbeat",
		Payload:   map[string]interface{}{"server_time": time.Now()},
		Timestamp: time.Now(),
	}
}
