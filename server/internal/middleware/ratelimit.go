// Package middleware provides rate limiting middleware for GridShare server.
package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gridshare/server/config"
	"github.com/juju/ratelimit"
)

// RateLimit returns a rate limiting middleware.
func RateLimit(cfg *config.Config) gin.HandlerFunc {
	if !cfg.RateLimit.Enabled {
		return func(c *gin.Context) {
			c.Next()
		}
	}

	// Create a rate limiter bucket per interval
	bucket := ratelimit.NewBucketWithRate(
		float64(cfg.RateLimit.RequestsPerMinute)/60.0,
		int64(cfg.RateLimit.RequestsPerMinute),
	)

	// Per-IP rate limiter
	ipBuckets := make(map[string]*ratelimit.Bucket)
	mu := sync.Mutex{}

	cleanupTicker := time.NewTicker(5 * time.Minute)
	go func() {
		for range cleanupTicker.C {
			mu.Lock()
			ipBuckets = make(map[string]*ratelimit.Bucket)
			mu.Unlock()
		}
	}()

	return func(c *gin.Context) {
		clientIP := c.ClientIP()

		mu.Lock()
		ipBucket, exists := ipBuckets[clientIP]
		if !exists {
			ipBucket = ratelimit.NewBucketWithRate(
				float64(cfg.RateLimit.RequestsPerMinute)/60.0,
				int64(cfg.RateLimit.RequestsPerMinute),
			)
			ipBuckets[clientIP] = ipBucket
		}
		mu.Unlock()

		// Check global rate limit
		if bucket.TakeAvailable(1) == 0 {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"code":    4001,
				"data":    nil,
				"message": "Too many requests, please try again later",
			})
			c.Abort()
			return
		}

		// Check per-IP rate limit
		if ipBucket.TakeAvailable(1) == 0 {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"code":    4001,
				"data":    nil,
				"message": "Too many requests from your IP, please try again later",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}
