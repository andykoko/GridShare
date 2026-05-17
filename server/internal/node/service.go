// Package node provides node management service for GridShare.
package node

import (
	"time"
)

// Service provides node management services.
type Service struct {
	repo *Repository
}

// NewService creates a new node service.
func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// Register registers a new node.
func (s *Service) Register(userID string, req *RegisterNodeRequest) (*Node, error) {
	now := time.Now()
	node := &Node{
		UserID:        userID,
		Name:          req.Name,
		Status:        NodeStatusOffline,
		Platform:      req.Platform,
		Arch:          req.Arch,
		Version:       req.Version,
		Resources:     req.Resources,
		Capabilities:  req.Capabilities,
		LastHeartbeat: now,
	}

	if err := s.repo.Create(node); err != nil {
		return nil, err
	}

	return node, nil
}

// GetByID gets a node by ID.
func (s *Service) GetByID(id string) (*Node, error) {
	return s.repo.FindByID(id)
}

// GetByUserID gets all nodes for a user.
func (s *Service) GetByUserID(userID string) ([]Node, error) {
	return s.repo.FindByUserID(userID)
}

// GetAll gets all nodes with pagination (admin).
func (s *Service) GetAll(page, pageSize int) ([]Node, int64, error) {
	offset := (page - 1) * pageSize
	return s.repo.FindAll(offset, pageSize)
}

// UpdateStatus updates a node's status.
func (s *Service) UpdateStatus(id string, status NodeStatus) error {
	return s.repo.UpdateStatus(id, status)
}

// Delete deletes a node.
func (s *Service) Delete(id string) error {
	return s.repo.Delete(id)
}

// GetStats gets node statistics.
func (s *Service) GetStats(id string) (*NodeStats, error) {
	node, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	stats := &NodeStats{
		TotalTasks:   node.TotalTasks,
		SuccessTasks: node.SuccessTasks,
		FailedTasks:  node.TotalTasks - node.SuccessTasks,
		SuccessRate:  0,
		TotalPoints:  node.TotalPoints,
	}

	if node.TotalTasks > 0 {
		stats.SuccessRate = float64(node.SuccessTasks) / float64(node.TotalTasks) * 100
	}

	return stats, nil
}

// CheckOwnership checks if a node belongs to a user.
func (s *Service) CheckOwnership(nodeID, userID string) (bool, error) {
	return s.repo.CheckOwnership(nodeID, userID)
}

// ProcessHeartbeat processes heartbeat and returns any pending tasks or commands.
func (s *Service) ProcessHeartbeat(nodeID string, req *HeartbeatRequest) (interface{}, error) {
	// Update heartbeat
	if err := s.repo.UpdateHeartbeat(nodeID, req.Resources); err != nil {
		return nil, err
	}

	// TODO: Return any pending tasks or commands for this node
	return map[string]interface{}{
		"server_time": time.Now(),
		"commands":    []string{},
	}, nil
}

// DisableNode disables a node (admin).
func (s *Service) DisableNode(id string) error {
	return s.repo.UpdateStatus(id, NodeStatusError)
}

// GetNodeScore calculates a score for a node (used by scheduler).
func (s *Service) GetNodeScore(node *Node) float64 {
	score := 0.0

	// Resource availability (40%)
	cpuUsage := node.Resources.CPU.Usage
	memUsage := node.Resources.Memory.Usage
	resourceScore := (100 - cpuUsage) * 0.2 + (100 - memUsage) * 0.2

	// Success rate (30%)
	successRate := 0.0
	if node.TotalTasks > 0 {
		successRate = float64(node.SuccessTasks) / float64(node.TotalTasks) * 100
	}
	successScore := successRate * 0.3

	// Network latency (20%)
	latency := node.Resources.Network.Latency
	latencyScore := 0.0
	if latency > 0 {
		latencyScore = (100 - float64(latency)) * 0.2
		if latencyScore < 0 {
			latencyScore = 0
		}
	}

	// Load balance (10%) - fewer tasks = higher score
	taskScore := float64(100-node.TotalTasks%100) * 0.1
	if taskScore < 0 {
		taskScore = 0
	}

	score = resourceScore + successScore + latencyScore + taskScore
	return score
}

// FindAvailableNodes finds available nodes matching resource requirements.
func (s *Service) FindAvailableNodes(cpu float64, memory int64, gpu int, capabilities []string) ([]Node, error) {
	// Get all online nodes
	nodes, err := s.repo.FindNodesByStatus(NodeStatusOnline)
	if err != nil {
		return nil, err
	}

	// Filter nodes that meet requirements
	available := []Node{}
	for _, node := range nodes {
		// Check CPU
		if node.Resources.CPU.Threads < int(cpu) {
			continue
		}

		// Check memory
		if node.Resources.Memory.Available < memory {
			continue
		}

		// Check GPU
		if gpu > 0 && len(node.Resources.GPU) < gpu {
			continue
		}

		// Check capabilities
		if len(capabilities) > 0 {
			hasAll := true
			for _, cap := range capabilities {
				found := false
				for _, nodeCap := range node.Capabilities {
					if nodeCap == cap {
						found = true
						break
					}
				}
				if !found {
					hasAll = false
					break
				}
			}
			if !hasAll {
				continue
			}
		}

		available = append(available, node)
	}

	return available, nil
}
