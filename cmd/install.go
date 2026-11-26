package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/elmhuangyu/dotman/pkg/config"
	"github.com/elmhuangyu/dotman/pkg/logger"
	"github.com/elmhuangyu/dotman/pkg/module"
	dotmanState "github.com/elmhuangyu/dotman/pkg/state"
)

var (
	dryRunFlag      bool
	forceFlag       bool
	mkdirFlag       bool
	ignoreStateFlag bool
)

// installCmd represents the install command
var installCmd = &cobra.Command{
	Use:   "install",
	Short: "Install dotfiles to the system",
	Long: `Install dotfiles from the configured dotfiles directory to the system.
This command copies and links configuration files to their appropriate locations.

The install command validates the new configuration first and only then applies it
differentially: links that are no longer configured are removed, correct ones are kept.
If validation fails, the existing installation is left untouched.`,
	SilenceUsage:  true,
	SilenceErrors: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		dotfilesDir, err := getDotfilesDir()
		if err != nil {
			return err
		}
		return installWithOptions(dotfilesDir, dryRunFlag, forceFlag, mkdirFlag, ignoreStateFlag)
	},
}

// install performs the dotfiles installation
func install(dotfilesDir string, dryRun, force, mkdir bool) error {
	return installWithOptions(dotfilesDir, dryRun, force, mkdir, false)
}

func installWithOptions(dotfilesDir string, dryRun, force, mkdir, ignoreState bool) error {
	log := logger.GetLogger()

	// Log which mode we're running in
	if force {
		mkdir = true
	}
	if dryRun {
		log.Info().Msg("Running in dry-run mode - no changes will be made")
		if force {
			log.Info().Msg("Force mode - existing files would be overwritten")
		}
	} else if force {
		log.Info().Msg("Running in force mode - existing files will be overwritten")
	}

	log.Info().Str("dotfiles_dir", dotfilesDir).Msg("Loading configuration")

	cfg, err := config.LoadDir(dotfilesDir)
	if err != nil {
		return err
	}

	log.Info().Int("modules", len(cfg.Modules)).Msg("Configuration loaded successfully")

	// Ensure vars map is not nil
	vars := cfg.RootConfig.Vars
	if vars == nil {
		vars = make(map[string]string)
	}

	// Perform dry-run validation
	if dryRun {
		var stateFile *dotmanState.StateFile
		if !ignoreState {
			statePath, err := dotmanState.ResolveStatePath(dotfilesDir)
			if err != nil {
				return fmt.Errorf("failed to resolve state path: %w", err)
			}
			stateFile, err = dotmanState.LoadStateFile(statePath)
			if err != nil {
				return fmt.Errorf("failed to load state file %s: %w (fix or remove the state file, or pass --ignore-state to proceed without it)", statePath, err)
			}
		}
		result, err := module.ValidateWithState(cfg.Modules, vars, mkdir, force, stateFile)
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
		Mkdir:       mkdir,
		Force:       force,
		IgnoreState: ignoreState,
		Vars:        vars,
		StatePath:   dotfilesDir,
	}

	// Perform installation using the new configuration
	installResult, err := module.InstallWithConfig(cfg.Modules, installConfig)
	if err != nil {
		return fmt.Errorf("installation failed: %w", err)
	}

	// Log installation results
	log.Info().Msg(installResult.Summary)

	if !installResult.IsSuccess {
		if !force {
			if conflicts := listConflicts(dotfilesDir, cfg.Modules, vars, mkdir, ignoreState); len(conflicts) > 0 {
				for _, c := range conflicts {
					log.Error().Msgf("Conflict: %s", c)
				}
				return fmt.Errorf("installation failed: %v (use --force to overwrite; conflicting files: %s)",
					installResult.Errors, strings.Join(conflicts, ", "))
			}
		}
		return fmt.Errorf("installation failed: %v", installResult.Errors)
	}

	return nil
}

// listConflicts returns the target paths that would be overwritten by an install.
func listConflicts(dotfilesDir string, modules []config.ModuleConfig, vars map[string]string, mkdir, ignoreState bool) []string {
	var stateFile *dotmanState.StateFile
	if !ignoreState {
		if statePath, err := dotmanState.StateFilePath(dotfilesDir); err == nil {
			if loaded, err := dotmanState.LoadStateFile(statePath); err == nil {
				stateFile = loaded
			}
		}
	}
	result, err := module.ValidateWithState(modules, vars, mkdir, false, stateFile)
	if err != nil || result == nil {
		return nil
	}
	var targets []string
	for _, op := range result.ForceLinkOperations {
		targets = append(targets, op.Target)
	}
	for _, op := range result.ForceTemplateOps {
		targets = append(targets, op.Target)
	}
	return targets
}

func init() {
	installCmd.Flags().BoolVar(&dryRunFlag, "dry-run", false, "Show what would be installed without making changes")
	installCmd.Flags().BoolVarP(&forceFlag, "force", "f", false, "Force installation by overwriting existing files")
	installCmd.Flags().BoolVar(&mkdirFlag, "mkdir", false, "Create missing target directories during installation")
	installCmd.Flags().BoolVar(&ignoreStateFlag, "ignore-state", false, "Ignore an unreadable or corrupted state file")
}
