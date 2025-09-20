package cmd

import (
	"fmt"

	"github.com/Salty-Bear/syntra-cli/internal/tunnel"
	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var stopCmd = &cobra.Command{
	Use:   "stop [tunnel-id]",
	Short: "Stop a specific tunnel",
	Long:  `Stop and disconnect a specific tunnel by its ID.`,
	Args:  cobra.ExactArgs(1),
	Example: `  # Stop a tunnel by ID
  syntra stop abc12345

  # Stop all tunnels for current user
  syntra stop --all`,
	Run: runStop,
}

var stopAll bool

func init() {
	stopCmd.Flags().BoolVar(&stopAll, "all", false, "Stop all tunnels for current user")
}

func runStop(cmd *cobra.Command, args []string) {
	serverURL, _ := cmd.Flags().GetString("server")
	userID, _ := cmd.Flags().GetString("user")

	if userID == "" {
		userID = generateUserID()
	}

	client := tunnel.NewAPIClient(serverURL)

	if stopAll {
		// Stop all tunnels for user
		color.New(color.FgYellow).Println("🛑 Stopping all tunnels...")
		tunnels, err := client.GetUserTunnels(userID)
		if err != nil {
			checkError(fmt.Errorf("failed to fetch tunnels: %w", err))
		}

		if len(tunnels) == 0 {
			color.New(color.FgYellow).Println("📭 No active tunnels to stop")
			return
		}

		for _, tunnel := range tunnels {
			if err := client.StopTunnel(tunnel.ID); err != nil {
				color.New(color.FgRed).Printf("❌ Failed to stop tunnel %s: %v\n", tunnel.ID[:8], err)
			} else {
				color.New(color.FgGreen).Printf("✅ Stopped tunnel %s\n", tunnel.ID[:8])
			}
		}
		return
	}

	// Stop specific tunnel
	tunnelID := args[0]
	color.New(color.FgYellow).Printf("🛑 Stopping tunnel %s...\n", tunnelID)

	if err := client.StopTunnel(tunnelID); err != nil {
		checkError(fmt.Errorf("failed to stop tunnel: %w", err))
	}

	color.New(color.FgGreen).Printf("✅ Tunnel %s stopped successfully\n", tunnelID)
}