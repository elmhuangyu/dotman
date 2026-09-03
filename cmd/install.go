package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/elmhuangyu/dotman/pkg/config"
	"github.com/elmhuangyu/dotman/pkg/logger"
	"github.com/elmhuangyu/dotman/pkg/module"
)

var (
	dryRunFlag bool
	forceFlag  bool
	mkdirFlag  bool
)

// installCmd represents the install command
var installCmd = &cobra.Command{
	Use:   "install",
	Short: "Install dotfiles to the system",
	Long: `Install dotfiles from the configured dotfiles directory to the system.
This command copies and links configuration files to their appropriate locations.

The install command automatically runs a cleanup phase (uninstall) before installation
to ensure a clean state and prevent conflicts from previous installations.`,
	SilenceUsage:  true,
	SilenceErrors: true,
	PreRunE: func(cmd *cobra.Command, args []string) error {
		// Validate mutually exclusive flags
		if dryRunFlag && forceFlag {
			return fmt.Errorf("only one of --dry-run or --force can be used at a time")
		}

		return nil
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		dotfilesDir, err := getDotfilesDir()
		if err != nil {
			return err
		}
		return install(dotfilesDir, dryRunFlag, forceFlag, mkdirFlag)
	},
}

// install performs the dotfiles installation
func install(dotfilesDir string, dryRun, force, mkdir bool) error {
	log := logger.GetLogger()

	// Log which mode we're running in
	if dryRun {
		log.Info().Msg("Running in dry-run mode - no changes will be made")
	} else if force {
		mkdir = true
		log.Info().Msg("Running in force mode - existing files will be overwritten")
	}

	log.Info().Str("dotfiles_dir", dotfilesDir).Msg("Loading configuration")

	cfg, err := config.LoadDir(dotfilesDir)
	if err != nil {
		return err
	}

	log.Info().Int("modules", len(cfg.Modules)).Msg("Configuration loaded successfully")

	// Run cleanup phase (uninstall) before installation if not in dry-run mode
	if !dryRun {
		log.Info().Msg("Running cleanup phase - removing previous installations")
		uninstallResult, err := module.Uninstall(dotfilesDir)
		if err != nil {
			log.Warn().Err(err).Msg("Cleanup phase failed, proceeding with installation")
		} else {
			log.Info().Msg("Cleanup phase completed")
			if uninstallResult != nil {
				log.Info().Msg(uninstallResult.Summary)
			}
		}
		log.Info().Msg("Starting installation phase")
	}

	// Ensure vars map is not nil
	vars := cfg.RootConfig.Vars
	if vars == nil {
		vars = make(map[string]string)
	}

	// Perform dry-run validation
	if dryRun {
		result, err := module.Validate(cfg.Modules, vars, mkdir, force)
		if err != nil {
			return fmt.Errorf("validation failed: %w", err)
		}

		// Log the results
		module.LogValidateResult(result)

		// Return error if validation failed
		if !result.IsValid {
			forceOps := len(result.ForceLinkOperations) + len(result.ForceTemplateOps)
			return fmt.Errorf("validation failed with %d errors and %d conflicts", len(result.Errors), forceOps)
		}

		log.Info().Msg("Dry-run completed successfully - no changes were made")
		return nil
	}

	// Create install configuration
	installConfig := &module.InstallConfig{
		Mkdir:     mkdir,
		Force:     force,
		DryRun:    false,
		Vars:      vars,
		StatePath: dotfilesDir,
	}

	// Perform installation using the new configuration
	installResult, err := module.InstallWithConfig(cfg.Modules, installConfig)
	if err != nil {
		return fmt.Errorf("installation failed: %w", err)
	}

	// Log installation results
	log.Info().Msg(installResult.Summary)

	if !installResult.IsSuccess {
		return fmt.Errorf("installation failed: %v", installResult.Errors)
	}

	return nil
}

func init() {
	installCmd.Flags().BoolVar(&dryRunFlag, "dry-run", false, "Show what would be installed without making changes")
	installCmd.Flags().BoolVarP(&forceFlag, "force", "f", false, "Force installation by overwriting existing files")
	installCmd.Flags().BoolVar(&mkdirFlag, "mkdir", false, "Create missing target directories during installation")
}
