// Package task provides task management models for GridShare.
package task

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"
)

// TaskStatus represents the status of a task.
type TaskStatus string

const (
	// TaskStatusPending represents a task waiting for scheduling.
	TaskStatusPending TaskStatus = "pending"
	// TaskStatusScheduled represents a task that has been assigned to a node.
	TaskStatusScheduled TaskStatus = "scheduled"
	// TaskStatusRunning represents a task currently executing.
	TaskStatusRunning TaskStatus = "running"
	// TaskStatusSuccess represents a task that completed successfully.
	TaskStatusSuccess TaskStatus = "success"
	// TaskStatusFailed represents a task that failed.
	TaskStatusFailed TaskStatus = "failed"
	// TaskStatusTimeout represents a task that timed out.
	TaskStatusTimeout TaskStatus = "timeout"
	// TaskStatusCancelled represents a cancelled task.
	TaskStatusCancelled TaskStatus = "cancelled"
)

// TaskPriority represents the priority of a task.
type TaskPriority string

const (
	// TaskPriorityLow represents low priority.
	TaskPriorityLow TaskPriority = "low"
	// TaskPriorityNormal represents normal priority.
	TaskPriorityNormal TaskPriority = "normal"
	// TaskPriorityHigh represents high priority.
	TaskPriorityHigh TaskPriority = "high"
	// TaskPriorityUrgent represents urgent priority.
	TaskPriorityUrgent TaskPriority = "urgent"
)

// DockerConfig holds Docker container configuration.
type DockerConfig struct {
	Image       string            `json:"image" binding:"required"`
	Tag         string            `json:"tag"`
	Command     []string          `json:"command"`
	Args        []string          `json:"args"`
	Env         map[string]string `json:"env"`
	Volumes     []VolumeMount     `json:"volumes"`
	Resources   ResourceRequest   `json:"resources"`
	Timeout     int               `json:"timeout"`
	NetworkMode string            `json:"network_mode"`
	Privileged  bool              `json:"privileged"`
	SecurityOpt []string          `json:"security_opt"`
}

// VolumeMount represents a Docker volume mount.
type VolumeMount struct {
	Type     string `json:"type"`
	Source   string `json:"source"`
	Target   string `json:"target"`
	ReadOnly bool   `json:"read_only"`
}

// ResourceRequest represents resource requirements for a task.
type ResourceRequest struct {
	CPU    float64 `json:"cpu"`
	Memory int64   `json:"memory"`
	GPU    int     `json:"gpu"`
	Disk   int64   `json:"disk"`
}

// InputData represents task input data.
type InputData map[string]interface{}

// Task represents a computing task in the GridShare system.
type Task struct {
	ID           string       `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	UserID       string       `json:"user_id" gorm:"type:uuid;not null;index"`
	Name         string       `json:"name" gorm:"size:200;not null"`
	Description  string       `json:"description" gorm:"type:text"`
	Priority     TaskPriority `json:"priority" gorm:"type:varchar(20);default:'normal';index"`
	Status       TaskStatus   `json:"status" gorm:"type:varchar(20);default:'pending';index"`
	DockerConfig DockerConfig `json:"docker_config" gorm:"type:jsonb;not null"`
	InputData    InputData    `json:"input_data" gorm:"type:jsonb"`
	NodeID       *string      `json:"node_id" gorm:"type:uuid;index"`
	NodeName     string       `json:"node_name" gorm:"-"`
	ResultID     *string      `json:"result_id" gorm:"type:uuid"`
	PointsCost   int64        `json:"points_cost" gorm:"default:0"`
	PointsReward int64        `json:"points_reward" gorm:"default:0"`
	ScheduledAt  *time.Time   `json:"scheduled_at"`
	StartedAt    *time.Time   `json:"started_at"`
	FinishedAt   *time.Time   `json:"finished_at"`
	CreatedAt    time.Time    `json:"created_at"`
	UpdatedAt    time.Time    `json:"updated_at"`
}

// TableName specifies the table name for Task model.
func (Task) TableName() string {
	return "tasks"
}

// TaskResult represents the result of a task.
type TaskResult struct {
	ID            string        `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	TaskID        string        `json:"task_id" gorm:"type:uuid;not null;uniqueIndex"`
	ExitCode      int           `json:"exit_code"`
	Status        string        `json:"status"`
	Output        string        `json:"output" gorm:"type:text"`
	ErrorOutput   string        `json:"error_output" gorm:"type:text"`
	Logs          []LogEntry    `json:"logs" gorm:"type:jsonb"`
	ResourceUsage ResourceUsage `json:"resource_usage" gorm:"type:jsonb"`
	OutputFiles   []OutputFile  `json:"output_files" gorm:"type:jsonb"`
	StartedAt     time.Time     `json:"started_at"`
	FinishedAt    time.Time     `json:"finished_at"`
	CreatedAt     time.Time     `json:"created_at"`
}

// TableName specifies the table name for TaskResult model.
func (TaskResult) TableName() string {
	return "task_results"
}

// LogEntry represents a log entry from task execution.
type LogEntry struct {
	Timestamp time.Time `json:"timestamp"`
	Level     string    `json:"level"`
	Message   string    `json:"message"`
}

// ResourceUsage represents resource usage during task execution.
type ResourceUsage struct {
	CPUSeconds float64 `json:"cpu_seconds"`
	MaxMemory  int64   `json:"max_memory"`
	GPUSeconds float64 `json:"gpu_seconds"`
	NetworkIn  int64   `json:"network_in"`
	NetworkOut int64   `json:"network_out"`
}

// OutputFile represents an output file from task execution.
type OutputFile struct {
	Name string `json:"name"`
	Size int64  `json:"size"`
	URL  string `json:"url"`
}

// Scan implements the sql.Scanner interface for InputData.
func (i *InputData) Scan(value interface{}) error {
	if value == nil {
		*i = make(InputData)
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return fmt.Errorf("failed to scan InputData: %v", value)
	}
	return json.Unmarshal(bytes, i)
}

// Value implements the driver.Valuer interface for InputData.
func (i InputData) Value() (driver.Value, error) {
	return json.Marshal(i)
}

// Scan implements the sql.Scanner interface for DockerConfig.
func (d *DockerConfig) Scan(value interface{}) error {
	if value == nil {
		*d = DockerConfig{}
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return fmt.Errorf("failed to scan DockerConfig: %v", value)
	}
	return json.Unmarshal(bytes, d)
}

// Value implements the driver.Valuer interface for DockerConfig.
func (d DockerConfig) Value() (driver.Value, error) {
	return json.Marshal(d)
}

// Scan implements the sql.Scanner interface for ResourceUsage.
func (r *ResourceUsage) Scan(value interface{}) error {
	if value == nil {
		*r = ResourceUsage{}
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return fmt.Errorf("failed to scan ResourceUsage: %v", value)
	}
	return json.Unmarshal(bytes, r)
}

// Value implements the driver.Valuer interface for ResourceUsage.
func (r ResourceUsage) Value() (driver.Value, error) {
	return json.Marshal(r)
}

// SubmitTaskRequest represents a task submission request.
type SubmitTaskRequest struct {
	Name        string       `json:"name" binding:"required,min=1,max=200"`
	Description string       `json:"description"`
	Priority    TaskPriority `json:"priority" binding:"omitempty,oneof=low normal high urgent"`
	Docker      DockerConfig `json:"docker" binding:"required"`
	InputData   InputData    `json:"input_data"`
}

// TaskListRequest represents a task list request with filters.
type TaskListRequest struct {
	Page     int          `form:"page"`
	PageSize int          `form:"page_size"`
	Status   TaskStatus   `form:"status"`
	Priority TaskPriority `form:"priority"`
	SortBy   string       `form:"sort_by"`
	SortDesc bool         `form:"sort_desc"`
}

// TaskResponse represents a task response.
type TaskResponse struct {
	ID           string       `json:"id"`
	UserID       string       `json:"user_id"`
	Name         string       `json:"name"`
	Description  string       `json:"description"`
	Priority     TaskPriority `json:"priority"`
	Status       TaskStatus   `json:"status"`
	DockerConfig DockerConfig `json:"docker_config"`
	InputData    InputData    `json:"input_data"`
	NodeID       *string      `json:"node_id"`
	NodeName     string       `json:"node_name"`
	PointsCost   int64        `json:"points_cost"`
	PointsReward int64        `json:"points_reward"`
	ScheduledAt  *time.Time   `json:"scheduled_at"`
	StartedAt    *time.Time   `json:"started_at"`
	FinishedAt   *time.Time   `json:"finished_at"`
	CreatedAt    time.Time    `json:"created_at"`
}
