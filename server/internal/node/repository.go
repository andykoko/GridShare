// Package node provides node management repository for GridShare.
package node

import (
	"errors"
	"time"

	"gorm.io/gorm"
)

// ErrNodeNotFound is returned when a node is not found.
var ErrNodeNotFound = errors.New("node not found")

// Repository provides database operations for nodes.
type Repository struct {
	db *gorm.DB
}

// NewRepository creates a new node repository.
func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

// Create creates a new node.
func (r *Repository) Create(node *Node) error {
	return r.db.Create(node).Error
}

// FindByID finds a node by ID.
func (r *Repository) FindByID(id string) (*Node, error) {
	var node Node
	if err := r.db.First(&node, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNodeNotFound
		}
		return nil, err
	}
	return &node, nil
}

// FindByUserID finds all nodes for a user.
func (r *Repository) FindByUserID(userID string) ([]Node, error) {
	var nodes []Node
	if err := r.db.Where("user_id = ?", userID).Find(&nodes).Error; err != nil {
		return nil, err
	}
	return nodes, nil
}

// FindAll finds all nodes (admin).
func (r *Repository) FindAll(offset, limit int) ([]Node, int64, error) {
	var nodes []Node
	var total int64

	if err := r.db.Model(&Node{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := r.db.Offset(offset).Limit(limit).Order("created_at DESC").Find(&nodes).Error; err != nil {
		return nil, 0, err
	}

	return nodes, total, nil
}

// Update updates a node.
func (r *Repository) Update(node *Node) error {
	return r.db.Save(node).Error
}

// Delete deletes a node.
func (r *Repository) Delete(id string) error {
	return r.db.Delete(&Node{}, "id = ?", id).Error
}

// UpdateStatus updates a node's status.
func (r *Repository) UpdateStatus(id string, status NodeStatus) error {
	return r.db.Model(&Node{}).Where("id = ?", id).Update("status", status).Error
}

// UpdateHeartbeat updates a node's heartbeat time.
func (r *Repository) UpdateHeartbeat(id string, resources ResourceInfo) error {
	now := time.Now()
	return r.db.Model(&Node{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"last_heartbeat": now,
			"resources":      resources,
		}).Error
}

// IncrementTaskCount increments a node's task count.
func (r *Repository) IncrementTaskCount(id string, success bool) error {
	updates := map[string]interface{}{
		"total_tasks": gorm.Expr("total_tasks + 1"),
	}
	if success {
		updates["success_tasks"] = gorm.Expr("success_tasks + 1")
	}
	return r.db.Model(&Node{}).Where("id = ?", id).Updates(updates).Error
}

// AddPoints adds points to a node.
func (r *Repository) AddPoints(id string, points int64) error {
	return r.db.Model(&Node{}).Where("id = ?", id).Update("total_points", gorm.Expr("total_points + ?", points)).Error
}

// FindOnlineNodes finds all online nodes.
func (r *Repository) FindOnlineNodes() ([]Node, error) {
	var nodes []Node
	if err := r.db.Where("status = ?", NodeStatusOnline).Find(&nodes).Error; err != nil {
		return nil, err
	}
	return nodes, nil
}

// FindNodesByStatus finds nodes by status.
func (r *Repository) FindNodesByStatus(status NodeStatus) ([]Node, error) {
	var nodes []Node
	if err := r.db.Where("status = ?", status).Find(&nodes).Error; err != nil {
		return nil, err
	}
	return nodes, nil
}

// CheckOwnership checks if a node belongs to a user.
func (r *Repository) CheckOwnership(nodeID, userID string) (bool, error) {
	var count int64
	if err := r.db.Model(&Node{}).Where("id = ? AND user_id = ?", nodeID, userID).Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// DeleteByUserID deletes all nodes for a user.
func (r *Repository) DeleteByUserID(userID string) error {
	return r.db.Where("user_id = ?", userID).Delete(&Node{}).Error
}
