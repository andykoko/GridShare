// Package api provides API route definitions for GridShare server.
package api

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/gridshare/server/config"
	"github.com/gridshare/server/internal/auth"
	"github.com/gridshare/server/internal/execution"
	"github.com/gridshare/server/internal/middleware"
	"github.com/gridshare/server/internal/node"
	"github.com/gridshare/server/internal/points"
	"github.com/gridshare/server/internal/task"
	"github.com/gridshare/server/internal/websocket"
)

// RegisterRoutes registers all API routes.
func RegisterRoutes(router *gin.RouterGroup, db *gorm.DB, rdb *redis.Client, wsHub *websocket.Hub, cfg *config.Config, logger *zap.Logger) {
	// Initialize services
	authService := auth.NewAuthService(db, cfg.JWT.Secret, 24*time.Hour, 168*time.Hour)
	nodeRepo := node.NewRepository(db)
	nodeService := node.NewService(nodeRepo)
	taskRepo := task.NewRepository(db)
	taskService := task.NewService(taskRepo)
	taskScheduler := task.NewScheduler(taskRepo, nodeService, rdb, logger)
	pointsRepo := points.NewRepository(db)
	pointsService := points.NewService(pointsRepo, logger)

	// Start task scheduler
	taskScheduler.Start()

	// Initialize handlers
	authHandler := NewAuthHandler(authService)
	nodeHandler := node.NewHandler(nodeService)
	taskHandler := task.NewHandler(taskService)
	pointsHandler := points.NewHandler(pointsService)
	adminHandler := NewAdminHandler(db, rdb, logger)

	// Docker manager (optional, may fail if Docker not available)
	dockerManager, err := execution.NewDockerManager(cfg.Docker.Host, cfg.Docker.Runtime, logger)
	if err != nil {
		logger.Warn("Docker manager not available", zap.Error(err))
	}
	var executionHandler *execution.Handler
	if dockerManager != nil {
		executionService := execution.NewService(dockerManager, logger)
		executionHandler = execution.NewHandler(executionService)
	}

	// Auth routes (public)
	authGroup := router.Group("/auth")
	{
		authGroup.POST("/register", authHandler.Register)
		authGroup.POST("/login", authHandler.Login)
		authGroup.POST("/refresh", authHandler.Refresh)
	}

	// Protected routes (require authentication)
	protected := router.Group("")
	protected.Use(middleware.AuthMiddleware(cfg.JWT.Secret))
	{
		// Auth (authenticated)
		protected.GET("/auth/me", authHandler.GetMe)

		// Nodes
		nodeGroup := protected.Group("/nodes")
		{
			nodeGroup.POST("/register", nodeHandler.Register)
			nodeGroup.GET("", nodeHandler.GetByUserID)
			nodeGroup.GET("/:id", nodeHandler.GetByID)
			nodeGroup.PUT("/:id/status", nodeHandler.UpdateStatus)
			nodeGroup.PUT("/:id/heartbeat", nodeHandler.Heartbeat)
			nodeGroup.DELETE("/:id", nodeHandler.Delete)
			nodeGroup.GET("/:id/stats", nodeHandler.GetStats)
		}

		// Tasks
		taskGroup := protected.Group("/tasks")
		{
			taskGroup.POST("", taskHandler.Submit)
			taskGroup.GET("", taskHandler.List)
			taskGroup.GET("/:id", taskHandler.GetByID)
			taskGroup.PUT("/:id/cancel", taskHandler.Cancel)
			taskGroup.DELETE("/:id", taskHandler.Delete)
			taskGroup.POST("/:id/retry", taskHandler.Retry)
			taskGroup.GET("/:id/logs", taskHandler.GetLogs)
		}

		// Points
		pointsGroup := protected.Group("/users")
		{
			pointsGroup.GET("/:id/points", pointsHandler.GetBalance)
			pointsGroup.GET("/:id/points/history", pointsHandler.GetHistory)
		}

		pointsTransferGroup := protected.Group("/points")
		{
			pointsTransferGroup.POST("/transfer", pointsHandler.Transfer)
		}

		// Execution (optional)
		if executionHandler != nil {
			execGroup := protected.Group("/execution")
			{
				execGroup.POST("/:id/execute", executionHandler.ExecuteTask)
				execGroup.GET("/:id/logs", executionHandler.GetLogs)
				execGroup.POST("/:id/stop", executionHandler.Stop)
			}
		}
	}

	// Admin routes (require admin role)
	admin := router.Group("/admin")
	admin.Use(middleware.AuthMiddleware(cfg.JWT.Secret))
	admin.Use(middleware.RequireRole("admin"))
	{
		admin.GET("/nodes", nodeHandler.GetAll)
		admin.PUT("/nodes/:id/disable", nodeHandler.Disable)
		admin.GET("/tasks", taskHandler.GetAll)
		admin.GET("/stats", adminHandler.GetStats)
}
}

// AuthHandler handles authentication HTTP requests.
type AuthHandler struct {
	authService *auth.AuthService
}

// NewAuthHandler creates a new auth handler.
func NewAuthHandler(authService *auth.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

// Register handles user registration.
func (h *AuthHandler) Register(c *gin.Context) {
	var req auth.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{
			"code":    1001,
			"data":    nil,
			"message": "Invalid request: " + err.Error(),
		})
		return
	}

	user, err := h.authService.Register(&req)
	if err != nil {
		if err == auth.ErrUserAlreadyExists {
			c.JSON(409, gin.H{
				"code":    1001,
				"data":    nil,
				"message": "User already exists",
			})
		} else {
			c.JSON(500, gin.H{
				"code":    1001,
				"data":    nil,
				"message": "Failed to register: " + err.Error(),
			})
		}
		return
	}

	c.JSON(201, gin.H{
		"code":    0,
		"data":    user,
		"message": "User registered successfully",
	})
}

// Login handles user login.
func (h *AuthHandler) Login(c *gin.Context) {
	var req auth.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{
			"code":    1001,
			"data":    nil,
			"message": "Invalid request: " + err.Error(),
		})
		return
	}

	resp, err := h.authService.Login(&req)
	if err != nil {
		if err == auth.ErrInvalidCredentials {
			c.JSON(401, gin.H{
				"code":    1001,
				"data":    nil,
				"message": "Invalid credentials",
			})
		} else {
			c.JSON(500, gin.H{
				"code":    1001,
				"data":    nil,
				"message": "Failed to login: " + err.Error(),
			})
		}
		return
	}

	c.JSON(200, gin.H{
		"code":    0,
		"data":    resp,
		"message": "Login successful",
	})
}

// Refresh handles token refresh.
func (h *AuthHandler) Refresh(c *gin.Context) {
	var req auth.RefreshTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{
			"code":    1001,
			"data":    nil,
			"message": "Invalid request: " + err.Error(),
		})
		return
	}

	resp, err := h.authService.RefreshTokens(req.RefreshToken)
	if err != nil {
		c.JSON(401, gin.H{
			"code":    1001,
			"data":    nil,
			"message": "Invalid refresh token",
		})
		return
	}

	c.JSON(200, gin.H{
		"code":    0,
		"data":    resp,
		"message": "Token refreshed successfully",
	})
}

// GetMe handles getting the current user's info.
func (h *AuthHandler) GetMe(c *gin.Context) {
	userID, _ := c.Get("user_id")
	user, err := h.authService.GetUserByID(userID.(string))
	if err != nil {
		c.JSON(404, gin.H{
			"code":    1001,
			"data":    nil,
			"message": "User not found",
		})
		return
	}

	c.JSON(200, gin.H{
		"code":    0,
		"data":    user,
		"message": "User info retrieved successfully",
	})
}

// AdminHandler handles admin HTTP requests.
type AdminHandler struct {
	db     *gorm.DB
	rdb    *redis.Client
	logger *zap.Logger
}

// NewAdminHandler creates a new admin handler.
func NewAdminHandler(db *gorm.DB, rdb *redis.Client, logger *zap.Logger) *AdminHandler {
	return &AdminHandler{db: db, rdb: rdb, logger: logger}
}

// GetStats handles getting platform statistics.
func (h *AdminHandler) GetStats(c *gin.Context) {
	var userCount, nodeCount, taskCount int64
	h.db.Table("users").Count(&userCount)
	h.db.Table("nodes").Count(&nodeCount)
	h.db.Table("tasks").Count(&taskCount)

	c.JSON(200, gin.H{
		"code": 0,
		"data": gin.H{
			"total_users":   userCount,
			"total_nodes":   nodeCount,
			"total_tasks":   taskCount,
			"online_nodes":  0,
		},
		"message": "Platform stats retrieved successfully",
	})
}
