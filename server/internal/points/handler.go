// Package points provides points management handlers for GridShare.
package points

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/gridshare/server/internal/auth"
)

// Handler handles points-related HTTP requests.
type Handler struct {
	service *Service
}

// NewHandler creates a new points handler.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// GetBalance handles getting a user's points balance.
func (h *Handler) GetBalance(c *gin.Context) {
	userID := c.Param("id")

	balance, err := h.service.GetBalance(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    4002,
			"data":    nil,
			"message": "Failed to get balance: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"data":    balance,
		"message": "Balance retrieved successfully",
	})
}

// GetMyBalance handles getting the current user's points balance.
func (h *Handler) GetMyBalance(c *gin.Context) {
	userID := auth.GetUserID(c)

	balance, err := h.service.GetBalance(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    4002,
			"data":    nil,
			"message": "Failed to get balance: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"data":    balance,
		"message": "Balance retrieved successfully",
	})
}

// GetHistory handles getting a user's points transaction history.
func (h *Handler) GetHistory(c *gin.Context) {
	userID := c.Param("id")

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	req := &PointsHistoryRequest{
		Page:     page,
		PageSize: pageSize,
		Type:     TransactionType(c.Query("type")),
		Status:   TransactionStatus(c.Query("status")),
	}

	transactions, total, err := h.service.GetHistory(userID, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    4002,
			"data":    nil,
			"message": "Failed to get history: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"items":       transactions,
			"total":       total,
			"page":        page,
			"page_size":   pageSize,
			"total_pages": (total + int64(pageSize) - 1) / int64(pageSize),
		},
		"message": "History retrieved successfully",
	})
}

// Transfer handles points transfer between users.
func (h *Handler) Transfer(c *gin.Context) {
	userID := auth.GetUserID(c)

	var req TransferRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    4001,
			"data":    nil,
			"message": "Invalid request: " + err.Error(),
		})
		return
	}

	tx, err := h.service.Transfer(userID, &req)
	if err != nil {
		if err.Error() == "insufficient balance" {
			c.JSON(http.StatusBadRequest, gin.H{
				"code":    4001,
				"data":    nil,
				"message": "Insufficient balance",
			})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{
				"code":    4002,
				"data":    nil,
				"message": "Failed to transfer: " + err.Error(),
			})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"data":    tx,
		"message": "Points transferred successfully",
	})
}
