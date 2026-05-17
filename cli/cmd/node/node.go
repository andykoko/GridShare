// Package node provides node management commands for GridShare CLI.
package node

import (
	"fmt"
	"os"

	"github.com/fatih/color"
	"github.com/olekukonko/tablewriter"
	"github.com/spf13/cobra"

	"github.com/gridshare/cli/internal/client"
)

// NewNodeCmd creates the node command.
func NewNodeCmd() *cobra.Command {
	nodeCmd := &cobra.Command{
		Use:   "node",
		Short: "Manage computing nodes",
		Long:  "Register, list, and manage your computing nodes on GridShare.",
	}

	nodeCmd.AddCommand(newRegisterCmd())
	nodeCmd.AddCommand(newListCmd())
	nodeCmd.AddCommand(newStartCmd())
	nodeCmd.AddCommand(newStopCmd())
	nodeCmd.AddCommand(newStatusCmd())

	return nodeCmd
}

// newRegisterCmd creates the node register command.
func newRegisterCmd() *cobra.Command {
	var name string
	var platform string

	cmd := &cobra.Command{
		Use:   "register",
		Short: "Register a new node",
		Run: func(cmd *cobra.Command, args []string) {
			server, _ := cmd.Root().PersistentFlags().GetString("server")
			token, _ := cmd.Root().PersistentFlags().GetString("token")

			apiClient := client.NewClient(server, token)

			if name == "" {
				hostname, _ := os.Hostname()
				name = hostname
			}

			if platform == "" {
				platform = "linux"
			}

			resp, err := apiClient.RegisterNode(name, platform)
			if err != nil {
				color.Red("Error: %v", err)
				return
			}

			color.Green("Node registered successfully!")
			fmt.Printf("Node ID: %s\n", resp["id"])
			fmt.Printf("Status: %s\n", resp["status"])
		},
	}

	cmd.Flags().StringVarP(&name, "name", "n", "", "Node name (default: hostname)")
	cmd.Flags().StringVarP(&platform, "platform", "p", "", "Platform (windows/darwin/linux)")

	return cmd
}

// newListCmd creates the node list command.
func newListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List all nodes",
		Run: func(cmd *cobra.Command, args []string) {
			server, _ := cmd.Root().PersistentFlags().GetString("server")
			token, _ := cmd.Root().PersistentFlags().GetString("token")

			apiClient := client.NewClient(server, token)

			nodes, err := apiClient.ListNodes()
			if err != nil {
				color.Red("Error: %v", err)
				return
			}

			table := tablewriter.NewWriter(os.Stdout)
			table.SetHeader([]string{"ID", "Name", "Status", "Platform", "Tasks", "Points"})
			table.SetBorder(false)

			for _, n := range nodes {
				table.Append([]string{
					fmt.Sprintf("%v", n["id"]),
					fmt.Sprintf("%v", n["name"]),
					fmt.Sprintf("%v", n["status"]),
					fmt.Sprintf("%v", n["platform"]),
					fmt.Sprintf("%v", n["total_tasks"]),
					fmt.Sprintf("%v", n["total_points"]),
				})
			}

			table.Render()
		},
	}
}

// newStartCmd creates the node start command.
func newStartCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "start [node-id]",
		Short: "Start sharing (set node to online)",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			server, _ := cmd.Root().PersistentFlags().GetString("server")
			token, _ := cmd.Root().PersistentFlags().GetString("token")

			apiClient := client.NewClient(server, token)

			err := apiClient.UpdateNodeStatus(args[0], "online")
			if err != nil {
				color.Red("Error: %v", err)
				return
			}

			color.Green("Node %s is now online", args[0])
		},
	}
}

// newStopCmd creates the node stop command.
func newStopCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "stop [node-id]",
		Short: "Stop sharing (set node to paused)",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			server, _ := cmd.Root().PersistentFlags().GetString("server")
			token, _ := cmd.Root().PersistentFlags().GetString("token")

			apiClient := client.NewClient(server, token)

			err := apiClient.UpdateNodeStatus(args[0], "paused")
			if err != nil {
				color.Red("Error: %v", err)
				return
			}

			color.Green("Node %s is now paused", args[0])
		},
	}
}

// newStatusCmd creates the node status command.
func newStatusCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "status [node-id]",
		Short: "Get node status",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			server, _ := cmd.Root().PersistentFlags().GetString("server")
			token, _ := cmd.Root().PersistentFlags().GetString("token")

			apiClient := client.NewClient(server, token)

			node, err := apiClient.GetNode(args[0])
			if err != nil {
				color.Red("Error: %v", err)
				return
			}

			fmt.Printf("Node: %v\n", node["name"])
			fmt.Printf("Status: %v\n", node["status"])
			fmt.Printf("Platform: %v/%v\n", node["platform"], node["arch"])
			fmt.Printf("Tasks: %v (%v success)\n", node["total_tasks"], node["success_tasks"])
			fmt.Printf("Points: %v\n", node["total_points"])
		},
	}
}
