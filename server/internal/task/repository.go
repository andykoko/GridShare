// Package task provides task management repository for GridShare.
package task

import (
	"errors"

	"gorm.io/gorm"
)

// ErrTaskNotFound is returned when a task is not found.
var ErrTaskNotFound = errors.New("task not found")

// Repository provides database operations for tasks.
type Repository struct {
	db *gorm.DB
}

// NewRepository creates a new task repository.
func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

// Create creates a new task.
func (r *Repository) Create(task *Task) error {
	return r.db.Create(task).Error
}

// FindByID finds a task by ID.
func (r *Repository) FindByID(id string) (*Task, error) {
	var task Task
	if err := r.db.First(&task, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrTaskNotFound
		}
		return nil, err
	}
	return &task, nil
}

// FindByUserID finds tasks for a user with pagination and filters.
func (r *Repository) FindByUserID(userID string, status TaskStatus, priority TaskPriority, offset, limit int, sortBy string, sortDesc bool) ([]Task, int64, error) {
	var tasks []Task
	var total int64

	query := r.db.Model(&Task{}).Where("user_id = ?", userID)

	if status != "" {
		query = query.Where("status = ?", status)
	}
	if priority != "" {
		query = query.Where("priority = ?", priority)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply sorting
	order := "created_at DESC"
	if sortBy != "" {
		direction := "ASC"
		if sortDesc {
			direction = "DESC"
		}
		order = sortBy + " " + direction
	}

	if err := query.Offset(offset).Limit(limit).Order(order).Find(&tasks).Error; err != nil {
		return nil, 0, err
	}

	return tasks, total, nil
}

// FindAll finds all tasks with pagination (admin).
func (r *Repository) FindAll(status TaskStatus, offset, limit int) ([]Task, int64, error) {
	var tasks []Task
	var total int64

	query := r.db.Model(&Task{})
	if status != "" {
		query = query.Where("status = ?", status)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Offset(offset).Limit(limit).Order("created_at DESC").Find(&tasks).Error; err != nil {
		return nil, 0, err
	}

	return tasks, total, nil
}

// Update updates a task.
func (r *Repository) Update(task *Task) error {
	return r.db.Save(task).Error
}

// UpdateStatus updates a task's status.
func (r *Repository) UpdateStatus(id string, status TaskStatus) error {
	return r.db.Model(&Task{}).Where("id = ?", id).Update("status", status).Error
}

// Delete deletes a task.
func (r *Repository) Delete(id string) error {
	return r.db.Delete(&Task{}, "id = ?", id).Error
}

// FindPendingTasks finds all pending tasks ordered by priority.
func (r *Repository) FindPendingTasks(limit int) ([]Task, error) {
	var tasks []Task
	priorityOrder := "CASE priority WHEN 'urgent' THEN 1 WHEN 'high' THEN 2 WHEN 'normal' THEN 3 WHEN 'low' THEN 4 END"
	if err := r.db.Where("status = ?", TaskStatusPending).
		Order(priorityOrder).
		Limit(limit).
		Find(&tasks).Error; err != nil {
		return nil, err
	}
	return tasks, nil
}

// AssignNode assigns a node to a task.
func (r *Repository) AssignNode(taskID, nodeID string) error {
	return r.db.Model(&Task{}).Where("id = ?", taskID).Updates(map[string]interface{}{
		"node_id":      nodeID,
		"status":       TaskStatusScheduled,
		"scheduled_at": gorm.Expr("NOW()"),
	}).Error
}

// CreateResult creates a task result.
func (r *Repository) CreateResult(result *TaskResult) error {
	return r.db.Create(result).Error
}

// FindResultByTaskID finds a task result by task ID.
func (r *Repository) FindResultByTaskID(taskID string) (*TaskResult, error) {
	var result TaskResult
	if err := r.db.First(&result, "task_id = ?", taskID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrTaskNotFound
		}
		return nil, err
	}
	return &result, nil
}

// FindTimedOutTasks finds tasks that have timed out.
func (r *Repository) FindTimedOutTasks(timeoutSeconds int) ([]Task, error) {
	var tasks []Task
	if err := r.db.Where("status = ? AND started_at < NOW() - INTERVAL '? seconds'", TaskStatusRunning, timeoutSeconds).
		Find(&tasks).Error; err != nil {
		return nil, err
	}
	return tasks, nil
}

// CheckOwnership checks if a task belongs to a user.
func (r *Repository) CheckOwnership(taskID, userID string) (bool, error) {
	var count int64
	if err := r.db.Model(&Task{}).Where("id = ? AND user_id = ?", taskID, userID).Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}
