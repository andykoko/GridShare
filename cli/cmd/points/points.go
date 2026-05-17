// Package points provides points management commands for GridShare CLI.
package points

import (
	"fmt"
	"os"

	"github.com/fatih/color"
	"github.com/olekukonko/tablewriter"
	"github.com/spf13/cobra"

	"github.com/gridshare/cli/internal/client"
)

// NewPointsCmd creates the points command.
func NewPointsCmd() *cobra.Command {
	pointsCmd := &cobra.Command{
		Use:   "points",
		Short: "Manage points balance",
		Long:  "Check your points balance and view transaction history.",
	}

	pointsCmd.AddCommand(newBalanceCmd())
	pointsCmd.AddCommand(newHistoryCmd())

	return pointsCmd
}

// newBalanceCmd creates the points balance command.
func newBalanceCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "balance",
		Short: "Check points balance",
		Run: func(cmd *cobra.Command, args []string) {
			server, _ := cmd.Root().PersistentFlags().GetString("server")
			token, _ := cmd.Root().PersistentFlags().GetString("token")

			apiClient := client.NewClient(server, token)

			balance, err := apiClient.GetPointsBalance()
			if err != nil {
				color.Red("Error: %v", err)
				return
			}

			color.Cyan("Points Balance: %v", balance["points"])
			fmt.Printf("Total Earned: %v\n", balance["total_earned"])
			fmt.Printf("Total Spent: %v\n", balance["total_spent"])
		},
	}
}

// newHistoryCmd creates the points history command.
func newHistoryCmd() *cobra.Command {
	var page int

	cmd := &cobra.Command{
		Use:   "history",
		Short: "View points transaction history",
		Run: func(cmd *cobra.Command, args []string) {
			server, _ := cmd.Root().PersistentFlags().GetString("server")
			token, _ := cmd.Root().PersistentFlags().GetString("token")

			apiClient := client.NewClient(server, token)

			history, err := apiClient.GetPointsHistory(page)
			if err != nil {
				color.Red("Error: %v", err)
				return
			}

			table := tablewriter.NewWriter(os.Stdout)
			table.SetHeader([]string{"ID", "Type", "Amount", "Balance After", "Description", "Date"})
			table.SetBorder(false)

			for _, tx := range history {
				amount := fmt.Sprintf("%v", tx["amount"])
				if amt, ok := tx["amount"].(float64); ok && amt >= 0 {
					amount = fmt.Sprintf("+%.0f", amt)
				}
				table.Append([]string{
					fmt.Sprintf("%v", tx["id"]),
					fmt.Sprintf("%v", tx["type"]),
					amount,
					fmt.Sprintf("%v", tx["balance_after"]),
					fmt.Sprintf("%v", tx["description"]),
					fmt.Sprintf("%v", tx["created_at"]),
				})
			}

			table.Render()
		},
	}

	cmd.Flags().IntVarP(&page, "page", "p", 1, "Page number")

	return cmd
}
