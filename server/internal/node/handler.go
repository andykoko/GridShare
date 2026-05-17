// Package node provides node management handlers for GridShare.
package node

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/gridshare/server/internal/auth"
)

// Handler handles node-related HTTP requests.
type Handler struct {
	service *Service
}

// NewHandler creates a new node handler.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// Register handles node registration.
func (h *Handler) Register(c *gin.Context) {
	userID := auth.GetUserID(c)

	var req RegisterNodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    3001,
			"data":    nil,
			"message": "Invalid request: " + err.Error(),
		})
		return
	}

	node, err := h.service.Register(userID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    3002,
			"data":    nil,
			"message": "Failed to register node: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"data":    node,
		"message": "Node registered successfully",
	})
}

// GetByID handles getting a node by ID.
func (h *Handler) GetByID(c *gin.Context) {
	id := c.Param("id")

	node, err := h.service.GetByID(id)
	if err != nil {
		if errors.Is(err, ErrNodeNotFound) {
			c.JSON(http.StatusNotFound, gin.H{
				"code":    3001,
				"data":    nil,
				"message": "Node not found",
			})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{
				"code":    3002,
				"data":    nil,
				"message": "Failed to get node: " + err.Error(),
			})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"data":    node,
		"message": "Node retrieved successfully",
	})
}

// GetByUserID handles getting all nodes for current user.
func (h *Handler) GetByUserID(c *gin.Context) {
	userID := auth.GetUserID(c)

	nodes, err := h.service.GetByUserID(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    3002,
			"data":    nil,
			"message": "Failed to get nodes: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"data":    nodes,
		"message": "Nodes retrieved successfully",
	})
}

// UpdateStatus handles updating a node's status.
func (h *Handler) UpdateStatus(c *gin.Context) {
	id := c.Param("id")
	userID := auth.GetUserID(c)

	// Check ownership
	owns, err := h.service.CheckOwnership(id, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    3002,
			"data":    nil,
			"message": "Failed to check ownership: " + err.Error(),
		})
		return
	}
	if !owns {
		c.JSON(http.StatusForbidden, gin.H{
			"code":    3003,
			"data":    nil,
			"message": "You don't have permission to update this node",
		})
		return
	}

	var req UpdateNodeStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    3001,
			"data":    nil,
			"message": "Invalid request: " + err.Error(),
		})
		return
	}

	if err := h.service.UpdateStatus(id, req.Status); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    3002,
			"data":    nil,
			"message": "Failed to update node status: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"data":    nil,
		"message": "Node status updated successfully",
	})
}

// Heartbeat handles node heartbeat.
func (h *Handler) Heartbeat(c *gin.Context) {
	id := c.Param("id")

	var req HeartbeatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    3001,
			"data":    nil,
			"message": "Invalid request: " + err.Error(),
		})
		return
	}

	result, err := h.service.ProcessHeartbeat(id, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    3002,
			"data":    nil,
			"message": "Failed to process heartbeat: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"data":    result,
		"message": "Heartbeat processed successfully",
	})
}

// Delete handles deleting a node.
func (h *Handler) Delete(c *gin.Context) {
	id := c.Param("id")
	userID := auth.GetUserID(c)

	// Check ownership
	owns, err := h.service.CheckOwnership(id, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    3002,
			"data":    nil,
			"message": "Failed to check ownership: " + err.Error(),
		})
		return
	}
	if !owns {
		c.JSON(http.StatusForbidden, gin.H{
			"code":    3003,
			"data":    nil,
			"message": "You don't have permission to delete this node",
		})
		return
	}

	if err := h.service.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    3002,
			"data":    nil,
			"message": "Failed to delete node: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"data":    nil,
		"message": "Node deleted successfully",
	})
}

// GetStats handles getting node statistics.
func (h *Handler) GetStats(c *gin.Context) {
	id := c.Param("id")

	stats, err := h.service.GetStats(id)
	if err != nil {
		if errors.Is(err, ErrNodeNotFound) {
			c.JSON(http.StatusNotFound, gin.H{
				"code":    3001,
				"data":    nil,
				"message": "Node not found",
			})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{
				"code":    3002,
				"data":    nil,
				"message": "Failed to get node stats: " + err.Error(),
			})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"data":    stats,
		"message": "Node stats retrieved successfully",
	})
}

// GetAll handles getting all nodes (admin).
func (h *Handler) GetAll(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	nodes, total, err := h.service.GetAll(page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    3002,
			"data":    nil,
			"message": "Failed to get nodes: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"items":       nodes,
			"total":       total,
			"page":        page,
			"page_size":   pageSize,
			"total_pages": (total + int64(pageSize) - 1) / int64(pageSize),
		},
		"message": "Nodes retrieved successfully",
	})
}

// Disable handles disabling a node (admin).
func (h *Handler) Disable(c *gin.Context) {
	id := c.Param("id")

	if err := h.service.DisableNode(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    3002,
			"data":    nil,
			"message": "Failed to disable node: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"data":    nil,
		"message": "Node disabled successfully",
	})
}
