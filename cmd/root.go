package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "syntra",
	Short: "Syntra CLI - Expose your local services to the internet",
	Long: `Syntra CLI is a command-line tool that creates secure tunnels to your localhost,
allowing you to expose local web services to the internet instantly.

Similar to ngrok, Syntra provides:
- Secure HTTPS tunnels
- Custom subdomains  
- Real-time request inspection
- Traffic analytics
- Multiple tunnel support`,
	Example: `  # Expose port 3000 to the internet
  syntra tunnel 3000

  # Expose port 8080 with custom auth
  syntra tunnel 8080 --auth user:pass

  # List active tunnels
  syntra list

  # Stop a specific tunnel
  syntra stop <tunnel-id>`,
}

// Execute runs the root command
func Execute() error {
	return rootCmd.Execute()
}

func init() {
	// Global flags
	rootCmd.PersistentFlags().StringP("server", "s", "wss://api.syntra.dev", "Syntra server URL")
	rootCmd.PersistentFlags().StringP("user", "u", "", "User ID for tunnel authentication")
	rootCmd.PersistentFlags().BoolP("verbose", "v", false, "Enable verbose logging")
	
	// Add subcommands
	rootCmd.AddCommand(tunnelCmd)
	rootCmd.AddCommand(listCmd)
	rootCmd.AddCommand(stopCmd)
	rootCmd.AddCommand(statusCmd)
	rootCmd.AddCommand(configCmd)
}

func checkError(err error) {
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}