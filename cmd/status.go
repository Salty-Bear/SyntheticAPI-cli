package cmd

import (
	"fmt"

	"github.com/Salty-Bear/syntra-cli/internal/tunnel"
	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var statusCmd = &cobra.Command{
	Use:   "status [tunnel-id]",
	Short: "Show status of a specific tunnel",
	Long:  `Display detailed status information for a specific tunnel including analytics and request logs.`,
	Args:  cobra.ExactArgs(1),
	Example: `  # Show status of a specific tunnel
  syntra status abc12345`,
	Run: runStatus,
}

func runStatus(cmd *cobra.Command, args []string) {
	serverURL, _ := cmd.Flags().GetString("server")
	tunnelID := args[0]

	client := tunnel.NewAPIClient(serverURL)
	tunnelInfo, err := client.GetTunnelStatus(tunnelID)
	if err != nil {
		checkError(fmt.Errorf("failed to get tunnel status: %w", err))
	}

	// Print tunnel information
	color.New(color.FgCyan, color.Bold).Printf("🚇 Tunnel Status: %s\n\n", tunnelID)

	fmt.Printf("🆔 Tunnel ID:     %s\n", tunnelInfo.ID)
	fmt.Printf("🌐 Public URL:    %s\n", tunnelInfo.PublicURL)
	fmt.Printf("🏠 Local Port:    %d\n", tunnelInfo.LocalPort)
	
	status := tunnelInfo.Status
	switch status {
	case "active":
		status = color.GreenString("🟢 Active")
	case "connecting":
		status = color.YellowString("🟡 Connecting")
	case "terminated":
		status = color.RedString("🔴 Terminated")
	case "error":
		status = color.RedString("❌ Error")
	}
	fmt.Printf("📊 Status:        %s\n", status)
	
	fmt.Printf("⏰ Created:       %s\n", tunnelInfo.CreatedAt.Format("2006-01-02 15:04:05"))
	fmt.Printf("🕐 Last Activity: %s\n", tunnelInfo.LastActivity.Format("2006-01-02 15:04:05"))
	
	if tunnelInfo.Analytics != nil {
		fmt.Println()
		color.New(color.FgMagenta, color.Bold).Println("📈 Analytics:")
		fmt.Printf("📊 Total Requests:    %d\n", tunnelInfo.Analytics.RequestCount)
		fmt.Printf("📁 Bytes Transferred: %d\n", tunnelInfo.Analytics.BytesTransferred)
		
		if len(tunnelInfo.Analytics.StatusCodes) > 0 {
			fmt.Println("📋 Status Codes:")
			for code, count := range tunnelInfo.Analytics.StatusCodes {
				fmt.Printf("   %d: %d requests\n", code, count)
			}
		}
	}
}