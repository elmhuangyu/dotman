package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/elmhuangyu/dotman/pkg/logger"
	"github.com/elmhuangyu/dotman/pkg/module"
)

var adoptModuleFlag string

var adoptCmd = &cobra.Command{
	Use:   "adopt <target-file>",
	Short: "Adopt an existing file into a dotman module",
	Long: `Move an existing regular file into a dotman module directory, replace it
with a symlink pointing to the module file, and record it in state.yaml.`,
	Args:          cobra.ExactArgs(1),
	SilenceUsage:  true,
	SilenceErrors: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		dotfilesDir, err := getDotfilesDir()
		if err != nil {
			return err
		}
		res, err := module.Adopt(dotfilesDir, adoptModuleFlag, args[0])
		if err != nil {
			return fmt.Errorf("adopt failed: %w", err)
		}
		log := logger.GetLogger()
		if res.NoOp {
			log.Info().Str("source", res.Source).Str("target", res.Target).Msg("Target is already adopted")
		} else {
			log.Info().Str("source", res.Source).Str("target", res.Target).Msg("File adopted successfully")
		}
		return nil
	},
}

func init() {
	adoptCmd.Flags().StringVarP(&adoptModuleFlag, "module", "m", "", "Module name to adopt the file into (required)")
	_ = adoptCmd.MarkFlagRequired("module")
}
