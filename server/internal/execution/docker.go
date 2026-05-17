// Package execution provides Docker execution management for GridShare.
package execution

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/mount"
	"github.com/docker/docker/client"
	"go.uber.org/zap"
)

// DockerManager manages Docker container operations.
type DockerManager struct {
	client   *client.Client
	logger   *zap.Logger
	runtime  string
}

// NewDockerManager creates a new Docker manager.
func NewDockerManager(dockerHost string, runtime string, logger *zap.Logger) (*DockerManager, error) {
	cli, err := client.NewClientWithOpts(client.WithHost(dockerHost), client.WithAPIVersionNegotiation())
	if err != nil {
		return nil, fmt.Errorf("failed to create Docker client: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if _, err := cli.Ping(ctx); err != nil {
		return nil, fmt.Errorf("failed to connect to Docker daemon: %w", err)
	}

	return &DockerManager{
		client:  cli,
		logger:  logger,
		runtime: runtime,
	}, nil
}

// Close closes the Docker client.
func (dm *DockerManager) Close() error {
	return dm.client.Close()
}

// CreateContainerConfig creates a container configuration from task parameters.
func (dm *DockerManager) CreateContainerConfig(image string, config ContainerConfig) (*container.Config, *container.HostConfig, error) {
	// Container config
	containerConfig := &container.Config{
		Image: image,
		Env:   config.Env,
		Cmd:   config.Command,
	}

	// Host config with security settings
	hostConfig := &container.HostConfig{
		// Resource limits
		Resources: container.Resources{
			Memory:     config.MemoryLimit,
			MemorySwap: config.MemoryLimit,
			NanoCPUs:   int64(config.CPULimit * 1e9),
			PidsLimit:  &[]int64{256}[0],
		},
		// Security options
		SecurityOpt: []string{
			"no-new-privileges",
		},
		CapDrop: []string{"ALL"},
		// Read-only root filesystem
		ReadonlyRootfs: config.ReadOnlyFS,
		// Runtime (runc or runsc for gVisor)
		Runtime: dm.runtime,
	}

	// Network mode
	if config.NetworkMode == "none" || config.NetworkMode == "" {
		hostConfig.NetworkMode = container.NetworkMode("none")
	} else if config.NetworkMode == "bridge" {
		hostConfig.NetworkMode = container.NetworkMode("default")
	}

	// Tmpfs mounts for writable directories
	if config.ReadOnlyFS {
		hostConfig.Tmpfs = map[string]string{
			"/tmp": "rw,noexec,nosuid,size=100m",
			"/run": "rw,noexec,nosuid,size=10m",
		}
	}

	// Volume mounts
	for _, vol := range config.Volumes {
		m := mount.Mount{
			Type:     mount.TypeVolume,
			Source:    vol.Source,
			Target:    vol.Target,
			ReadOnly:  vol.ReadOnly,
		}
		if vol.Type == "bind" {
			m.Type = mount.TypeBind
		} else if vol.Type == "tmpfs" {
			m.Type = mount.TypeTmpfs
		}
		hostConfig.Mounts = append(hostConfig.Mounts, m)
	}

	return containerConfig, hostConfig, nil
}

// ContainerConfig represents container configuration parameters.
type ContainerConfig struct {
	Command      []string
	Env          []string
	Volumes      []VolumeConfig
	MemoryLimit  int64
	CPULimit     float64
	GPUCount     int
	NetworkMode  string
	ReadOnlyFS   bool
	Timeout      int
	SecurityOpts []string
}

// VolumeConfig represents a volume mount configuration.
type VolumeConfig struct {
	Type     string
	Source   string
	Target   string
	ReadOnly bool
}

// CreateContainer creates a new Docker container.
func (dm *DockerManager) CreateContainer(ctx context.Context, name string, image string, config ContainerConfig) (string, error) {
	// Pull image if not exists
	reader, err := dm.client.ImagePull(ctx, image, types.ImagePullOptions{})
	if err != nil {
		return "", fmt.Errorf("failed to pull image %s: %w", image, err)
	}
	io.Copy(io.Discard, reader)
	reader.Close()

	// Create container config
	containerConfig, hostConfig, err := dm.CreateContainerConfig(image, config)
	if err != nil {
		return "", fmt.Errorf("failed to create container config: %w", err)
	}

	// Create container
	resp, err := dm.client.ContainerCreate(ctx, containerConfig, hostConfig, nil, nil, name)
	if err != nil {
		return "", fmt.Errorf("failed to create container: %w", err)
	}

	dm.logger.Info("container created",
		zap.String("container_id", resp.ID),
		zap.String("image", image),
	)

	return resp.ID, nil
}

// StartContainer starts a Docker container.
func (dm *DockerManager) StartContainer(ctx context.Context, containerID string) error {
	if err := dm.client.ContainerStart(ctx, containerID, types.ContainerStartOptions{}); err != nil {
		return fmt.Errorf("failed to start container: %w", err)
	}

	dm.logger.Info("container started",
		zap.String("container_id", containerID),
	)

	return nil
}

// StopContainer stops a Docker container.
func (dm *DockerManager) StopContainer(ctx context.Context, containerID string, timeout int) error {
	timeoutDuration := time.Duration(timeout) * time.Second
	if err := dm.client.ContainerStop(ctx, containerID, &timeoutDuration); err != nil {
		return fmt.Errorf("failed to stop container: %w", err)
	}

	dm.logger.Info("container stopped",
		zap.String("container_id", containerID),
	)

	return nil
}

// RemoveContainer removes a Docker container.
func (dm *DockerManager) RemoveContainer(ctx context.Context, containerID string, force bool) error {
	if err := dm.client.ContainerRemove(ctx, containerID, types.ContainerRemoveOptions{
		Force: force,
	}); err != nil {
		return fmt.Errorf("failed to remove container: %w", err)
	}

	dm.logger.Info("container removed",
		zap.String("container_id", containerID),
	)

	return nil
}

// GetContainerLogs gets logs from a Docker container.
func (dm *DockerManager) GetContainerLogs(ctx context.Context, containerID string) (string, error) {
	reader, err := dm.client.ContainerLogs(ctx, containerID, types.ContainerLogsOptions{
		ShowStdout: true,
		ShowStderr: true,
		Follow:     false,
	})
	if err != nil {
		return "", fmt.Errorf("failed to get container logs: %w", err)
	}
	defer reader.Close()

	logBytes, err := io.ReadAll(reader)
	if err != nil {
		return "", fmt.Errorf("failed to read container logs: %w", err)
	}

	return string(logBytes), nil
}

// StreamContainerLogs streams logs from a Docker container.
func (dm *DockerManager) StreamContainerLogs(ctx context.Context, containerID string) (<-chan string, error) {
	reader, err := dm.client.ContainerLogs(ctx, containerID, types.ContainerLogsOptions{
		ShowStdout: true,
		ShowStderr: true,
		Follow:     true,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to stream container logs: %w", err)
	}

	logCh := make(chan string, 100)

	go func() {
		defer close(logCh)
		defer reader.Close()

		buf := make([]byte, 4096)
		for {
			select {
			case <-ctx.Done():
				return
			default:
				n, err := reader.Read(buf)
				if err != nil {
					if err == io.EOF {
						return
					}
					dm.logger.Error("error reading container log stream", zap.Error(err))
					return
				}
				if n > 0 {
					logCh <- string(buf[:n])
				}
			}
		}
	}()

	return logCh, nil
}

// WaitContainer waits for a container to finish and returns the exit code.
func (dm *DockerManager) WaitContainer(ctx context.Context, containerID string) (int64, error) {
	statusCh, errCh := dm.client.ContainerWait(ctx, containerID, container.WaitConditionNotRunning)

	select {
	case err := <-errCh:
		return -1, fmt.Errorf("error waiting for container: %w", err)
	case status := <-statusCh:
		return status.StatusCode, nil
	}
}

// GetContainerStats gets resource usage stats from a container.
func (dm *DockerManager) GetContainerStats(ctx context.Context, containerID string) (types.ContainerStats, error) {
	return dm.client.ContainerStats(ctx, containerID, false)
}

// InspectContainer inspects a container.
func (dm *DockerManager) InspectContainer(ctx context.Context, containerID string) (types.ContainerJSON, error) {
	return dm.client.ContainerInspect(ctx, containerID)
}

// ListContainers lists containers.
func (dm *DockerManager) ListContainers(ctx context.Context, all bool) ([]types.Container, error) {
	return dm.client.ContainerList(ctx, types.ContainerListOptions{All: all})
}
