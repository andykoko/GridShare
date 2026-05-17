// Package task provides task management service for GridShare.
package task

import (
	"errors"
	"time"

	"gorm.io/gorm"
)

// Service provides task management services.
type Service struct {
	repo *Repository
}

// NewService creates a new task service.
func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// Submit submits a new task.
func (s *Service) Submit(userID string, req *SubmitTaskRequest) (*Task, error) {
	// Set defaults
	priority := req.Priority
	if priority == "" {
		priority = TaskPriorityNormal
	}

	// Set Docker config defaults
	dockerConfig := req.Docker
	if dockerConfig.Tag == "" {
		dockerConfig.Tag = "latest"
	}
	if dockerConfig.Timeout == 0 {
		dockerConfig.Timeout = 3600
	}
	if dockerConfig.NetworkMode == "" {
		dockerConfig.NetworkMode = "none"
	}

	// Calculate points cost
	pointsCost := s.calculatePointsCost(&dockerConfig)

	task := &Task{
		UserID:       userID,
		Name:         req.Name,
		Description:  req.Description,
		Priority:     priority,
		Status:       TaskStatusPending,
		DockerConfig: dockerConfig,
		InputData:    req.InputData,
		PointsCost:   pointsCost,
		PointsReward: int64(float64(pointsCost) * 0.9), // 90% goes to provider
	}

	if task.InputData == nil {
		task.InputData = make(InputData)
	}

	if err := s.repo.Create(task); err != nil {
		return nil, err
	}

	return task, nil
}

// GetByID gets a task by ID.
func (s *Service) GetByID(id string) (*Task, error) {
	return s.repo.FindByID(id)
}

// GetByUserID gets tasks for a user with pagination and filters.
func (s *Service) GetByUserID(userID string, req *TaskListRequest) ([]Task, int64, error) {
	page := req.Page
	if page < 1 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	return s.repo.FindByUserID(userID, req.Status, req.Priority, offset, pageSize, req.SortBy, req.SortDesc)
}

// GetAll gets all tasks with pagination (admin).
func (s *Service) GetAll(page, pageSize int, status TaskStatus) ([]Task, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	return s.repo.FindAll(status, offset, pageSize)
}

// Cancel cancels a task.
func (s *Service) Cancel(id string, userID string) error {
	task, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	// Check ownership
	if task.UserID != userID {
		return errors.New("unauthorized: task does not belong to user")
	}

	// Check if task can be cancelled
	if task.Status != TaskStatusPending && task.Status != TaskStatusScheduled {
		return errors.New("task cannot be cancelled in current status")
	}

	return s.repo.UpdateStatus(id, TaskStatusCancelled)
}

// Delete deletes a task.
func (s *Service) Delete(id string, userID string) error {
	task, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	// Check ownership
	if task.UserID != userID {
		return errors.New("unauthorized: task does not belong to user")
	}

	// Check if task can be deleted
	if task.Status == TaskStatusRunning {
		return errors.New("running tasks cannot be deleted")
	}

	return s.repo.Delete(id)
}

// Retry retries a failed task.
func (s *Service) Retry(id string, userID string) (*Task, error) {
	task, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	// Check ownership
	if task.UserID != userID {
		return nil, errors.New("unauthorized: task does not belong to user")
	}

	// Check if task can be retried
	if task.Status != TaskStatusFailed && task.Status != TaskStatusTimeout {
		return nil, errors.New("only failed or timed out tasks can be retried")
	}

	// Reset task status
	task.Status = TaskStatusPending
	task.NodeID = nil
	task.ResultID = nil
	task.ScheduledAt = nil
	task.StartedAt = nil
	task.FinishedAt = nil

	if err := s.repo.Update(task); err != nil {
		return nil, err
	}

	return task, nil
}

// SubmitResult submits the result of a task.
func (s *Service) SubmitResult(taskID string, result *TaskResult) error {
	// Create result
	if err := s.repo.CreateResult(result); err != nil {
		return err
	}

	// Update task
	task, err := s.repo.FindByID(taskID)
	if err != nil {
		return err
	}

	now := time.Now()
	task.Status = TaskStatusSuccess
	if result.ExitCode != 0 {
		task.Status = TaskStatusFailed
	}
	task.FinishedAt = &now
	task.ResultID = &result.ID

	return s.repo.Update(task)
}

// GetResult gets the result of a task.
func (s *Service) GetResult(taskID string) (*TaskResult, error) {
	return s.repo.FindResultByTaskID(taskID)
}

// CheckOwnership checks if a task belongs to a user.
func (s *Service) CheckOwnership(taskID, userID string) (bool, error) {
	return s.repo.CheckOwnership(taskID, userID)
}

// calculatePointsCost calculates the points cost for a task based on resource requirements.
func (s *Service) calculatePointsCost(docker *DockerConfig) int64 {
	// Base cost: CPU cores * 10 + Memory (GB) * 5 + GPU * 50
	cpuCost := int64(docker.Resources.CPU * 10)
	memoryGB := docker.Resources.Memory / 1024
	memoryCost := int64(memoryGB * 5)
	gpuCost := int64(docker.Resources.GPU) * 50

	// Timeout factor: longer tasks cost more
	timeoutMinutes := docker.Timeout / 60
	timeoutFactor := 1.0
	if timeoutMinutes > 60 {
		timeoutFactor = float64(timeoutMinutes) / 60.0
	}

	total := int64(float64(cpuCost+memoryCost+gpuCost) * timeoutFactor)
	if total < 1 {
		total = 1
	}

	return total
}
