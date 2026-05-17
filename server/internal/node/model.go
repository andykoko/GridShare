// Package node provides node management models for GridShare.
package node

import (
	"encoding/json"
	"time"
)

// NodeStatus represents the status of a node.
type NodeStatus string

const (
	// NodeStatusOnline represents an online node.
	NodeStatusOnline NodeStatus = "online"
	// NodeStatusOffline represents an offline node.
	NodeStatusOffline NodeStatus = "offline"
	// NodeStatusPaused represents a paused node.
	NodeStatusPaused NodeStatus = "paused"
	// NodeStatusError represents an error state node.
	NodeStatusError NodeStatus = "error"
)

// ResourceInfo holds information about system resources.
type ResourceInfo struct {
	CPU     CPUResource    `json:"cpu"`
	GPU     []GPUResource  `json:"gpu,omitempty"`
	Memory  MemoryResource `json:"memory"`
	Disk    DiskResource   `json:"disk"`
	Network NetworkResource `json:"network"`
}

// CPUResource holds CPU information.
type CPUResource struct {
	Model      string  `json:"model"`
	Core      int     `json:"cores"`
	Threads    int     `json:"threads"`
	Frequency  float64 `json:"frequency"`
	Usage      float64 `json:"usage"`
}

// GPUResource holds GPU information.
type GPUResource struct {
	Model  string  `json:"model"`
	Memory int64   `json:"memory"`
	CUDA   string  `json:"cuda"`
	Usage  float64 `json:"usage"`
}

// MemoryResource holds memory information.
type MemoryResource struct {
	Total     int64   `json:"total"`
	Available int64   `json:"available"`
	Used      int64   `json:"used"`
	Usage     float64 `json:"usage"`
}

// DiskResource holds disk information.
type DiskResource struct {
	Total     int64   `json:"total"`
	Available int64   `json:"available"`
	Usage     float64 `json:"usage"`
}

// NetworkResource holds network information.
type NetworkResource struct {
	DownloadSpeed float64 `json:"download_speed"`
	UploadSpeed   float64 `json:"upload_speed"`
	Latency       int     `json:"latency"`
}

// Node represents a computing node in the GridShare system.
type Node struct {
	ID            string         `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	UserID        string         `json:"user_id" gorm:"type:uuid;not null;index"`
	Name          string         `json:"name" gorm:"size:100;not null"`
	Status        NodeStatus     `json:"status" gorm:"type:varchar(20);default:'offline';index"`
	Platform      string         `json:"platform" gorm:"size:50"`
	Arch          string         `json:"arch" gorm:"size:20"`
	Version       string         `json:"version" gorm:"size:20"`
	Resources     ResourceInfo   `json:"resources" gorm:"type:jsonb"`
	PublicIP      string         `json:"public_ip" gorm:"size:45"`
	PrivateIP     string         `json:"private_ip" gorm:"size:45"`
	NAT           bool           `json:"nat;default:false"`
	STUNEnabled   bool           `json:"stun_enabled;default:false"`
	Capabilities  []string       `json:"capabilities" gorm:"type:text[]"`
	TotalTasks    int            `json:"total_tasks" gorm:"default:0"`
	SuccessTasks  int            `json:"success_tasks" gorm:"default:0"`
	TotalPoints   int64          `json:"total_points" gorm:"default:0"`
	LastHeartbeat time.Time      `json:"last_heartbeat" gorm:"index"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
}

// TableName specifies the table name for Node model.
func (Node) TableName() string {
	return "nodes"
}

// RegisterNodeRequest represents a node registration request.
type RegisterNodeRequest struct {
	Name         string        `json:"name" binding:"required,min=1,max=100"`
	Platform     string        `json:"platform" binding:"required,oneof=windows darwin linux"`
	Arch         string        `json:"arch" binding:"required,oneof=amd64 arm64"`
	Version      string        `json:"version" binding:"omitempty,regexp=^\\d+\\.\\d+\\.\\d+$"`
	Resources    ResourceInfo  `json:"resources" binding:"required"`
	Capabilities []string      `json:"capabilities"`
}

// HeartbeatRequest represents a node heartbeat request.
type HeartbeatRequest struct {
	Resources ResourceInfo `json:"resources"`
	Timestamp  time.Time     `json:"timestamp"`
}

// UpdateNodeStatusRequest represents a node status update request.
type UpdateNodeStatusRequest struct {
	Status NodeStatus `json:"status" binding:"required,oneof=online offline paused error"`
}

// NodeResponse represents a node response.
type NodeResponse struct {
	ID            string        `json:"id"`
	UserID        string        `json:"user_id"`
	Name          string        `json:"name"`
	Status        NodeStatus    `json:"status"`
	Platform      string        `json:"platform"`
	Arch          string        `json:"arch"`
	Version       string        `json:"version"`
	Resources     ResourceInfo  `json:"resources"`
	Capabilities  []string      `json:"capabilities"`
	TotalTasks    int           `json:"total_tasks"`
	SuccessTasks  int           `json:"success_tasks"`
	TotalPoints   int64         `json:"total_points"`
	LastHeartbeat time.Time     `json:"last_heartbeat"`
	CreatedAt     time.Time     `json:"created_at"`
}

// NodeStats represents node statistics.
type NodeStats struct {
	TotalTasks   int     `json:"total_tasks"`
	SuccessTasks int     `json:"success_tasks"`
	FailedTasks  int     `json:"failed_tasks"`
	SuccessRate  float64 `json:"success_rate"`
	TotalPoints  int64   `json:"total_points"`
	TotalRuntime int64   `json:"total_runtime"` // seconds
}

// Scan implements the sql.Scanner interface for ResourceInfo.
func (r *ResourceInfo) Scan(value interface{}) error {
	if value == nil {
		*r = ResourceInfo{}
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return json.Unmarshal(bytes, r)
	}
	return json.Unmarshal(value.([]byte), r)
}

// Value implements the driver.Valuer interface for ResourceInfo.
func (r ResourceInfo) Value() (interface{}, error) {
	return json.Marshal(r)
}
