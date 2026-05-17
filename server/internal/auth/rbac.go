// Package auth provides role-based access control for GridShare.
package auth

import "github.com/gin-gonic/gin"

// Role-based access control middleware.

// RequireAdmin creates a middleware that requires admin role.
func RequireAdmin() gin.HandlerFunc {
	return RequireRole(string(UserRoleAdmin))
}

// RequireProvider creates a middleware that requires provider role.
func RequireProvider() gin.HandlerFunc {
	return RequireRole(string(UserRoleProvider), string(UserRoleAdmin))
}

// RequireConsumer creates a middleware that requires consumer role.
func RequireConsumer() gin.HandlerFunc {
	return RequireRole(string(UserRoleConsumer), string(UserRoleAdmin))
}

// RequireProviderOrConsumer creates a middleware that requires provider or consumer role.
func RequireProviderOrConsumer() gin.HandlerFunc {
	return RequireRole(string(UserRoleProvider), string(UserRoleConsumer), string(UserRoleAdmin))
}

// Permission represents a permission in the system.
type Permission string

const (
	// Node permissions
	PermissionNodeRegister Permission = "node:register"
	PermissionNodeRead     Permission = "node:read"
	PermissionNodeUpdate   Permission = "node:update"
	PermissionNodeDelete   Permission = "node:delete"

	// Task permissions
	PermissionTaskSubmit  Permission = "task:submit"
	PermissionTaskRead    Permission = "task:read"
	PermissionTaskCancel  Permission = "task:cancel"
	PermissionTaskDelete  Permission = "task:delete"

	// Points permissions
	PermissionPointsRead   Permission = "points:read"
	PermissionPointsTransfer Permission = "points:transfer"

	// Admin permissions
	PermissionAdminRead   Permission = "admin:read"
	PermissionAdminWrite  Permission = "admin:write"
)

// RolePermissions maps roles to their permissions.
var RolePermissions = map[UserRole][]Permission{
	UserRoleConsumer: {
		PermissionTaskSubmit,
		PermissionTaskRead,
		PermissionTaskCancel,
		PermissionTaskDelete,
		PermissionPointsRead,
		PermissionPointsTransfer,
	},
	UserRoleProvider: {
		PermissionNodeRegister,
		PermissionNodeRead,
		PermissionNodeUpdate,
		PermissionNodeDelete,
		PermissionTaskRead,
		PermissionPointsRead,
	},
	UserRoleAdmin: {
		PermissionNodeRegister,
		PermissionNodeRead,
		PermissionNodeUpdate,
		PermissionNodeDelete,
		PermissionTaskSubmit,
		PermissionTaskRead,
		PermissionTaskCancel,
		PermissionTaskDelete,
		PermissionPointsRead,
		PermissionPointsTransfer,
		PermissionAdminRead,
		PermissionAdminWrite,
	},
}

// HasPermission checks if a role has a specific permission.
func HasPermission(role UserRole, permission Permission) bool {
	permissions, ok := RolePermissions[role]
	if !ok {
		return false
	}

	for _, p := range permissions {
		if p == permission {
			return true
		}
	}

	return false
}

// RequirePermission creates a middleware that requires a specific permission.
func RequirePermission(permission Permission) gin.HandlerFunc {
	return func(c *gin.Context) {
		role := GetUserRole(c)

		if !HasPermission(UserRole(role), permission) {
			c.JSON(403, gin.H{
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
