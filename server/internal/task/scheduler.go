// Package task provides task scheduling for GridShare.
package task

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"

	"github.com/gridshare/server/internal/node"
)

// Scheduler manages task scheduling and assignment.
type Scheduler struct {
	taskRepo    *Repository
	nodeService *node.Service
	redisClient *redis.Client
	logger      *zap.Logger
	mu          sync.Mutex
	stopCh      chan struct{}
}

// NewScheduler creates a new task scheduler.
func NewScheduler(taskRepo *Repository, nodeService *node.Service, redisClient *redis.Client, logger *zap.Logger) *Scheduler {
	return &Scheduler{
		taskRepo:    taskRepo,
		nodeService: nodeService,
		redisClient: redisClient,
		logger:      logger,
		stopCh:      make(chan struct{}),
	}
}

// Start starts the scheduler loop.
func (s *Scheduler) Start() {
	s.logger.Info("task scheduler started")

	go s.scheduleLoop()
	go s.timeoutCheckLoop()
}

// Stop stops the scheduler.
func (s *Scheduler) Stop() {
	close(s.stopCh)
	s.logger.Info("task scheduler stopped")
}

// scheduleLoop is the main scheduling loop.
func (s *Scheduler) scheduleLoop() {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-s.stopCh:
			return
		case <-ticker.C:
			if err := s.schedulePendingTasks(); err != nil {
				s.logger.Error("failed to schedule pending tasks", zap.Error(err))
			}
		}
	}
}

// timeoutCheckLoop checks for timed out tasks.
func (s *Scheduler) timeoutCheckLoop() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-s.stopCh:
			return
		case <-ticker.C:
			if err := s.checkTimeouts(); err != nil {
				s.logger.Error("failed to check task timeouts", zap.Error(err))
			}
		}
	}
}

// schedulePendingTasks schedules pending tasks to available nodes.
func (s *Scheduler) schedulePendingTasks() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Get pending tasks
	tasks, err := s.taskRepo.FindPendingTasks(100)
	if err != nil {
		return fmt.Errorf("failed to find pending tasks: %w", err)
	}

	if len(tasks) == 0 {
		return nil
	}

	s.logger.Info("found pending tasks", zap.Int("count", len(tasks)))

	// Try to schedule each task
	for _, task := range tasks {
		if err := s.scheduleTask(&task); err != nil {
			s.logger.Error("failed to schedule task",
				zap.String("task_id", task.ID),
				zap.Error(err),
			)
			continue
		}
	}

	return nil
}

// scheduleTask schedules a single task to an available node.
func (s *Scheduler) scheduleTask(task *Task) error {
	// Find available nodes
	requirements := task.DockerConfig.Resources
	capabilities := []string{}

	// Add GPU capability if needed
	if requirements.GPU > 0 {
		capabilities = append(capabilities, "gpu")
	}

	availableNodes, err := s.nodeService.FindAvailableNodes(
		requirements.CPU,
		requirements.Memory,
		requirements.GPU,
		capabilities,
	)
	if err != nil {
		return fmt.Errorf("failed to find available nodes: %w", err)
	}

	if len(availableNodes) == 0 {
		s.logger.Warn("no available nodes for task",
			zap.String("task_id", task.ID),
		)
		return nil
	}

	// Score and sort nodes
	scoredNodes := s.scoreNodes(availableNodes)
	sort.Slice(scoredNodes, func(i, j int) bool {
		return scoredNodes[i].Score > scoredNodes[j].Score
	})

	// Select the best node
	selectedNode := scoredNodes[0].Node

	// Assign task to node
	if err := s.taskRepo.AssignNode(task.ID, selectedNode.ID); err != nil {
		return fmt.Errorf("failed to assign node: %w", err)
	}

	// Push task to Redis queue for the node
	taskInfo, _ := json.Marshal(map[string]interface{}{
		"task_id":  task.ID,
		"node_id":  selectedNode.ID,
		"priority": task.Priority,
	})

	ctx := context.Background()
	queueKey := fmt.Sprintf("node:%s:tasks", selectedNode.ID)
	if err := s.redisClient.LPush(ctx, queueKey, taskInfo).Err(); err != nil {
		s.logger.Error("failed to push task to node queue",
			zap.String("task_id", task.ID),
			zap.String("node_id", selectedNode.ID),
			zap.Error(err),
		)
	}

	// Also push to the priority queue
	priorityQueue := fmt.Sprintf("task_queue:%s", task.Priority)
	if err := s.redisClient.LPush(ctx, priorityQueue, task.ID).Err(); err != nil {
		s.logger.Error("failed to push task to priority queue",
			zap.String("task_id", task.ID),
			zap.Error(err),
		)
	}

	s.logger.Info("task scheduled",
		zap.String("task_id", task.ID),
		zap.String("node_id", selectedNode.ID),
		zap.String("priority", string(task.Priority)),
	)

	return nil
}

// NodeScore represents a node with its scheduling score.
type NodeScore struct {
	Node  *node.Node
	Score float64
}

// scoreNodes calculates scores for available nodes.
func (s *Scheduler) scoreNodes(nodes []node.Node) []NodeScore {
	scored := make([]NodeScore, 0, len(nodes))

	for i := range nodes {
		node := &nodes[i]
		score := s.nodeService.GetNodeScore(node)
		scored = append(scored, NodeScore{
			Node:  node,
			Score: score,
		})
	}

	return scored
}

// checkTimeouts checks for and handles timed out tasks.
func (s *Scheduler) checkTimeouts() error {
	// Get all running tasks
	tasks, err := s.taskRepo.FindPendingTasks(1000)
	if err != nil {
		return err
	}

	now := time.Now()
	for _, task := range tasks {
		if task.Status != TaskStatusRunning || task.StartedAt == nil {
			continue
		}

		// Check if task has exceeded its timeout
		timeout := time.Duration(task.DockerConfig.Timeout) * time.Second
		if timeout == 0 {
			timeout = 3600 * time.Second // Default 1 hour
		}

		if now.Sub(*task.StartedAt) > timeout {
			s.logger.Warn("task timed out",
				zap.String("task_id", task.ID),
				zap.Time("started_at", *task.StartedAt),
			)

			// Update task status
			if err := s.taskRepo.UpdateStatus(task.ID, TaskStatusTimeout); err != nil {
				s.logger.Error("failed to update timed out task",
					zap.String("task_id", task.ID),
					zap.Error(err),
				)
			}
		}
	}

	return nil
}

// EnqueueTask enqueues a task for scheduling.
func (s *Scheduler) EnqueueTask(taskID string, priority TaskPriority) error {
	ctx := context.Background()
	queueKey := fmt.Sprintf("task_queue:%s", priority)
	return s.redisClient.LPush(ctx, queueKey, taskID).Err()
}

// DequeueTask dequeues a task from the highest priority queue.
func (s *Scheduler) DequeueTask() (string, error) {
	ctx := context.Background()

	// Check queues in priority order
	priorities := []TaskPriority{TaskPriorityUrgent, TaskPriorityHigh, TaskPriorityNormal, TaskPriorityLow}

	for _, priority := range priorities {
		queueKey := fmt.Sprintf("task_queue:%s", priority)
		result, err := s.redisClient.RPop(ctx, queueKey).Result()
		if err == redis.Nil {
			continue
		}
		if err != nil {
			return "", err
		}
		return result, nil
	}

	return "", redis.Nil
}
