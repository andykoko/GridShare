// Package task provides task management handlers for GridShare.
package task

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/gridshare/server/internal/auth"
)

// Handler handles task-related HTTP requests.
type Handler struct {
	service *Service
}

// NewHandler creates a new task handler.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// Submit handles task submission.
func (h *Handler) Submit(c *gin.Context) {
	userID := auth.GetUserID(c)

	var req SubmitTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    3001,
			"data":    nil,
			"message": "Invalid request: " + err.Error(),
		})
		return
	}

	task, err := h.service.Submit(userID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    3002,
			"data":    nil,
			"message": "Failed to submit task: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"id":                    task.ID,
			"status":                task.Status,
			"points_cost":          task.PointsCost,
			"estimated_wait_seconds": 300,
		},
		"message": "Task submitted successfully, waiting for scheduling",
	})
}

// GetByID handles getting a task by ID.
func (h *Handler) GetByID(c *gin.Context) {
	id := c.Param("id")

	task, err := h.service.GetByID(id)
	if err != nil {
		if errors.Is(err, ErrTaskNotFound) {
			c.JSON(http.StatusNotFound, gin.H{
				"code":    3001,
				"data":    nil,
				"message": "Task not found",
			})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{
				"code":    3002,
				"data":    nil,
				"message": "Failed to get task: " + err.Error(),
			})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"data":    task,
		"message": "Task retrieved successfully",
	})
}

// List handles listing tasks.
func (h *Handler) List(c *gin.Context) {
	userID := auth.GetUserID(c)

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	var req TaskListRequest
	req.Page = page
	req.PageSize = pageSize
	req.Status = TaskStatus(c.Query("status"))
	req.Priority = TaskPriority(c.Query("priority"))
	req.SortBy = c.DefaultQuery("sort_by", "created_at")
	req.SortDesc = c.DefaultQuery("sort_desc", "true") == "true"

	tasks, total, err := h.service.GetByUserID(userID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    3002,
			"data":    nil,
			"message": "Failed to list tasks: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"items":       tasks,
			"total":       total,
			"page":        page,
			"page_size":   pageSize,
			"total_pages": (total + int64(pageSize) - 1) / int64(pageSize),
		},
		"message": "Tasks retrieved successfully",
	})
}

// Cancel handles cancelling a task.
func (h *Handler) Cancel(c *gin.Context) {
	id := c.Param("id")
	userID := auth.GetUserID(c)

	if err := h.service.Cancel(id, userID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    3002,
			"data":    nil,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"data":    nil,
		"message": "Task cancelled successfully",
	})
}

// Delete handles deleting a task.
func (h *Handler) Delete(c *gin.Context) {
	id := c.Param("id")
	userID := auth.GetUserID(c)

	if err := h.service.Delete(id, userID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    3002,
			"data":    nil,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"data":    nil,
		"message": "Task deleted successfully",
	})
}

// Retry handles retrying a failed task.
func (h *Handler) Retry(c *gin.Context) {
	id := c.Param("id")
	userID := auth.GetUserID(c)

	task, err := h.service.Retry(id, userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    3002,
			"data":    nil,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"data":    task,
		"message": "Task retried successfully",
	})
}

// GetLogs handles getting task logs.
func (h *Handler) GetLogs(c *gin.Context) {
	id := c.Param("id")

	result, err := h.service.GetResult(id)
	if err != nil {
		if errors.Is(err, ErrTaskNotFound) {
			c.JSON(http.StatusNotFound, gin.H{
				"code":    3001,
				"data":    nil,
				"message": "Task result not found",
			})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{
				"code":    3002,
				"data":    nil,
				"message": "Failed to get task logs: " + err.Error(),
			})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"data":    result,
		"message": "Task logs retrieved successfully",
	})
}

// GetAll handles listing all tasks (admin).
func (h *Handler) GetAll(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	status := TaskStatus(c.Query("status"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	tasks, total, err := h.service.GetAll(page, pageSize, status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    3002,
			"data":    nil,
			"message": "Failed to list tasks: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"items":       tasks,
			"total":       total,
			"page":        page,
			"page_size":   pageSize,
			"total_pages": (total + int64(pageSize) - 1) / int64(pageSize),
		},
		"message": "Tasks retrieved successfully",
	})
}
