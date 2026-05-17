// Package points provides points management service for GridShare.
package points

import (
	"errors"
	"time"

	"go.uber.org/zap"
)

// Service provides points management services.
type Service struct {
	repo   *Repository
	logger *zap.Logger
}

// NewService creates a new points service.
func NewService(repo *Repository, logger *zap.Logger) *Service {
	return &Service{
		repo:   repo,
		logger: logger,
	}
}

// GetBalance gets a user's points balance.
func (s *Service) GetBalance(userID string) (*PointsBalance, error) {
	return s.repo.GetUserBalance(userID)
}

// GetHistory gets a user's points transaction history.
func (s *Service) GetHistory(userID string, req *PointsHistoryRequest) ([]PointsTransaction, int64, error) {
	page := req.Page
	if page < 1 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	return s.repo.FindByUserID(userID, req.Type, req.Status, offset, pageSize)
}

// SpendPoints spends points for a user (e.g., when submitting a task).
func (s *Service) SpendPoints(userID string, amount int64, taskID *string, description string) (*PointsTransaction, error) {
	if amount <= 0 {
		return nil, errors.New("amount must be positive")
	}

	// Get current balance
	currentBalance, err := s.repo.GetUserPoints(userID)
	if err != nil {
		return nil, err
	}

	if currentBalance < amount {
		return nil, errors.New("insufficient balance")
	}

	// Deduct points
	if err := s.repo.DeductPoints(userID, amount); err != nil {
		return nil, err
	}

	// Create transaction record
	now := time.Now()
	tx := &PointsTransaction{
		UserID:        userID,
		Type:          TxTypeSpend,
		Status:        TxStatusCompleted,
		Amount:        -amount,
		BalanceBefore: currentBalance,
		BalanceAfter:  currentBalance - amount,
		TaskID:        taskID,
		Description:   description,
		CompletedAt:   &now,
	}

	if err := s.repo.Create(tx); err != nil {
		// Rollback: add points back
		if rollbackErr := s.repo.AddPoints(userID, amount); rollbackErr != nil {
			s.logger.Error("failed to rollback points deduction",
				zap.String("user_id", userID),
				zap.Int64("amount", amount),
				zap.Error(rollbackErr),
			)
		}
		return nil, err
	}

	return tx, nil
}

// EarnPoints earns points for a user (e.g., when a task completes).
func (s *Service) EarnPoints(userID string, amount int64, taskID *string, nodeID *string, description string) (*PointsTransaction, error) {
	if amount <= 0 {
		return nil, errors.New("amount must be positive")
	}

	// Get current balance
	currentBalance, err := s.repo.GetUserPoints(userID)
	if err != nil {
		return nil, err
	}

	// Add points
	if err := s.repo.AddPoints(userID, amount); err != nil {
		return nil, err
	}

	// Create transaction record
	now := time.Now()
	tx := &PointsTransaction{
		UserID:        userID,
		Type:          TxTypeEarn,
		Status:        TxStatusCompleted,
		Amount:        amount,
		BalanceBefore: currentBalance,
		BalanceAfter:  currentBalance + amount,
		TaskID:        taskID,
		NodeID:        nodeID,
		Description:   description,
		CompletedAt:   &now,
	}

	if err := s.repo.Create(tx); err != nil {
		return nil, err
	}

	return tx, nil
}

// RefundPoints refunds points to a user (e.g., when a task fails).
func (s *Service) RefundPoints(userID string, amount int64, taskID *string, description string) (*PointsTransaction, error) {
	if amount <= 0 {
		return nil, errors.New("amount must be positive")
	}

	// Get current balance
	currentBalance, err := s.repo.GetUserPoints(userID)
	if err != nil {
		return nil, err
	}

	// Add points back
	if err := s.repo.AddPoints(userID, amount); err != nil {
		return nil, err
	}

	// Create transaction record
	now := time.Now()
	tx := &PointsTransaction{
		UserID:        userID,
		Type:          TxTypeRefund,
		Status:        TxStatusCompleted,
		Amount:        amount,
		BalanceBefore: currentBalance,
		BalanceAfter:  currentBalance + amount,
		TaskID:        taskID,
		Description:   description,
		CompletedAt:   &now,
	}

	if err := s.repo.Create(tx); err != nil {
		return nil, err
	}

	return tx, nil
}

// Transfer transfers points from one user to another.
func (s *Service) Transfer(fromUserID string, req *TransferRequest) (*PointsTransaction, error) {
	if req.Amount <= 0 {
		return nil, errors.New("amount must be positive")
	}

	// Get current balance
	currentBalance, err := s.repo.GetUserPoints(fromUserID)
	if err != nil {
		return nil, err
	}

	if currentBalance < req.Amount {
		return nil, errors.New("insufficient balance")
	}

	// Deduct from sender
	if err := s.repo.DeductPoints(fromUserID, req.Amount); err != nil {
		return nil, err
	}

	// Add to receiver
	if err := s.repo.AddPoints(req.ToUserID, req.Amount); err != nil {
		// Rollback
		if rollbackErr := s.repo.AddPoints(fromUserID, req.Amount); rollbackErr != nil {
			s.logger.Error("failed to rollback points transfer",
				zap.String("from_user_id", fromUserID),
				zap.String("to_user_id", req.ToUserID),
				zap.Int64("amount", req.Amount),
				zap.Error(rollbackErr),
			)
		}
		return nil, err
	}

	// Create transaction record
	now := time.Now()
	tx := &PointsTransaction{
		UserID:        fromUserID,
		Type:          TxTypeSpend,
		Status:        TxStatusCompleted,
		Amount:        -req.Amount,
		BalanceBefore: currentBalance,
		BalanceAfter:  currentBalance - req.Amount,
		Description:   "Points transfer to " + req.ToUserID,
		CompletedAt:   &now,
	}

	if err := s.repo.Create(tx); err != nil {
		return nil, err
	}

	return tx, nil
}

// CalculateTaskReward calculates the reward points for a task.
func (s *Service) CalculateTaskReward(pointsCost int64) int64 {
	// Provider gets 90% of the cost
	return int64(float64(pointsCost) * 0.9)
}
