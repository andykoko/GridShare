// Package auth provides JWT middleware for GridShare.
package auth

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// JWTClaims represents the JWT claims.
type JWTClaims struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	Role     string `json:"role"`
	jwt.RegisteredClaims
}

// JWTAuthMiddleware creates a JWT authentication middleware.
func JWTAuthMiddleware(authService *AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get token from header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    1001,
				"data":    nil,
				"message": "Authorization header required",
			})
			c.Abort()
			return
		}

		// Parse Bearer token
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    1001,
				"data":    nil,
				"message": "Invalid authorization header format",
			})
			c.Abort()
			return
		}

		tokenString := parts[1]

		// Validate token
		claims, err := authService.ValidateToken(tokenString)
		if err != nil {
			if err == ErrExpiredToken {
				c.JSON(http.StatusUnauthorized, gin.H{
					"code":    1002,
					"data":    nil,
					"message": "Token expired",
				})
			} else {
				c.JSON(http.StatusUnauthorized, gin.H{
					"code":    1001,
					"data":    nil,
					"message": "Invalid token",
				})
			}
			c.Abort()
			return
		}

		// Set user info in context
		if userID, ok := claims["user_id"].(string); ok {
			c.Set("user_id", userID)
		}
		if username, ok := claims["username"].(string); ok {
			c.Set("username", username)
		}
		if role, ok := claims["role"].(string); ok {
			c.Set("role", role)
		}

		c.Next()
	}
}

// GetUserID gets the user ID from the context.
func GetUserID(c *gin.Context) string {
	return c.GetString("user_id")
}

// GetUsername gets the username from the context.
func GetUsername(c *gin.Context) string {
	return c.GetString("username")
}

// GetUserRole gets the user role from the context.
func GetUserRole(c *gin.Context) string {
	return c.GetString("role")
}

// RequireRole creates a middleware that requires specific roles.
func RequireRole(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userRole := GetUserRole(c)

		hasRole := false
		for _, role := range roles {
			if userRole == role {
				hasRole = true
				break
			}
		}

		if !hasRole {
			c.JSON(http.StatusForbidden, gin.H{
				"code":    1003,
				"data":    nil,
				"message": "Insufficient permissions",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}
