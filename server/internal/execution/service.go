// Package execution provides execution management service for GridShare.
package execution

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"
)

// Service provides execution management services.
type Service struct {
	docker *DockerManager
	logger *zap.Logger
}

// NewService creates a new execution service.
func NewService(docker *DockerManager, logger *zap.Logger) *Service {
	return &Service{
		docker: docker,
		logger: logger,
	}
}

// ExecuteTask executes a task in a Docker container.
func (s *Service) ExecuteTask(ctx context.Context, taskID string, config ContainerConfig, image string) (*ExecutionResult, error) {
	// Create container
	containerName := fmt.Sprintf("gridshare-task-%s", taskID)
	containerID, err := s.docker.CreateContainer(ctx, containerName, image, config)
	if err != nil {
		return nil, fmt.Errorf("failed to create container: %w", err)
	}

	// Ensure cleanup
	defer func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := s.docker.RemoveContainer(cleanupCtx, containerID, true); err != nil {
			s.logger.Error("failed to cleanup container",
				zap.String("container_id", containerID),
				zap.Error(err),
			)
		}
	}()

	// Start container
	if err := s.docker.StartContainer(ctx, containerID); err != nil {
		return nil, fmt.Errorf("failed to start container: %w", err)
	}

	// Set timeout
	timeout := config.Timeout
	if timeout <= 0 {
		timeout = 3600
	}

	// Create timeout context
	execCtx, cancel := context.WithTimeout(ctx, time.Duration(timeout)*time.Second)
	defer cancel()

	// Wait for container to finish
	exitCode, err := s.docker.WaitContainer(execCtx, containerID)
	if err != nil {
		return nil, fmt.Errorf("error waiting for container: %w", err)
	}

	// Get logs
	logs, err := s.docker.GetContainerLogs(ctx, containerID)
	if err != nil {
		s.logger.Error("failed to get container logs",
			zap.String("container_id", containerID),
			zap.Error(err),
		)
		logs = ""
	}

	// Get stats
	var stats string
	containerStats, err := s.docker.GetContainerStats(ctx, containerID)
	if err == nil {
		containerStats.Body.Close()
		stats = "collected"
	}

	return &ExecutionResult{
		ContainerID: containerID,
		ExitCode:    int(exitCode),
		Logs:        logs,
		Stats:       stats,
	}, nil
}

// StopTask stops a running task.
func (s *Service) StopTask(ctx context.Context, containerID string) error {
	return s.docker.StopContainer(ctx, containerID, 10)
}

// GetTaskLogs gets logs from a running task.
func (s *Service) GetTaskLogs(ctx context.Context, containerID string) (string, error) {
	return s.docker.GetContainerLogs(ctx, containerID)
}

// StreamTaskLogs streams logs from a running task.
func (s *Service) StreamTaskLogs(ctx context.Context, containerID string) (<-chan string, error) {
	return s.docker.StreamContainerLogs(ctx, containerID)
}

// ExecutionResult represents the result of a task execution.
type ExecutionResult struct {
	ContainerID string `json:"container_id"`
	ExitCode    int    `json:"exit_code"`
	Logs        string `json:"logs"`
	Stats       string `json:"stats"`
}
