package module

import (
	"crypto/sha1"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/elmhuangyu/dotman/pkg/config"
	"github.com/elmhuangyu/dotman/pkg/logger"
	"github.com/elmhuangyu/dotman/pkg/module/template"
	dotmanState "github.com/elmhuangyu/dotman/pkg/state"
)

// ValidateResult contains the complete results of a dry run
type ValidateResult struct {
	IsValid bool
	Summary string
	Errors  []string
	// Grouped operations by type
	CreateOperations    []FileOperation
	CreateTemplateOps   []FileOperation
	ForceLinkOperations []FileOperation
	ForceTemplateOps    []FileOperation
	SkipOperations      []FileOperation
}

// validateTargetDirectories ensures all target directories and their parents are valid
func validateTargetDirectories(modules []config.ModuleConfig, mkdir bool) []string {
	var errors []string

	for _, module := range modules {
		// Validate target directory structure
		if err := validateDirectoryStructure(module.TargetDir, mkdir, module.Dir); err != nil {
			errors = append(errors, fmt.Sprintf("module %s: %v", module.Dir, err))
		}
	}

	return errors
}

// validateDirectoryStructure validates that a directory and all its parents are directories.
// Symlinked ancestors (e.g. /home -> /var/home, macOS /tmp) are allowed: the path is
// canonicalized first. It is rejected only if it resolves inside protectedDir (the module
// source directory), which would make dotman write generated files into the dotfiles repo.
func validateDirectoryStructure(dir string, mkdir bool, protectedDir string) error {
	// Find the deepest existing path starting from dir
	current := dir
	for {
		_, err := os.Lstat(current)
		if err == nil {
			break
		}
		if !os.IsNotExist(err) {
			return fmt.Errorf("failed to stat %s: %w", current, err)
		}
		if current == dir && !mkdir {
			return fmt.Errorf("target directory does not exist: %s", current)
		}
		parent := filepath.Dir(current)
		if parent == current {
			return nil
		}
		current = parent
	}

	resolved, err := filepath.EvalSymlinks(current)
	if err != nil {
		return fmt.Errorf("failed to resolve path %s: %w", current, err)
	}

	info, err := os.Stat(resolved)
	if err != nil {
		return fmt.Errorf("failed to stat %s: %w", current, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("path %s exists but is not a directory", current)
	}

	if protectedDir != "" {
		if protected, err := filepath.EvalSymlinks(protectedDir); err == nil {
			if rel, err := filepath.Rel(protected, resolved); err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
				return fmt.Errorf("path %s resolves to %s inside the dotfiles module directory %s", current, resolved, protected)
			}
		}
	}

	return nil
}

// ownedOperation decides whether an existing target is owned by dotman according to the
// state file (owned is the state entry for this target) and can therefore be handled
// without treating it as a conflict.
func ownedOperation(source, target string, isTemplate bool, vars map[string]string, info os.FileInfo, owned *dotmanState.FileMapping, renderer template.TemplateRenderer) (FileOperation, bool) {
	absSource, err := filepath.Abs(source)
	if err != nil {
		return FileOperation{}, false
	}

	if isTemplate {
		if owned.Type != dotmanState.TypeGenerated || owned.SHA1 == "" || !info.Mode().IsRegular() {
			return FileOperation{}, false
		}
		current, err := dotmanState.CalculateSHA1(target)
		if err != nil || current != owned.SHA1 {
			return FileOperation{}, false // modified by the user: real conflict
		}
		if owned.Source == absSource {
			if rendered, err := renderer.Render(source, vars); err == nil && fmt.Sprintf("%x", sha1.Sum(rendered)) == current {
				return FileOperation{Type: OperationSkip, Source: source, Target: target, Description: "generated file is up to date"}, true
			}
		}
		return FileOperation{Type: OperationCreateTemplate, Source: source, Target: target, Description: "regenerate template file owned by dotman"}, true
	}

	if owned.Type != dotmanState.TypeLink || info.Mode()&os.ModeSymlink == 0 || owned.Source == absSource {
		return FileOperation{}, false // same source is handled by the regular skip logic
	}
	current, err := os.Readlink(target)
	if err != nil {
		return FileOperation{}, false
	}
	if abs, err := filepath.Abs(current); err != nil || abs != owned.Source {
		return FileOperation{}, false
	}
	return FileOperation{Type: OperationCreateLink, Source: source, Target: target, Description: "replace symlink owned by dotman"}, true
}

// validateFileMappingOwned is validateFileMapping aware of the existing state entry for target.
func validateFileMappingOwned(source, target string, isTemplate bool, vars map[string]string, owned *dotmanState.FileMapping, renderer template.TemplateRenderer) (FileOperation, error) {
	// Check if source file exists
	if _, err := os.Stat(source); os.IsNotExist(err) {
		return FileOperation{}, fmt.Errorf("source file does not exist: %s", source)
	}

	// Check source file info
	sourceInfo, err := os.Lstat(source)
	if err != nil {
		return FileOperation{}, fmt.Errorf("failed to stat source file %s: %w", source, err)
	}

	if sourceInfo.IsDir() {
		return FileOperation{}, fmt.Errorf("source is a directory, not a file: %s", source)
	}

	// For templates, validate template syntax and variables
	if isTemplate {
		if err := renderer.Validate(source, vars); err != nil {
			return FileOperation{}, fmt.Errorf("template validation failed: %w", err)
		}
	}

	// Check if target exists
	targetInfo, err := os.Lstat(target)
	if os.IsNotExist(err) {
		// Target doesn't exist, this is a create operation
		if isTemplate {
			return FileOperation{
				Type:        OperationCreateTemplate,
				Source:      source,
				Target:      target,
				Description: "create new template file",
			}, nil
		} else {
			return FileOperation{
				Type:        OperationCreateLink,
				Source:      source,
				Target:      target,
				Description: "create new symlink",
			}, nil
		}
	} else if err != nil {
		return FileOperation{}, fmt.Errorf("failed to stat target %s: %w", target, err)
	}

	if owned != nil {
		if op, ok := ownedOperation(source, target, isTemplate, vars, targetInfo, owned, renderer); ok {
			return op, nil
		}
	}

	// For templates, we need to check if the target file exists and has correct content
	// For now, treat existing files as conflicts (will be handled by force mode)
	if isTemplate {
		return FileOperation{
			Type:        OperationForceTemplate,
			Source:      source,
			Target:      target,
			Description: "target exists as file (template would overwrite)",
		}, nil
	}

	// Target exists, check if it's a symlink to the correct source
	if targetInfo.Mode()&os.ModeSymlink != 0 {
		// Target is a symlink, check if it points to the correct source
		currentTarget, err := os.Readlink(target)
		if err != nil {
			return FileOperation{}, fmt.Errorf("failed to read symlink %s: %w", target, err)
		}

		// Resolve relative paths for comparison
		absSource, err := filepath.Abs(source)
		if err != nil {
			return FileOperation{}, fmt.Errorf("failed to resolve absolute path for source %s: %w", source, err)
		}

		// A relative link target is relative to the symlink's directory, not the CWD
		if !filepath.IsAbs(currentTarget) {
			currentTarget = filepath.Join(filepath.Dir(target), currentTarget)
		}
		absCurrentTarget, err := filepath.Abs(currentTarget)
		if err != nil {
			return FileOperation{}, fmt.Errorf("failed to resolve absolute path for current target %s: %w", currentTarget, err)
		}

		if absSource == absCurrentTarget {
			// Correct symlink already exists
			return FileOperation{
				Type:        OperationSkip,
				Source:      source,
				Target:      target,
				Description: "correct symlink already exists",
			}, nil
		} else {
			// Symlink exists but points to wrong file, treat as conflict
			return FileOperation{
				Type:        OperationForceLink,
				Source:      source,
				Target:      target,
				Description: fmt.Sprintf("target exists as symlink pointing to wrong file: %s", currentTarget),
			}, nil
		}
	} else {
		// Target exists but is not a symlink
		return FileOperation{
			Type:        OperationForceLink,
			Source:      source,
			Target:      target,
			Description: "target exists as regular file",
		}, nil
	}
}

// validateInstallation performs dry-run validation of the installation
func validateInstallation(modules []config.ModuleConfig, vars map[string]string, mkdir bool, stateFile *dotmanState.StateFile, renderer template.TemplateRenderer) (*struct {
	IsValid    bool
	Mappings   *FileMapping
	Errors     []string
	Operations []FileOperation
}, error) {
	// Build file mappings
	mapping, err := BuildFileMapping(modules)
	if err != nil {
		return nil, fmt.Errorf("failed to build file mappings: %v", err)
	}

	result := &struct {
		IsValid    bool
		Mappings   *FileMapping
		Errors     []string
		Operations []FileOperation
	}{
		IsValid:  true,
		Mappings: mapping,
		Errors:   []string{},
	}

	// Check for target conflicts
	conflicts := mapping.GetTargetConflicts()
	for target, sources := range conflicts {
		result.IsValid = false
		result.Errors = append(result.Errors, fmt.Sprintf("target conflict: %d source files map to the same target %s: %v", len(sources), target, sources))
	}

	ownedByTarget := make(map[string]*dotmanState.FileMapping)
	if stateFile != nil {
		for idx := range stateFile.Files {
			if abs, err := filepath.Abs(stateFile.Files[idx].Target); err == nil {
				ownedByTarget[abs] = &stateFile.Files[idx]
			}
		}
	}

	// Validate the parent directory of every mapped target (module subdirectories included)
	checkedDirs := make(map[string]bool)
	for _, module := range modules {
		checkedDirs[module.TargetDir] = true // already checked by validateTargetDirectories
	}
	for _, target := range mapping.GetAllMappings() {
		dir := filepath.Dir(target)
		if checkedDirs[dir] {
			continue
		}
		checkedDirs[dir] = true
		for _, m := range modules {
			if err := validateDirectoryStructure(dir, mkdir, m.Dir); err != nil {
				result.IsValid = false
				result.Errors = append(result.Errors, fmt.Sprintf("target %s: %v", target, err))
				break
			}
		}
	}

	// Validate each mapping
	for source, target := range mapping.GetAllMappings() {
		var owned *dotmanState.FileMapping
		if abs, err := filepath.Abs(target); err == nil {
			owned = ownedByTarget[abs]
		}
		operation, err := validateFileMappingOwned(source, target, mapping.IsTemplate(source), vars, owned, renderer)
		if err != nil {
			result.IsValid = false
			result.Errors = append(result.Errors, fmt.Sprintf("validation error for %s -> %s: %v", source, target, err))
			continue
		}

		result.Operations = append(result.Operations, operation)
	}

	return result, nil
}

// Validate performs a complete dry-run validation and returns structured results
func Validate(modules []config.ModuleConfig, vars map[string]string, mkdir bool, force bool) (*ValidateResult, error) {
	return ValidateWithState(modules, vars, mkdir, force, nil)
}

// ValidateWithState is Validate taking the existing installation state into account:
// targets owned by dotman (per state) are not treated as conflicts.
func ValidateWithState(modules []config.ModuleConfig, vars map[string]string, mkdir bool, force bool, stateFile *dotmanState.StateFile) (*ValidateResult, error) {
	return ValidateWithRenderer(modules, vars, mkdir, force, stateFile, template.NewRenderer())
}

// ValidateWithRenderer is ValidateWithState using a caller-supplied TemplateRenderer.
func ValidateWithRenderer(modules []config.ModuleConfig, vars map[string]string, mkdir bool, force bool, stateFile *dotmanState.StateFile, renderer template.TemplateRenderer) (*ValidateResult, error) {
	if renderer == nil {
		renderer = template.NewRenderer()
	}
	log := logger.GetLogger()

	log.Info().Int("modules", len(modules)).Msg("Starting validation")

	// Debug log all module names
	moduleNames := make([]string, len(modules))
	for i, module := range modules {
		_, moduleNames[i] = filepath.Split(module.Dir)
	}
	log.Debug().Str("modules", strings.Join(moduleNames, ", ")).Msg("Processing modules")

	// Validate target directories first
	dirErrors := validateTargetDirectories(modules, mkdir)
	if len(dirErrors) > 0 {
		return &ValidateResult{
			IsValid: false,
			Errors:  dirErrors,
		}, nil
	}

	// Validate file mappings
	validation, err := validateInstallation(modules, vars, mkdir, stateFile, renderer)
	if err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	// Group operations by type
	result := &ValidateResult{
		IsValid: validation.IsValid,
		Errors:  validation.Errors,
	}

	for _, op := range validation.Operations {
		switch op.Type {
		case OperationCreateLink:
			result.CreateOperations = append(result.CreateOperations, op)
		case OperationCreateTemplate:
			result.CreateTemplateOps = append(result.CreateTemplateOps, op)
		case OperationForceLink:
			result.ForceLinkOperations = append(result.ForceLinkOperations, op)
		case OperationForceTemplate:
			result.ForceTemplateOps = append(result.ForceTemplateOps, op)
		case OperationSkip:
			result.SkipOperations = append(result.SkipOperations, op)
		}
	}

	// Sort operations for consistent output
	sortFileOperations(result.CreateOperations)
	sortFileOperations(result.CreateTemplateOps)
	sortFileOperations(result.ForceLinkOperations)
	sortFileOperations(result.ForceTemplateOps)
	sortFileOperations(result.SkipOperations)

	// Force operations make the dry run invalid, unless in force mode
	// In force mode, only module config conflicts (multiple sources to same target) should fail
	// Target file conflicts (existing files) are allowed in force mode
	if (len(result.ForceLinkOperations) > 0 || len(result.ForceTemplateOps) > 0) && !force {
		result.IsValid = false
	}

	// Generate summary
	result.Summary = generateValidationSummary(result, force)

	log.Info().Bool("valid", result.IsValid).Msg("Validation completed")

	return result, nil
}

// sortFileOperations sorts operations by target path for consistent output
func sortFileOperations(ops []FileOperation) {
	sort.Slice(ops, func(i, j int) bool {
		return ops[i].Target < ops[j].Target
	})
}

// generateValidationSummary creates a human-readable summary of the validation results
func generateValidationSummary(result *ValidateResult, force bool) string {
	totalOps := len(result.CreateOperations) + len(result.CreateTemplateOps) + len(result.ForceLinkOperations) + len(result.ForceTemplateOps) + len(result.SkipOperations)

	summary := fmt.Sprintf("Validation Summary: %d total file operations\n", totalOps)

	if len(result.CreateOperations) > 0 {
		summary += fmt.Sprintf("  • %d files would be linked (new symlinks)\n", len(result.CreateOperations))
	}

	if len(result.CreateTemplateOps) > 0 {
		summary += fmt.Sprintf("  • %d template files would be generated\n", len(result.CreateTemplateOps))
	}

	forceOps := len(result.ForceLinkOperations) + len(result.ForceTemplateOps)
	if forceOps > 0 {
		if force {
			summary += fmt.Sprintf("  • %d conflicts found (will be backed up in force mode)\n", forceOps)
		} else {
			summary += fmt.Sprintf("  • %d conflicts found (targets exist as regular files or wrong symlinks)\n", forceOps)
		}
	}

	if len(result.SkipOperations) > 0 {
		summary += fmt.Sprintf("  • %d files skipped (correct symlinks already exist)\n", len(result.SkipOperations))
	}

	if len(result.Errors) > 0 {
		summary += fmt.Sprintf("  • %d errors\n", len(result.Errors))
	}

	return summary
}

// LogValidateResult logs the validation results in a structured format
func LogValidateResult(result *ValidateResult) {
	log := logger.GetLogger()

	// Log summary
	log.Info().Msg(result.Summary)

	// Log conflicts (these are the most important details)
	forceOps := make([]FileOperation, 0, len(result.ForceLinkOperations)+len(result.ForceTemplateOps))
	forceOps = append(forceOps, result.ForceLinkOperations...)
	forceOps = append(forceOps, result.ForceTemplateOps...)
	if len(forceOps) > 0 {
		log.Warn().Msg("Conflicts found:")
		for _, op := range forceOps {
			log.Warn().Msgf("  %s -> %s (%s)", op.Source, op.Target, op.Description)
		}
	}

	// Log errors
	if len(result.Errors) > 0 {
		log.Error().Msg("Errors:")
		for _, error := range result.Errors {
			log.Error().Msgf("  %s", error)
		}
	}
}
