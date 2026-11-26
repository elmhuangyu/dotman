package cmd

import (
	"fmt"
	"io"

	"github.com/spf13/cobra"

	"github.com/elmhuangyu/dotman/pkg/config"
	"github.com/elmhuangyu/dotman/pkg/module"
	"github.com/elmhuangyu/dotman/pkg/module/template"
	dotmanState "github.com/elmhuangyu/dotman/pkg/state"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show link status of configured dotfiles",
	Long: `Inspect all configured modules and the state file to report whether each
dotfile is linked, unlinked, drifted, modified, or stale in state.
Exits with a non-zero status code when any discrepancy is detected.`,
	SilenceUsage:  true,
	SilenceErrors: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		dotfilesDir, err := getDotfilesDir()
		if err != nil {
			return err
		}
		return runStatus(dotfilesDir, cmd.OutOrStdout())
	},
}

func runStatus(dotfilesDir string, out io.Writer) error {
	cfg, err := config.LoadDir(dotfilesDir)
	if err != nil {
		return err
	}

	vars := cfg.RootConfig.Vars
	if vars == nil {
		vars = make(map[string]string)
	}

	statePath, err := dotmanState.ResolveStatePath(dotfilesDir)
	if err != nil {
		return fmt.Errorf("failed to resolve state path: %w", err)
	}
	stateFile, err := dotmanState.LoadStateFile(statePath)
	if err != nil {
		return fmt.Errorf("failed to load state file %s: %w", statePath, err)
	}

	report, err := module.CheckStatus(cfg.Modules, vars, stateFile, template.NewRenderer())
	if err != nil {
		return fmt.Errorf("status check failed: %w", err)
	}

	driftCount := 0
	for _, entry := range report.Entries {
		if entry.Status != module.StatusLinked {
			driftCount++
		}
		_, _ = fmt.Fprintf(out, "[%-8s] %s: %s (%s)\n", entry.Status, entry.Module, entry.Target, entry.Detail)
	}

	if report.HasDrift {
		return fmt.Errorf("drift detected: %d/%d entries out of sync", driftCount, len(report.Entries))
	}
	return nil
}
