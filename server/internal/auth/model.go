// Package auth provides authentication and authorization models for GridShare.
package auth

import (
	"time"
)

// UserRole represents the role of a user in the system.
type UserRole string

const (
	// UserRoleProvider represents a computing power provider.
	UserRoleProvider UserRole = "provider"
	// UserRoleConsumer represents a computing power consumer.
	UserRoleConsumer UserRole = "consumer"
	// UserRoleAdmin represents an administrator.
	UserRoleAdmin UserRole = "admin"
)

// User represents a user in the GridShare system.
type User struct {
	ID           string    `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	Username     string    `json:"username" gorm:"size:50;uniqueIndex;not null"`
	Email        string    `json:"email" gorm:"size:100;uniqueIndex;not null"`
	PasswordHash string    `json:"-" gorm:"size:255;not null"`
	Role         UserRole  `json:"role" gorm:"type:varchar(20);default:'consumer';index"`
	Points       int64     `json:"points" gorm:"default:0"`
	TotalEarned  int64     `json:"total_earned" gorm:"default:0"`
	TotalSpent   int64     `json:"total_spent" gorm:"default:0"`
	Status       string    `json:"status" gorm:"size:20;default:'active'"`
	LastLoginAt  *time.Time `json:"last_login_at"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// TableName specifies the table name for User model.
func (User) TableName() string {
	return "users"
}

// RegisterRequest represents a user registration request.
// Note: The role field intentionally restricts registration to 'provider' or 'consumer'.
// Admin accounts cannot be created through the public registration endpoint for security reasons.
// Admin users must be promoted by an existing admin via the admin API or database.
type RegisterRequest struct {
	Username string `json:"username" binding:"required,min=3,max=50"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8,max=50"`
	Role     string `json:"role" binding:"required,oneof=provider consumer"`
}

// LoginRequest represents a user login request.
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// AuthResponse represents the authentication response.
type AuthResponse struct {
	User         *User  `json:"user"`
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
}

// RefreshTokenRequest represents a refresh token request.
type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// UpdateProfileRequest represents a profile update request.
type UpdateProfileRequest struct {
	Email    string `json:"email" binding:"omitempty,email"`
	Password string `json:"password" binding:"omitempty,min=8,max=50"`
}
