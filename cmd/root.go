package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/elmhuangyu/dotman/pkg/logger"
)

var (
	debugFlag bool
	dirFlag   string
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "dotman",
	Short: "A dotfile management and installation tool",
	Long: `dotman is a CLI tool for managing and installing dotfiles.
It provides commands to install and uninstall dotfile configurations.`,
	// Errors are printed exactly once, by Execute, via the logger.
	SilenceErrors: true,
	SilenceUsage:  true,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		// Set debug mode if flag is provided
		if debugFlag {
			logger.SetDebugMode()
		}

		// Only install/uninstall need the dotfiles directory; help, completion
		// and --version must work on a fresh machine.
		if !needsDotfilesDir(cmd) {
			return nil
		}

		log := logger.GetLogger()
		_, err := getDotfilesDir()
		if err != nil {
			log.Error().Err(err).Msg("Failed to determine dotfiles directory")
			return err
		}
		return nil
	},
}

// needsDotfilesDir reports whether cmd requires the dotfiles directory to exist.
func needsDotfilesDir(cmd *cobra.Command) bool {
	switch cmd.Name() {
	case "install", "uninstall", "status", "adopt":
		return true
	}
	return false
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		log := logger.GetLogger()
		log.Error().Msg(err.Error())
		os.Exit(1)
	}
}

func init() {
	rootCmd.Version = currentVersion()

	// Global flags
	rootCmd.PersistentFlags().BoolVar(&debugFlag, "debug", false, "Enable debug logging")
	rootCmd.PersistentFlags().StringVar(&dirFlag, "dir", "", "Custom dotfiles directory (default: $HOME/.config/dotfiles)")

	// Add subcommands
	rootCmd.AddCommand(installCmd)
	rootCmd.AddCommand(uninstallCmd)
	rootCmd.AddCommand(statusCmd)
	rootCmd.AddCommand(adoptCmd)
}

// getDotfilesDir returns the dotfiles directory based on flag or default
func getDotfilesDir() (string, error) {
	if dirFlag != "" {
		return dirFlag, nil
	}
	dir, err := getDefaultDotfilesDir()
	if err != nil {
		return "", err
	}
	if dir == "" {
		return "", fmt.Errorf("no dotfiles directory found: neither ~/dotfiles nor ~/.config/dotfiles exist")
	}
	return dir, nil
}

// getDefaultDotfilesDir returns the default dotfiles directory
func getDefaultDotfilesDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("cannot determine home directory (use --dir to set the dotfiles directory): %w", err)
	}

	// Check if ~/dotfiles exists
	dotfilesDir := filepath.Join(home, "dotfiles")
	if info, err := os.Stat(dotfilesDir); err == nil && info.IsDir() {
		return dotfilesDir, nil
	}

	// Check if ~/.config/dotfiles exists
	configDir := filepath.Join(home, ".config", "dotfiles")
	if info, err := os.Stat(configDir); err == nil && info.IsDir() {
		return configDir, nil
	}

	return "", nil
}
