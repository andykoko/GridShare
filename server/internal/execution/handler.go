// Package execution provides execution management handlers for GridShare.
package execution

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Handler handles execution-related HTTP requests.
type Handler struct {
	service *Service
}

// NewHandler creates a new execution handler.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// ExecuteTask handles task execution requests from nodes.
func (h *Handler) ExecuteTask(c *gin.Context) {
	taskID := c.Param("id")

	var req struct {
		Image       string            `json:"image" binding:"required"`
		Tag         string            `json:"tag"`
		Command     []string          `json:"command"`
		Env         map[string]string `json:"env"`
		Timeout     int               `json:"timeout"`
		NetworkMode string            `json:"network_mode"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    3001,
			"data":    nil,
			"message": "Invalid request: " + err.Error(),
		})
		return
	}

	// Convert env map to slice
	envSlice := make([]string, 0, len(req.Env))
	for k, v := range req.Env {
		envSlice = append(envSlice, k+"="+v)
	}

	config := ContainerConfig{
		Command:     req.Command,
		Env:         envSlice,
		Timeout:     req.Timeout,
		NetworkMode: req.NetworkMode,
		ReadOnlyFS:  true,
	}

	image := req.Image
	if req.Tag != "" {
		image = image + ":" + req.Tag
	} else {
		image = image + ":latest"
	}

	result, err := h.service.ExecuteTask(c.Request.Context(), taskID, config, image)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    5001,
			"data":    nil,
			"message": "Failed to execute task: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"data":    result,
		"message": "Task executed successfully",
	})
}

// GetLogs handles getting task logs.
func (h *Handler) GetLogs(c *gin.Context) {
	containerID := c.Param("id")

	logs, err := h.service.GetTaskLogs(c.Request.Context(), containerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    5001,
			"data":    nil,
			"message": "Failed to get logs: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"data":    gin.H{"logs": logs},
		"message": "Logs retrieved successfully",
	})
}

// Stop handles stopping a task.
func (h *Handler) Stop(c *gin.Context) {
	containerID := c.Param("id")

	if err := h.service.StopTask(c.Request.Context(), containerID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    5001,
			"data":    nil,
			"message": "Failed to stop task: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"data":    nil,
		"message": "Task stopped successfully",
	})
}
