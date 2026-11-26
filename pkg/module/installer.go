package module

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/elmhuangyu/dotman/pkg/config"
	"github.com/elmhuangyu/dotman/pkg/logger"
	"github.com/elmhuangyu/dotman/pkg/module/filesystem"
	"github.com/elmhuangyu/dotman/pkg/module/state"
	"github.com/elmhuangyu/dotman/pkg/module/template"
	dotmanState "github.com/elmhuangyu/dotman/pkg/state"
)

// InstallRequest contains the parameters for an installation request
type InstallRequest struct {
	Modules     []config.ModuleConfig
	RootVars    map[string]string
	Mkdir       bool
	Force       bool
	IgnoreState bool
	DotfilesDir string
}

// Installer handles the installation of dotfiles
type Installer struct {
	fileOp   filesystem.FileOperator
	template template.TemplateRenderer
	stateMgr state.StateManager
}

// NewInstaller creates a new Installer instance
func NewInstaller(fileOp filesystem.FileOperator, templateRenderer template.TemplateRenderer, stateMgr state.StateManager) *Installer {
	return &Installer{
		fileOp:   fileOp,
		template: templateRenderer,
		stateMgr: stateMgr,
	}
}

// Install performs the installation of dotfiles
func (i *Installer) Install(req *InstallRequest) (*InstallResult, error) {
	log := logger.GetLogger()

	// Initialize filesystem operators
	symlinkMgr := filesystem.NewSymlinkManager(i.fileOp)
	backupMgr := filesystem.NewBackupManager(i.fileOp)

	log.Info().Int("modules", len(req.Modules)).Msg("Starting installation")

	// Initialize state file
	var stateFile *dotmanState.StateFile
	var statePath string
	var err error

	if req.DotfilesDir != "" {
		statePath, err = dotmanState.ResolveStatePath(req.DotfilesDir)
		if err != nil {
			return nil, fmt.Errorf("failed to resolve state path: %w", err)
		}
		unlock, err := dotmanState.LockStateFile(statePath)
		if err != nil {
			return nil, fmt.Errorf("failed to lock state file: %w", err)
		}
		defer unlock()

		if req.IgnoreState {
			log.Warn().Str("state_path", statePath).Msg("Ignoring existing state file due to --ignore-state")
			stateFile = dotmanState.NewStateFile()
		} else {
			stateFile, err = i.stateMgr.Load(statePath)
			if err != nil {
				return nil, fmt.Errorf("failed to load state file %s: %w (fix or remove the state file, or pass --ignore-state to proceed without it)", statePath, err)
			}
			if stateFile == nil {
				stateFile = dotmanState.NewStateFile()
			}
		}
	}

	// First validate the installation
	validation, err := ValidateWithRenderer(req.Modules, req.RootVars, req.Mkdir, req.Force, stateFile, i.template)
	if err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	result := &InstallResult{
		IsSuccess: true,
		Errors:    []string{},
	}

	// Check for validation errors or conflicts - if any exist, fail the installation
	if len(validation.Errors) > 0 {
		result.IsSuccess = false
		result.Errors = validation.Errors
		result.Summary = fmt.Sprintf("Installation failed: %d validation errors", len(validation.Errors))
		return result, nil
	}

	// Check for conflicts in the operations
	forceOps := len(validation.ForceLinkOperations) + len(validation.ForceTemplateOps)
	if forceOps > 0 && !req.Force {
		result.IsSuccess = false
		result.Errors = append(result.Errors, "conflicts detected - installation would overwrite existing files")
		result.Summary = "Installation failed: conflicts detected"
		return result, nil
	}

	stateDirty := false
	saveState := func() {
		if !stateDirty || stateFile == nil || statePath == "" {
			return
		}
		if err := i.stateMgr.Save(statePath, stateFile); err != nil {
			log.Warn().Err(err).Msg("Failed to save state file")
		} else {
			stateDirty = false
		}
	}
	defer saveState()

	// Validation passed: from here on we apply changes. Remove only the state entries
	// that are no longer part of the new mapping.
	if stateFile != nil {
		dirty, err := i.removeStaleEntries(stateFile, validation, symlinkMgr, backupMgr)
		if dirty {
			stateDirty = true
		}
		if err != nil {
			return nil, fmt.Errorf("cleanup of previous installation failed: %w", err)
		}
	}

	result.SkippedLinks = validation.SkipOperations

	// Record skipped files in state file (entries that are already tracked stay untouched)
	for _, operation := range validation.SkipOperations {
		if stateFile != nil && !hasMapping(stateFile, operation.Source, operation.Target) {
			if err := i.stateMgr.AddMapping(stateFile, operation.Source, operation.Target, dotmanState.TypeLink); err != nil {
				log.Warn().Err(err).Msg("Failed to add mapping to state file for skipped operation")
			} else {
				stateDirty = true
			}
		}
		log.Info().Str("source", operation.Source).Str("target", operation.Target).Msg("Skipped (correct symlink already exists)")
	}

	// Perform the installation of symlinks
	if i.installSymlinks(validation.CreateOperations, symlinkMgr, req.Mkdir, stateFile, statePath, result) {
		stateDirty = true
	}

	// Perform template file generation
	if i.installTemplates(validation.CreateTemplateOps, req.RootVars, req.Mkdir, stateFile, statePath, result) {
		stateDirty = true
	}

	// Handle force operations (both links and templates)
	if req.Force {
		if i.handleForceOperations(validation.ForceLinkOperations, validation.ForceTemplateOps, symlinkMgr, backupMgr, req.RootVars, req.Mkdir, stateFile, statePath, result) {
			stateDirty = true
		}
	}

	saveState()

	// Generate summary
	if result.IsSuccess {
		result.Summary = fmt.Sprintf("Installation successful: %d symlinks created, %d template files generated, %d skipped", len(result.CreatedLinks), len(result.CreatedTemplates), len(result.SkippedLinks))
	} else {
		result.Summary = fmt.Sprintf("Installation failed: %d errors", len(result.Errors))
	}

	log.Info().Bool("success", result.IsSuccess).Msg("Installation completed")

	return result, nil
}

// installSymlinks installs regular symlinks and reports whether stateFile was modified.
func (i *Installer) installSymlinks(ops []FileOperation, symlinkMgr *filesystem.SymlinkManager, mkdir bool, stateFile *dotmanState.StateFile, _ string, result *InstallResult) bool {
	log := logger.GetLogger()
	dirty := false

	for _, operation := range ops {

		if err := symlinkMgr.CreateSymlinkWithMkdir(operation.Source, operation.Target, mkdir); err != nil {
			result.IsSuccess = false
			result.Errors = append(result.Errors, fmt.Sprintf("failed to create symlink %s -> %s: %v", operation.Source, operation.Target, err))
		} else {
			// Record successful symlink in state file
			if stateFile != nil {
				if err := i.stateMgr.AddMapping(stateFile, operation.Source, operation.Target, dotmanState.TypeLink); err != nil {
					log.Warn().Err(err).Msg("Failed to add mapping to state file")
				} else {
					dirty = true
				}
			}
		}
		result.CreatedLinks = append(result.CreatedLinks, operation)
		log.Debug().Str("source", operation.Source).Str("target", operation.Target).Msg("Created symlink")

		if !result.IsSuccess {
			break
		}
	}

	return dirty
}

// installTemplates installs template files and reports whether stateFile was modified.
func (i *Installer) installTemplates(ops []FileOperation, vars map[string]string, mkdir bool, stateFile *dotmanState.StateFile, _ string, result *InstallResult) bool {
	log := logger.GetLogger()
	dirty := false

	for _, operation := range ops {
		if err := i.createTemplateFile(operation.Source, operation.Target, vars, mkdir); err != nil {
			result.IsSuccess = false
			result.Errors = append(result.Errors, fmt.Sprintf("failed to create template file %s -> %s: %v", operation.Source, operation.Target, err))
		} else {
			// Record successful template generation in state file
			if stateFile != nil {
				if abs, absErr := filepath.Abs(operation.Target); absErr == nil {
					_ = i.stateMgr.RemoveMappings(stateFile, []string{abs}) // refresh the recorded SHA1
				}
				if err := i.stateMgr.AddMapping(stateFile, operation.Source, operation.Target, dotmanState.TypeGenerated); err != nil {
					log.Warn().Err(err).Msg("Failed to add mapping to state file for template")
				} else {
					dirty = true
				}
			}
			result.CreatedTemplates = append(result.CreatedTemplates, operation)
			log.Debug().Str("source", operation.Source).Str("target", operation.Target).Msg("Created template file")
		}

		if !result.IsSuccess {
			break
		}
	}

	return dirty
}

// handleForceOperations handles force operations for both links and templates and reports whether stateFile was modified.
func (i *Installer) handleForceOperations(forceLinkOps, forceTemplateOps []FileOperation, symlinkMgr *filesystem.SymlinkManager, backupMgr *filesystem.BackupManager, vars map[string]string, mkdir bool, stateFile *dotmanState.StateFile, _ string, result *InstallResult) bool {
	log := logger.GetLogger()
	dirty := false

	// Handle force link operations
	for _, operation := range forceLinkOps {

		_, err := backupMgr.BackupAndReplace(operation.Target, func() error {
			return symlinkMgr.CreateSymlinkWithMkdir(operation.Source, operation.Target, mkdir)
		})
		if err != nil {
			result.IsSuccess = false
			result.Errors = append(result.Errors, fmt.Sprintf("failed to backup and create symlink %s -> %s: %v", operation.Source, operation.Target, err))
		} else {
			// Record successful symlink in state file
			if stateFile != nil {
				if err := i.stateMgr.AddMapping(stateFile, operation.Source, operation.Target, dotmanState.TypeLink); err != nil {
					log.Warn().Err(err).Msg("Failed to add mapping to state file")
				} else {
					dirty = true
				}
			}
			result.CreatedLinks = append(result.CreatedLinks, operation)
			log.Warn().Str("source", operation.Source).Str("target", operation.Target).Msg("Backed up existing file and created symlink")
		}

		if !result.IsSuccess {
			break
		}
	}

	// Handle force template operations
	for _, operation := range forceTemplateOps {
		_, err := backupMgr.BackupAndReplace(operation.Target, func() error {
			return i.createTemplateFile(operation.Source, operation.Target, vars, mkdir)
		})
		if err != nil {
			result.IsSuccess = false
			result.Errors = append(result.Errors, fmt.Sprintf("failed to backup and create template file %s -> %s: %v", operation.Source, operation.Target, err))
		} else {
			// Record successful template generation in state file
			if stateFile != nil {
				if abs, absErr := filepath.Abs(operation.Target); absErr == nil {
					_ = i.stateMgr.RemoveMappings(stateFile, []string{abs}) // refresh the recorded SHA1
				}
				if err := i.stateMgr.AddMapping(stateFile, operation.Source, operation.Target, dotmanState.TypeGenerated); err != nil {
					log.Warn().Err(err).Msg("Failed to add mapping to state file for template")
				} else {
					dirty = true
				}
			}
			result.CreatedTemplates = append(result.CreatedTemplates, operation)
			log.Warn().Str("source", operation.Source).Str("target", operation.Target).Msg("Backed up existing file and created template file")
		}

		if !result.IsSuccess {
			break
		}
	}

	return dirty
}

// createTemplateFile creates a template file by rendering the template and writing to target
func (i *Installer) createTemplateFile(source, target string, vars map[string]string, mkdir bool) error {

	// Ensure target directory exists
	targetDir := filepath.Dir(target)
	if !i.fileOp.FileExists(targetDir) {
		if mkdir {
			if err := i.fileOp.EnsureDirectory(targetDir); err != nil {
				return fmt.Errorf("failed to create target directory %s: %w", targetDir, err)
			}
		} else {
			return fmt.Errorf("target directory does not exist: %s", targetDir)
		}
	}

	// Render the template
	content, err := i.template.Render(source, vars)
	if err != nil {
		return fmt.Errorf("failed to render template: %w", err)
	}

	// Preserve the source file's permission bits (e.g. the executable bit)
	srcInfo, err := os.Stat(source)
	if err != nil {
		return fmt.Errorf("failed to stat template source: %w", err)
	}

	// Write the rendered content atomically to the target file
	if err := filesystem.WriteFileAtomic(target, content, srcInfo.Mode().Perm()); err != nil {
		return fmt.Errorf("failed to write template file: %w", err)
	}

	return nil
}

// hasMapping reports whether the state already tracks the exact source/target pair.
func hasMapping(stateFile *dotmanState.StateFile, source, target string) bool {
	absSource, _ := filepath.Abs(source)
	absTarget, _ := filepath.Abs(target)
	for _, m := range stateFile.Files {
		if m.Source == absSource && m.Target == absTarget {
			return true
		}
	}
	return false
}

// removeStaleEntries removes the installed files tracked in state that are not part of
// the new mapping. Entries that are still wanted are left alone. Any failure to remove an
// entry is returned as an error (the failed entry stays in state).
func (i *Installer) removeStaleEntries(stateFile *dotmanState.StateFile, validation *ValidateResult, symlinkMgr *filesystem.SymlinkManager, backupMgr *filesystem.BackupManager) (bool, error) {
	log := logger.GetLogger()

	keep := make(map[string]bool)
	for _, group := range [][]FileOperation{validation.CreateOperations, validation.CreateTemplateOps, validation.ForceLinkOperations, validation.ForceTemplateOps, validation.SkipOperations} {
		for _, op := range group {
			s, _ := filepath.Abs(op.Source)
			t, _ := filepath.Abs(op.Target)
			keep[s+"\x00"+t] = true
		}
	}

	var dropTargets []string
	var failures []error
	for _, m := range stateFile.Files {
		if keep[m.Source+"\x00"+m.Target] {
			continue
		}

		switch m.Type {
		case dotmanState.TypeGenerated:
			info, err := os.Lstat(m.Target)
			if os.IsNotExist(err) || (err == nil && !info.Mode().IsRegular()) {
				dropTargets = append(dropTargets, m.Target)
				continue
			}
			if err != nil {
				failures = append(failures, fmt.Errorf("failed to stat %s: %w", m.Target, err))
				continue
			}
			if m.SHA1 != "" {
				if cur, err := dotmanState.CalculateSHA1(m.Target); err != nil || cur != m.SHA1 {
					if _, err := backupMgr.CreateBackup(m.Target); err != nil {
						failures = append(failures, fmt.Errorf("failed to back up modified generated file %s: %w", m.Target, err))
						continue
					}
				}
			}
			if err := i.fileOp.RemoveFile(m.Target); err != nil {
				failures = append(failures, fmt.Errorf("failed to remove generated file %s: %w", m.Target, err))
				continue
			}
		default:
			valid, reason, err := symlinkMgr.ValidateSymlink(m.Target, m.Source)
			if err != nil {
				failures = append(failures, fmt.Errorf("failed to validate symlink %s: %w", m.Target, err))
				continue
			}
			if !valid {
				// Not ours anymore (missing or changed by the user): leave it, stop tracking it.
				log.Warn().Str("target", m.Target).Str("reason", reason).Msg("Stale entry no longer matches filesystem, dropping from state")
				dropTargets = append(dropTargets, m.Target)
				continue
			}
			if err := symlinkMgr.RemoveSymlink(m.Target); err != nil {
				failures = append(failures, fmt.Errorf("failed to remove symlink %s: %w", m.Target, err))
				continue
			}
		}
		log.Info().Str("target", m.Target).Msg("Removed stale installed file")
		dropTargets = append(dropTargets, m.Target)
	}

	dirty := false
	if len(dropTargets) > 0 {
		if err := i.stateMgr.RemoveMappings(stateFile, dropTargets); err != nil {
			return false, fmt.Errorf("failed to update state: %w", err)
		}
		dirty = true
	}

	return dirty, errors.Join(failures...)
}
