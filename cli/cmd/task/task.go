// Package task provides task management commands for GridShare CLI.
package task

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/fatih/color"
	"github.com/olekukonko/tablewriter"
	"github.com/spf13/cobra"

	"github.com/gridshare/cli/internal/client"
)

// NewTaskCmd creates the task command.
func NewTaskCmd() *cobra.Command {
	taskCmd := &cobra.Command{
		Use:   "task",
		Short: "Manage computing tasks",
		Long:  "Submit, monitor, and manage computing tasks on GridShare.",
	}

	taskCmd.AddCommand(newSubmitCmd())
	taskCmd.AddCommand(newListCmd())
	taskCmd.AddCommand(newStatusCmd())
	taskCmd.AddCommand(newCancelCmd())
	taskCmd.AddCommand(newLogsCmd())

	return taskCmd
}

// newSubmitCmd creates the task submit command.
func newSubmitCmd() *cobra.Command {
	var name string
	var image string
	var priority string
	var timeout int
	var cpu float64
	var memory int64
	var gpu int

	cmd := &cobra.Command{
		Use:   "submit",
		Short: "Submit a new task",
		Run: func(cmd *cobra.Command, args []string) {
			server, _ := cmd.Root().PersistentFlags().GetString("server")
			token, _ := cmd.Root().PersistentFlags().GetString("token")

			apiClient := client.NewClient(server, token)

			if name == "" || image == "" {
				color.Red("Error: name and image are required")
				return
			}

			resp, err := apiClient.SubmitTask(map[string]interface{}{
				"name":      name,
				"priority":  priority,
				"docker": map[string]interface{}{
					"image":  image,
					"resources": map[string]interface{}{
						"cpu":    cpu,
						"memory": memory,
						"gpu":    gpu,
					},
					"timeout":       timeout,
					"network_mode":  "none",
				},
			})
			if err != nil {
				color.Red("Error: %v", err)
				return
			}

			color.Green("Task submitted successfully!")
			fmt.Printf("Task ID: %v\n", resp["id"])
			fmt.Printf("Status: %v\n", resp["status"])
			fmt.Printf("Points Cost: %v\n", resp["points_cost"])
		},
	}

	cmd.Flags().StringVarP(&name, "name", "n", "", "Task name (required)")
	cmd.Flags().StringVarP(&image, "image", "i", "", "Docker image (required)")
	cmd.Flags().StringVarP(&priority, "priority", "p", "normal", "Priority (low/normal/high/urgent)")
	cmd.Flags().IntVarP(&timeout, "timeout", "t", 3600, "Timeout in seconds")
	cmd.Flags().Float64Var(&cpu, "cpu", 1.0, "CPU cores")
	cmd.Flags().Int64Var(&memory, "memory", 2048, "Memory in MB")
	cmd.Flags().IntVar(&gpu, "gpu", 0, "GPU count")

	return cmd
}

// newListCmd creates the task list command.
func newListCmd() *cobra.Command {
	var status string

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List tasks",
		Run: func(cmd *cobra.Command, args []string) {
			server, _ := cmd.Root().PersistentFlags().GetString("server")
			token, _ := cmd.Root().PersistentFlags().GetString("token")

			apiClient := client.NewClient(server, token)

			params := map[string]string{}
			if status != "" {
				params["status"] = status
			}

			tasks, err := apiClient.ListTasks(params)
			if err != nil {
				color.Red("Error: %v", err)
				return
			}

			table := tablewriter.NewWriter(os.Stdout)
			table.SetHeader([]string{"ID", "Name", "Status", "Priority", "Points", "Created"})
			table.SetBorder(false)

			for _, t := range tasks {
				table.Append([]string{
					fmt.Sprintf("%v", t["id"]),
					fmt.Sprintf("%v", t["name"]),
					fmt.Sprintf("%v", t["status"]),
					fmt.Sprintf("%v", t["priority"]),
					fmt.Sprintf("%v", t["points_cost"]),
					fmt.Sprintf("%v", t["created_at"]),
				})
			}

			table.Render()
		},
	}

	cmd.Flags().StringVarP(&status, "status", "s", "", "Filter by status")

	return cmd
}

// newStatusCmd creates the task status command.
func newStatusCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "status [task-id]",
		Short: "Get task status",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			server, _ := cmd.Root().PersistentFlags().GetString("server")
			token, _ := cmd.Root().PersistentFlags().GetString("token")
			jsonOutput, _ := cmd.Root().PersistentFlags().GetBool("json")

			apiClient := client.NewClient(server, token)

			task, err := apiClient.GetTask(args[0])
			if err != nil {
				color.Red("Error: %v", err)
				return
			}

			if jsonOutput {
				data, _ := json.MarshalIndent(task, "", "  ")
				fmt.Println(string(data))
				return
			}

			fmt.Printf("Task: %v\n", task["name"])
			fmt.Printf("Status: %v\n", task["status"])
			fmt.Printf("Priority: %v\n", task["priority"])
			fmt.Printf("Points: %v\n", task["points_cost"])
			if nodeID, ok := task["node_id"]; ok && nodeID != nil {
				fmt.Printf("Node: %v\n", nodeID)
			}
		},
	}
}

// newCancelCmd creates the task cancel command.
func newCancelCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "cancel [task-id]",
		Short: "Cancel a task",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			server, _ := cmd.Root().PersistentFlags().GetString("server")
			token, _ := cmd.Root().PersistentFlags().GetString("token")

			apiClient := client.NewClient(server, token)

			err := apiClient.CancelTask(args[0])
			if err != nil {
				color.Red("Error: %v", err)
				return
			}

			color.Green("Task %s cancelled", args[0])
		},
	}
}

// newLogsCmd creates the task logs command.
func newLogsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "logs [task-id]",
		Short: "Get task logs",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			server, _ := cmd.Root().PersistentFlags().GetString("server")
			token, _ := cmd.Root().PersistentFlags().GetString("token")

			apiClient := client.NewClient(server, token)

			result, err := apiClient.GetTaskLogs(args[0])
			if err != nil {
				color.Red("Error: %v", err)
				return
			}

			if output, ok := result["output"]; ok {
				fmt.Println(output)
			}
		},
	}
}
