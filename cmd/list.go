package cmd

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/Salty-Bear/syntra-cli/internal/tunnel"
	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all active tunnels",
	Long:  `Display a list of all currently active tunnels for the current user.`,
	Aliases: []string{"ls"},
	Run: runList,
}

func runList(cmd *cobra.Command, args []string) {
	serverURL, _ := cmd.Flags().GetString("server")
	userID, _ := cmd.Flags().GetString("user")

	if userID == "" {
		userID = generateUserID()
	}

	client := tunnel.NewAPIClient(serverURL)
	tunnels, err := client.GetUserTunnels(userID)
	if err != nil {
		checkError(fmt.Errorf("failed to fetch tunnels: %w", err))
	}

	if len(tunnels) == 0 {
		color.New(color.FgYellow).Println("📭 No active tunnels found")
		return
	}

	// Print header
	color.New(color.FgCyan, color.Bold).Printf("🚇 Active Tunnels (%d)\n\n", len(tunnels))

	// Create table writer
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	
	// Print table header
	fmt.Fprintln(w, "TUNNEL ID\tPUBLIC URL\tLOCAL PORT\tSTATUS\tCREATED")
	fmt.Fprintln(w, "─────────\t──────────\t──────────\t──────\t───────")

	// Print tunnel data
	for _, tunnel := range tunnels {
		status := tunnel.Status
		if status == "active" {
			status = color.GreenString("●") + " " + status
		} else {
			status = color.RedString("●") + " " + status
		}

		fmt.Fprintf(w, "%s\t%s\t%d\t%s\t%s\n",
			tunnel.ID[:8]+"...",
			tunnel.PublicURL,
			tunnel.LocalPort,
			status,
			tunnel.CreatedAt.Format("15:04:05"),
		)
	}

	w.Flush()
	fmt.Println()
}