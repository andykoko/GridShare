// Package main is the entry point of GridShare CLI tool.
package main

import (
	"os"

	"github.com/spf13/cobra"

	"github.com/gridshare/cli/cmd/node"
	"github.com/gridshare/cli/cmd/points"
	"github.com/gridshare/cli/cmd/task"
)

func main() {
	rootCmd := &cobra.Command{
		Use:   "gridshare",
		Short: "GridShare - Distributed Computing Power Sharing Platform",
		Long: `GridShare is an open-source distributed computing power sharing platform.
Users can share their idle CPU/GPU resources or submit computing tasks.`,
		Version: "0.1.0",
	}

	// Global flags
	rootCmd.PersistentFlags().String("server", "http://localhost:8080", "GridShare server URL")
	rootCmd.PersistentFlags().String("token", "", "Authentication token")
	rootCmd.PersistentFlags().String("config", "", "Config file path (default: ~/.gridshare/config.yaml)")
	rootCmd.PersistentFlags().Bool("json", false, "Output in JSON format")

	rootCmd.AddCommand(node.NewNodeCmd())
	rootCmd.AddCommand(task.NewTaskCmd())
	rootCmd.AddCommand(points.NewPointsCmd())

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
