package cmd

import (
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/Salty-Bear/syntra-cli/internal/tunnel"
	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var tunnelCmd = &cobra.Command{
	Use:   "tunnel [port]",
	Short: "Create a secure tunnel to your localhost",
	Long: `Create a secure tunnel that exposes your local service to the internet.
The tunnel will generate a public URL that forwards traffic to your local port.`,
	Args: cobra.ExactArgs(1),
	Example: `  # Expose port 3000
  syntra tunnel 3000

  # Expose port 8080 with authentication
  syntra tunnel 8080 --auth user:pass

  # Expose port 5000 with custom subdomain (if available)
  syntra tunnel 5000 --subdomain myapp`,
	Run: runTunnel,
}

var (
	auth      string
	subdomain string
	region    string
)

func init() {
	tunnelCmd.Flags().StringVar(&auth, "auth", "", "HTTP basic authentication (user:pass)")
	tunnelCmd.Flags().StringVar(&subdomain, "subdomain", "", "Request specific subdomain")
	tunnelCmd.Flags().StringVar(&region, "region", "us", "Tunnel region (us, eu, ap)")
}

func runTunnel(cmd *cobra.Command, args []string) {
	// Parse port
	port, err := strconv.Atoi(args[0])
	if err != nil {
		checkError(fmt.Errorf("invalid port number: %s", args[0]))
	}

	if port < 1 || port > 65535 {
		checkError(fmt.Errorf("port must be between 1 and 65535"))
	}

	// Get flags
	serverURL, _ := cmd.Flags().GetString("server")
	userID, _ := cmd.Flags().GetString("user")
	verbose, _ := cmd.Flags().GetBool("verbose")

	// Generate user ID if not provided
	if userID == "" {
		userID = generateUserID()
	}

	// Create tunnel configuration
	config := &tunnel.Config{
		ServerURL:   serverURL,
		UserID:      userID,
		LocalPort:   port,
		Auth:        auth,
		Subdomain:   subdomain,
		Region:      region,
		Verbose:     verbose,
	}

	// Print startup message
	color.New(color.FgCyan, color.Bold).Printf("🚀 Starting Syntra tunnel...\n\n")
	fmt.Printf("🔗 Local URL:     http://localhost:%d\n", port)
	fmt.Printf("👤 User ID:       %s\n", userID)
	fmt.Printf("🌍 Region:        %s\n", region)
	if auth != "" {
		fmt.Printf("🔐 Auth:          enabled\n")
	}
	fmt.Println()

	// Create and start tunnel
	tunnelClient := tunnel.NewClient(config)
	
	// Handle graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	
	go func() {
		<-sigChan
		color.New(color.FgYellow).Println("\n🛑 Shutting down tunnel...")
		tunnelClient.Close()
		os.Exit(0)
	}()

	if err := tunnelClient.Connect(); err != nil {
		checkError(fmt.Errorf("failed to establish tunnel: %w", err))
	}

	// Keep the tunnel running
	color.New(color.FgGreen, color.Bold).Println("✅ Tunnel established successfully!")
	fmt.Println()
	
	// Print tunnel information
	info := tunnelClient.GetInfo()
	if info != nil {
		color.New(color.FgYellow, color.Bold).Printf("🌐 Public URL:    %s\n", info.PublicURL)
		color.New(color.FgBlue).Printf("🆔 Tunnel ID:     %s\n", info.TunnelID)
		fmt.Printf("⏰ Created:       %s\n", info.CreatedAt.Format("2006-01-02 15:04:05"))
		fmt.Println()
	}

	color.New(color.FgMagenta).Println("📊 Request logs:")
	color.New(color.FgWhite).Println("────────────────────────────────────────")

	// Start request monitoring
	tunnelClient.StartMonitoring()

	// Block until tunnel is closed
	tunnelClient.Wait()
}

func generateUserID() string {
	// Generate a simple user ID based on hostname and timestamp
	hostname, _ := os.Hostname()
	if hostname == "" {
		hostname = "unknown"
	}
	return fmt.Sprintf("%s-%d", hostname, time.Now().Unix())
}