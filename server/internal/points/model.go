// Package points provides points management models for GridShare.
package points

import (
	"time"
)

// TransactionType represents the type of a points transaction.
type TransactionType string

const (
	// TxTypeEarn represents earned points.
	TxTypeEarn TransactionType = "earn"
	// TxTypeSpend represents spent points.
	TxTypeSpend TransactionType = "spend"
	// TxTypeRefund represents refunded points.
	TxTypeRefund TransactionType = "refund"
	// TxTypeBonus represents bonus points.
	TxTypeBonus TransactionType = "bonus"
	// TxTypePenalty represents penalty points.
	TxTypePenalty TransactionType = "penalty"
)

// TransactionStatus represents the status of a points transaction.
type TransactionStatus string

const (
	// TxStatusPending represents a pending transaction.
	TxStatusPending TransactionStatus = "pending"
	// TxStatusCompleted represents a completed transaction.
	TxStatusCompleted TransactionStatus = "completed"
	// TxStatusFailed represents a failed transaction.
	TxStatusFailed TransactionStatus = "failed"
	// TxStatusCancelled represents a cancelled transaction.
	TxStatusCancelled TransactionStatus = "cancelled"
)

// PointsTransaction represents a points transaction in the GridShare system.
type PointsTransaction struct {
	ID            string             `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	UserID        string             `json:"user_id" gorm:"type:uuid;not null;index"`
	Type          TransactionType    `json:"type" gorm:"type:varchar(20);not null;index"`
	Status        TransactionStatus  `json:"status" gorm:"type:varchar(20);default:'pending';index"`
	Amount        int64              `json:"amount" gorm:"not null"`
	BalanceBefore int64              `json:"balance_before" gorm:"not null"`
	BalanceAfter  int64              `json:"balance_after" gorm:"not null"`
	TaskID        *string            `json:"task_id" gorm:"type:uuid"`
	NodeID        *string            `json:"node_id" gorm:"type:uuid"`
	OrderID       *string            `json:"order_id" gorm:"size:100"`
	Description   string             `json:"description" gorm:"size:500"`
	CompletedAt   *time.Time         `json:"completed_at"`
	CreatedAt     time.Time          `json:"created_at"`
	UpdatedAt     time.Time          `json:"updated_at"`
}

// TableName specifies the table name for PointsTransaction model.
func (PointsTransaction) TableName() string {
	return "points_transactions"
}

// PointsBalance represents a user's points balance.
type PointsBalance struct {
	UserID      string `json:"user_id"`
	Points      int64  `json:"points"`
	TotalEarned int64  `json:"total_earned"`
	TotalSpent  int64  `json:"total_spent"`
}

// TransferRequest represents a points transfer request.
type TransferRequest struct {
	ToUserID   string `json:"to_user_id" binding:"required"`
	Amount     int64  `json:"amount" binding:"required,min=1"`
}

// PointsHistoryRequest represents a points history request.
type PointsHistoryRequest struct {
	Page     int              `form:"page"`
	PageSize int              `form:"page_size"`
	Type     TransactionType  `form:"type"`
	Status   TransactionStatus `form:"status"`
}
