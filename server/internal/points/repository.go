// Package points provides points management repository for GridShare.
package points

import (
	"errors"

	"gorm.io/gorm"
)

// Repository provides database operations for points transactions.
type Repository struct {
	db *gorm.DB
}

// NewRepository creates a new points repository.
func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

// Create creates a new points transaction.
func (r *Repository) Create(tx *PointsTransaction) error {
	return r.db.Create(tx).Error
}

// FindByUserID finds transactions for a user with pagination and filters.
func (r *Repository) FindByUserID(userID string, txType TransactionType, status TransactionStatus, offset, limit int) ([]PointsTransaction, int64, error) {
	var transactions []PointsTransaction
	var total int64

	query := r.db.Model(&PointsTransaction{}).Where("user_id = ?", userID)

	if txType != "" {
		query = query.Where("type = ?", txType)
	}
	if status != "" {
		query = query.Where("status = ?", status)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Offset(offset).Limit(limit).Order("created_at DESC").Find(&transactions).Error; err != nil {
		return nil, 0, err
	}

	return transactions, total, nil
}

// FindByID finds a transaction by ID.
func (r *Repository) FindByID(id string) (*PointsTransaction, error) {
	var tx PointsTransaction
	if err := r.db.First(&tx, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("transaction not found")
		}
		return nil, err
	}
	return &tx, nil
}

// Update updates a transaction.
func (r *Repository) Update(tx *PointsTransaction) error {
	return r.db.Save(tx).Error
}

// GetUserBalance gets a user's points balance.
func (r *Repository) GetUserBalance(userID string) (*PointsBalance, error) {
	var balance PointsBalance
	if err := r.db.Table("users").
		Select("id as user_id, points, total_earned, total_spent").
		Where("id = ?", userID).
		First(&balance).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		return nil, err
	}
	return &balance, nil
}

// DeductPoints deducts points from a user's balance atomically.
func (r *Repository) DeductPoints(userID string, amount int64) error {
	result := r.db.Table("users").
		Where("id = ? AND points >= ?", userID, amount).
		Updates(map[string]interface{}{
			"points":      gorm.Expr("points - ?", amount),
			"total_spent": gorm.Expr("total_spent + ?", amount),
		})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return errors.New("insufficient balance")
	}

	return nil
}

// AddPoints adds points to a user's balance atomically.
func (r *Repository) AddPoints(userID string, amount int64) error {
	return r.db.Table("users").
		Where("id = ?", userID).
		Updates(map[string]interface{}{
			"points":       gorm.Expr("points + ?", amount),
			"total_earned": gorm.Expr("total_earned + ?", amount),
		}).Error
}

// GetUserPoints gets a user's current points balance.
func (r *Repository) GetUserPoints(userID string) (int64, error) {
	var points int64
	if err := r.db.Table("users").Select("points").Where("id = ?", userID).Scan(&points).Error; err != nil {
		return 0, err
	}
	return points, nil
}
