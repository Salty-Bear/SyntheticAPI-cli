package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/Salty-Bear/syntra-cli/internal/config"
	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Manage Syntra CLI configuration",
	Long:  `Configure default settings for the Syntra CLI including server URL, authentication, and preferences.`,
}

var configSetCmd = &cobra.Command{
	Use:   "set [key] [value]",
	Short: "Set a configuration value",
	Args:  cobra.ExactArgs(2),
	Example: `  # Set default server URL
  syntra config set server wss://api.syntra.dev

  # Set default user ID
  syntra config set user my-user-id

  # Set default region
  syntra config set region eu`,
	Run: runConfigSet,
}

var configGetCmd = &cobra.Command{
	Use:   "get [key]",
	Short: "Get a configuration value",
	Args:  cobra.ExactArgs(1),
	Example: `  # Get current server URL
  syntra config get server

  # Get current user ID
  syntra config get user`,
	Run: runConfigGet,
}

var configListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all configuration values",
	Aliases: []string{"ls"},
	Run: runConfigList,
}

var configResetCmd = &cobra.Command{
	Use:   "reset",
	Short: "Reset configuration to defaults",
	Run: runConfigReset,
}

func init() {
	configCmd.AddCommand(configSetCmd)
	configCmd.AddCommand(configGetCmd)
	configCmd.AddCommand(configListCmd)
	configCmd.AddCommand(configResetCmd)
}

func runConfigSet(cmd *cobra.Command, args []string) {
	key := args[0]
	value := args[1]

	cfg, err := config.Load()
	if err != nil {
		cfg = config.Default()
	}

	switch key {
	case "server":
		cfg.Server = value
	case "user":
		cfg.UserID = value
	case "region":
		cfg.Region = value
	case "verbose":
		cfg.Verbose = value == "true"
	default:
		checkError(fmt.Errorf("unknown configuration key: %s", key))
	}

	if err := config.Save(cfg); err != nil {
		checkError(fmt.Errorf("failed to save configuration: %w", err))
	}

	color.New(color.FgGreen).Printf("✅ Set %s = %s\n", key, value)
}

func runConfigGet(cmd *cobra.Command, args []string) {
	key := args[0]

	cfg, err := config.Load()
	if err != nil {
		cfg = config.Default()
	}

	var value string
	switch key {
	case "server":
		value = cfg.Server
	case "user":
		value = cfg.UserID
	case "region":
		value = cfg.Region
	case "verbose":
		if cfg.Verbose {
			value = "true"
		} else {
			value = "false"
		}
	default:
		checkError(fmt.Errorf("unknown configuration key: %s", key))
	}

	fmt.Println(value)
}

func runConfigList(cmd *cobra.Command, args []string) {
	cfg, err := config.Load()
	if err != nil {
		cfg = config.Default()
	}

	color.New(color.FgCyan, color.Bold).Println("🔧 Syntra CLI Configuration:")
	fmt.Println()
	fmt.Printf("server:  %s\n", cfg.Server)
	fmt.Printf("user:    %s\n", cfg.UserID)
	fmt.Printf("region:  %s\n", cfg.Region)
	fmt.Printf("verbose: %t\n", cfg.Verbose)
	fmt.Println()

	configPath, _ := config.GetConfigPath()
	color.New(color.FgWhite).Printf("📁 Config file: %s\n", configPath)
}

func runConfigReset(cmd *cobra.Command, args []string) {
	configPath, err := config.GetConfigPath()
	if err != nil {
		checkError(fmt.Errorf("failed to get config path: %w", err))
	}

	// Remove config file
	if err := os.Remove(configPath); err != nil && !os.IsNotExist(err) {
		checkError(fmt.Errorf("failed to remove config file: %w", err))
	}

	// Create config directory if it doesn't exist
	configDir := filepath.Dir(configPath)
	if err := os.MkdirAll(configDir, 0755); err != nil {
		checkError(fmt.Errorf("failed to create config directory: %w", err))
	}

	// Save default configuration
	defaultCfg := config.Default()
	if err := config.Save(defaultCfg); err != nil {
		checkError(fmt.Errorf("failed to save default configuration: %w", err))
	}

	color.New(color.FgGreen).Println("✅ Configuration reset to defaults")
}