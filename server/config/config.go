// Package config provides configuration loading and management for GridShare server.
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// Config holds all configuration for the GridShare server.
type Config struct {
	Server   ServerConfig   `yaml:"server"`
	Database DatabaseConfig `yaml:"database"`
	Redis    RedisConfig    `yaml:"redis"`
	JWT      JWTConfig      `yaml:"jwt"`
	Log      LogConfig      `yaml:"log"`
	CORS     CORSConfig    `yaml:"cors"`
	RateLimit RateLimitConfig `yaml:"rate_limit"`
	Docker   DockerConfig   `yaml:"docker"`
	Task     TaskConfig     `yaml:"task"`
	Heartbeat HeartbeatConfig `yaml:"heartbeat"`
	Points   PointsConfig   `yaml:"points"`
}

// ServerConfig holds HTTP server configuration.
type ServerConfig struct {
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
	Mode string `yaml:"mode"` // debug, release
}

// DatabaseConfig holds PostgreSQL configuration.
type DatabaseConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	Name     string `yaml:"name"`
	SSLMode  string `yaml:"sslmode"`
}

// RedisConfig holds Redis configuration.
type RedisConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	Password string `yaml:"password"`
	DB       int    `yaml:"db"`
}

// JWTConfig holds JWT configuration.
type JWTConfig struct {
	Secret          string `yaml:"secret"`
	AccessExpiry   string `yaml:"access_expiry"`
	RefreshExpiry  string `yaml:"refresh_expiry"`
}

// LogConfig holds logging configuration.
type LogConfig struct {
	Level  string `yaml:"level"`
	Format string `yaml:"format"` // json, text
	File   string `yaml:"file"`
}

// CORSConfig holds CORS configuration.
type CORSConfig struct {
	AllowedOrigins []string `yaml:"allowed_origins"`
	AllowedMethods []string `yaml:"allowed_methods"`
	AllowedHeaders []string `yaml:"allowed_headers"`
}

// RateLimitConfig holds rate limiting configuration.
type RateLimitConfig struct {
	Enabled            bool `yaml:"enabled"`
	RequestsPerMinute  int  `yaml:"requests_per_minute"`
}

// DockerConfig holds Docker configuration.
type DockerConfig struct {
	Host     string `yaml:"host"`
	Runtime  string `yaml:"runtime"` // runc, runsc
}

// TaskConfig holds task configuration.
type TaskConfig struct {
	TimeoutDefault int `yaml:"timeout_default"` // seconds
	MaxRetries    int `yaml:"max_retries"`
}

// HeartbeatConfig holds heartbeat configuration.
type HeartbeatConfig struct {
	Interval int `yaml:"interval"` // seconds
	Timeout  int `yaml:"timeout"`  // seconds
}

// PointsConfig holds points system configuration.
type PointsConfig struct {
	ReferralBonus int64 `yaml:"referral_bonus"`
	MinTopUp      int64 `yaml:"min_topup"`
}

// Load loads configuration from file and environment variables.
func Load() (*Config, error) {
	cfg := &Config{}

	// Load from config.yaml if exists
	if err := loadFromFile(cfg); err != nil {
		// Config file is optional
		if !os.IsNotExist(err) {
			return nil, fmt.Errorf("failed to load config file: %w", err)
		}
	}

	// Override with environment variables
	loadFromEnv(cfg)

	// Set defaults
	setDefaults(cfg)

	// Validate
	if err := validate(cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}

// loadFromFile loads configuration from config.yaml.
func loadFromFile(cfg *Config) error {
	data, err := os.ReadFile("config.yaml")
	if err != nil {
		return err
	}

	if err := yaml.Unmarshal(data, cfg); err != nil {
		return fmt.Errorf("failed to parse config file: %w", err)
	}

	return nil
}

// loadFromEnv loads configuration from environment variables.
func loadFromEnv(cfg *Config) {
	prefix := "GRIDSHARE_"

	// Server
	if v := os.Getenv(prefix + "SERVER_HOST"); v != "" {
		cfg.Server.Host = v
	}
	if v := os.Getenv(prefix + "SERVER_PORT"); v != "" {
		if port, err := strconv.Atoi(v); err == nil {
			cfg.Server.Port = port
		}
	}

	// Database
	if v := os.Getenv(prefix + "DB_HOST"); v != "" {
		cfg.Database.Host = v
	}
	if v := os.Getenv(prefix + "DB_PORT"); v != "" {
		if port, err := strconv.Atoi(v); err == nil {
			cfg.Database.Port = port
		}
	}
	if v := os.Getenv(prefix + "DB_USER"); v != "" {
		cfg.Database.User = v
	}
	if v := os.Getenv(prefix + "DB_PASSWORD"); v != "" {
		cfg.Database.Password = v
	}
	if v := os.Getenv(prefix + "DB_NAME"); v != "" {
		cfg.Database.Name = v
	}
	if v := os.Getenv(prefix + "DB_SSLMODE"); v != "" {
		cfg.Database.SSLMode = v
	}

	// Redis
	if v := os.Getenv(prefix + "REDIS_HOST"); v != "" {
		cfg.Redis.Host = v
	}
	if v := os.Getenv(prefix + "REDIS_PORT"); v != "" {
		if port, err := strconv.Atoi(v); err == nil {
			cfg.Redis.Port = port
		}
	}
	if v := os.Getenv(prefix + "REDIS_PASSWORD"); v != "" {
		cfg.Redis.Password = v
	}
	if v := os.Getenv(prefix + "REDIS_DB"); v != "" {
		if db, err := strconv.Atoi(v); err == nil {
			cfg.Redis.DB = db
		}
	}

	// JWT
	if v := os.Getenv(prefix + "JWT_SECRET"); v != "" {
		cfg.JWT.Secret = v
	}
	if v := os.Getenv(prefix + "JWT_ACCESS_EXPIRY"); v != "" {
		cfg.JWT.AccessExpiry = v
	}
	if v := os.Getenv(prefix + "JWT_REFRESH_EXPIRY"); v != "" {
		cfg.JWT.RefreshExpiry = v
	}

	// Docker
	if v := os.Getenv(prefix + "DOCKER_HOST"); v != "" {
		cfg.Docker.Host = v
	}
	if v := os.Getenv(prefix + "DOCKER_RUNTIME"); v != "" {
		cfg.Docker.Runtime = v
	}

	// Task
	if v := os.Getenv(prefix + "TASK_TIMEOUT_DEFAULT"); v != "" {
		if timeout, err := strconv.Atoi(v); err == nil {
			cfg.Task.TimeoutDefault = timeout
		}
	}

	// Heartbeat
	if v := os.Getenv(prefix + "HEARTBEAT_INTERVAL"); v != "" {
		if interval, err := strconv.Atoi(v); err == nil {
			cfg.Heartbeat.Interval = interval
		}
	}
	if v := os.Getenv(prefix + "HEARTBEAT_TIMEOUT"); v != "" {
		if timeout, err := strconv.Atoi(v); err == nil {
			cfg.Heartbeat.Timeout = timeout
		}
	}

	// Log
	if v := os.Getenv(prefix + "LOG_LEVEL"); v != "" {
		cfg.Log.Level = v
	}
	if v := os.Getenv(prefix + "LOG_FORMAT"); v != "" {
		cfg.Log.Format = v
	}
	if v := os.Getenv(prefix + "LOG_FILE"); v != "" {
		cfg.Log.File = v
	}

	// CORS
	if v := os.Getenv(prefix + "CORS_ALLOWED_ORIGINS"); v != "" {
		cfg.CORS.AllowedOrigins = strings.Split(v, ",")
	}

	// Rate Limit
	if v := os.Getenv(prefix + "RATE_LIMIT_ENABLED"); v != "" {
		cfg.RateLimit.Enabled = v == "true"
	}
	if v := os.Getenv(prefix + "RATE_LIMIT_REQUESTS_PER_MINUTE"); v != "" {
		if rpm, err := strconv.Atoi(v); err == nil {
			cfg.RateLimit.RequestsPerMinute = rpm
		}
	}

	// Points
	if v := os.Getenv(prefix + "POINTS_REFERRAL_BONUS"); v != "" {
		if bonus, err := strconv.ParseInt(v, 10, 64); err == nil {
			cfg.Points.ReferralBonus = bonus
		}
	}
	if v := os.Getenv(prefix + "POINTS_MIN_TOPUP"); v != "" {
		if min, err := strconv.ParseInt(v, 10, 64); err == nil {
			cfg.Points.MinTopUp = min
		}
	}
}

// setDefaults sets default values for configuration.
func setDefaults(cfg *Config) {
	if cfg.Server.Host == "" {
		cfg.Server.Host = "0.0.0.0"
	}
	if cfg.Server.Port == 0 {
		cfg.Server.Port = 8080
	}
	if cfg.Server.Mode == "" {
		cfg.Server.Mode = "debug"
	}

	if cfg.Database.Host == "" {
		cfg.Database.Host = "localhost"
	}
	if cfg.Database.Port == 0 {
		cfg.Database.Port = 5432
	}
	if cfg.Database.User == "" {
		cfg.Database.User = "gridshare"
	}
	if cfg.Database.Name == "" {
		cfg.Database.Name = "gridshare"
	}
	if cfg.Database.SSLMode == "" {
		cfg.Database.SSLMode = "disable"
	}

	if cfg.Redis.Host == "" {
		cfg.Redis.Host = "localhost"
	}
	if cfg.Redis.Port == 0 {
		cfg.Redis.Port = 6379
	}

	if cfg.JWT.AccessExpiry == "" {
		cfg.JWT.AccessExpiry = "24h"
	}
	if cfg.JWT.RefreshExpiry == "" {
		cfg.JWT.RefreshExpiry = "168h"
	}

	if cfg.Log.Level == "" {
		cfg.Log.Level = "info"
	}
	if cfg.Log.Format == "" {
		cfg.Log.Format = "json"
	}

	if cfg.Docker.Host == "" {
		cfg.Docker.Host = "unix:///var/run/docker.sock"
	}
	if cfg.Docker.Runtime == "" {
		cfg.Docker.Runtime = "runc"
	}

	if cfg.Task.TimeoutDefault == 0 {
		cfg.Task.TimeoutDefault = 3600
	}
	if cfg.Task.MaxRetries == 0 {
		cfg.Task.MaxRetries = 3
	}

	if cfg.Heartbeat.Interval == 0 {
		cfg.Heartbeat.Interval = 30
	}
	if cfg.Heartbeat.Timeout == 0 {
		cfg.Heartbeat.Timeout = 90
	}

	if len(cfg.CORS.AllowedOrigins) == 0 {
		cfg.CORS.AllowedOrigins = []string{"http://localhost:3000", "http://localhost:5173"}
	}
	if len(cfg.CORS.AllowedMethods) == 0 {
		cfg.CORS.AllowedMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	}
	if len(cfg.CORS.AllowedHeaders) == 0 {
		cfg.CORS.AllowedHeaders = []string{"Authorization", "Content-Type"}
	}

	if cfg.RateLimit.RequestsPerMinute == 0 {
		cfg.RateLimit.RequestsPerMinute = 100
	}

	if cfg.Points.ReferralBonus == 0 {
		cfg.Points.ReferralBonus = 100
	}
	if cfg.Points.MinTopUp == 0 {
		cfg.Points.MinTopUp = 500
	}
}

// validate validates the configuration.
func validate(cfg *Config) error {
	if cfg.JWT.Secret == "" {
		return fmt.Errorf("JWT secret is required")
	}
	return nil
}
