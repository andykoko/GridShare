// Package main is the entry point of GridShare server.
package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gridshare/server/api"
	"github.com/gridshare/server/config"
	"github.com/gridshare/server/internal/auth"
	"github.com/gridshare/server/internal/middleware"
	"github.com/gridshare/server/internal/node"
	"github.com/gridshare/server/internal/points"
	"github.com/gridshare/server/internal/task"
	"github.com/gridshare/server/internal/websocket"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

// @title GridShare API
// @version 0.1.0
// @description GridShare Distributed Computing Power Sharing Platform API
// @termsOfService http://gridshare.io/terms/
// @contact.name API Support
// @contact.url http://gridshare.io/support
// @contact.email support@gridshare.io
// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html
// @host localhost:8080
// @BasePath /api/v1
func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		panic(fmt.Sprintf("failed to load config: %v", err))
	}

	// Initialize logger
	logger, err := initLogger(cfg)
	if err != nil {
		panic(fmt.Sprintf("failed to init logger: %v", err))
	}
	defer logger.Sync()

	// Initialize database
	db, err := initDatabase(cfg)
	if err != nil {
		logger.Fatal("failed to init database", zap.Error(err))
	}

	// Initialize Redis
	rdb, err := initRedis(cfg)
	if err != nil {
		logger.Fatal("failed to init redis", zap.Error(err))
	}

	// Initialize WebSocket hub
	wsHub := websocket.NewHub(logger)
	go wsHub.Run()

	// Run migrations
	if err := runMigrations(db); err != nil {
		logger.Fatal("failed to run migrations", zap.Error(err))
	}

	// Create Gin router
	router := setupRouter(cfg, db, rdb, wsHub, logger)

	// Start server
	srv := &http.Server{
		Addr:    fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port),
		Handler: router,
	}

	go func() {
		logger.Info("starting server", zap.String("addr", srv.Addr))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("listen", zap.Error(err))
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("shutting down server...")

	// Give outstanding requests 5 seconds to complete
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("server forced to shutdown", zap.Error(err))
	}

	logger.Info("server exited")
}

// initLogger initializes the zap logger.
func initLogger(cfg *config.Config) (*zap.Logger, error) {
	if cfg.Log.Format == "json" {
		return zap.NewProduction()
	}
	return zap.NewDevelopment()
}

// initDatabase initializes the PostgreSQL database connection.
func initDatabase(cfg *config.Config) (*gorm.DB, error) {
	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.User,
		cfg.Database.Password,
		cfg.Database.Name,
		cfg.Database.SSLMode,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	return db, nil
}

// initRedis initializes the Redis client.
func initRedis(cfg *config.Config) (*redis.Client, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", cfg.Redis.Host, cfg.Redis.Port),
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to redis: %w", err)
	}

	return rdb, nil
}

// runMigrations runs database migrations.
func runMigrations(db *gorm.DB) error {
	// Auto-migrate schemas
	models := []interface{}{
		&auth.User{},
		&node.Node{},
		&task.Task{},
		&task.TaskResult{},
		&points.PointsTransaction{},
	}

	for _, model := range models {
		if err := db.AutoMigrate(model); err != nil {
			return fmt.Errorf("failed to migrate model: %w", err)
		}
	}

	return nil
}

// setupRouter sets up the Gin router with all routes and middleware.
func setupRouter(cfg *config.Config, db *gorm.DB, rdb *redis.Client, wsHub *websocket.Hub, logger *zap.Logger) *gin.Engine {
	if cfg.Server.Mode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()

	// Global middleware
	router.Use(middleware.CORS(cfg))
	router.Use(middleware.Logger(logger))
	router.Use(middleware.RateLimit(cfg))
	router.Use(gin.Recovery())

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"code":    0,
			"data":    gin.H{"status": "healthy"},
			"message": "Server is running",
		})
	})

	// API routes
	v1 := router.Group("/api/v1")
	{
		// Register routes from api/router.go
		api.RegisterRoutes(v1, db, rdb, wsHub, cfg, logger)
	}

	// WebSocket routes
	router.GET("/ws/:type/:id", func(c *gin.Context) {
		wsHub.HandleWebSocket(c, db, rdb, cfg)
	})

	return router
}
