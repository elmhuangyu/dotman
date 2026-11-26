package module

import (
	"github.com/elmhuangyu/dotman/pkg/module/filesystem"
	"github.com/elmhuangyu/dotman/pkg/module/state"
)

// UninstallResult contains the results of an uninstallation
type UninstallResult struct {
	IsSuccess         bool
	Summary           string
	Errors            []string
	RemovedLinks      []FileOperation
	SkippedLinks      []OperationResult
	RemovedGenerated  []FileOperation
	SkippedGenerated  []OperationResult
	BackedUpGenerated []OperationResult
	FailedRemovals    []OperationResult
}

// Uninstall performs the uninstallation of dotfiles using the state file
func Uninstall(dotfilesDir string) (*UninstallResult, error) {
	config := &UninstallConfig{
		BackupModified: true, // Default to backing up modified files
		StatePath:      dotfilesDir,
	}
	return UninstallWithConfig(config)
}

// UninstallWithConfig performs uninstallation using the provided configuration
func UninstallWithConfig(config *UninstallConfig) (*UninstallResult, error) {
	// Initialize dependencies
	fileOp := filesystem.NewOperator()
	stateMgr := state.NewStateManager()

	// Create uninstaller
	uninstaller := NewUninstaller(fileOp, stateMgr)

	// Create request
	req := &UninstallRequest{
		DotfilesDir:    config.StatePath,
		BackupModified: config.BackupModified,
	}

	// Perform uninstallation
	return uninstaller.Uninstall(req)
}
