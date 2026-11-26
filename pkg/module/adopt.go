package module

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/elmhuangyu/dotman/pkg/config"
	"github.com/elmhuangyu/dotman/pkg/logger"
	dotmanState "github.com/elmhuangyu/dotman/pkg/state"
)

// AdoptResult describes the outcome of adopting a file into a module.
type AdoptResult struct {
	Source string
	Target string
	NoOp   bool
}

// Adopt moves an existing regular file at targetPath into moduleName under dotfilesDir,
// replaces targetPath with a symlink to the adopted file, and records it in state.yaml.
func Adopt(dotfilesDir, moduleName, targetPath string) (*AdoptResult, error) {
	if moduleName == "" {
		return nil, fmt.Errorf("module name is required")
	}
	moduleDir := filepath.Join(dotfilesDir, moduleName)
	modCfg, err := config.LoadConfig(moduleDir)
	if err != nil {
		return nil, fmt.Errorf("failed to load module config for %s: %w", moduleName, err)
	}
	if modCfg == nil {
		return nil, fmt.Errorf("module %q does not have a Dotfile configuration", moduleName)
	}

	absTarget, err := filepath.Abs(targetPath)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve target path %s: %w", targetPath, err)
	}
	rel, err := filepath.Rel(modCfg.TargetDir, absTarget)
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return nil, fmt.Errorf("target %s is not inside module %s target_dir (%s)", absTarget, moduleName, modCfg.TargetDir)
	}

	destPath, err := filepath.Abs(filepath.Join(moduleDir, rel))
	if err != nil {
		return nil, fmt.Errorf("failed to resolve destination path: %w", err)
	}

	info, err := os.Lstat(absTarget)
	if err != nil {
		return nil, fmt.Errorf("failed to stat target %s: %w", absTarget, err)
	}

	if info.Mode()&os.ModeSymlink != 0 {
		existingLink, readErr := os.Readlink(absTarget)
		if readErr != nil {
			return nil, fmt.Errorf("failed to read existing symlink %s: %w", absTarget, readErr)
		}
		if !filepath.IsAbs(existingLink) {
			existingLink = filepath.Join(filepath.Dir(absTarget), existingLink)
		}
		absExisting, _ := filepath.Abs(existingLink)
		if absExisting == destPath {
			if err := recordAdoptedMapping(dotfilesDir, destPath, absTarget); err != nil {
				return nil, err
			}
			return &AdoptResult{Source: destPath, Target: absTarget, NoOp: true}, nil
		}
		return nil, fmt.Errorf("target %s is already a symlink pointing to %s", absTarget, existingLink)
	}

	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("target %s is not a regular file", absTarget)
	}

	if _, err := os.Lstat(destPath); err == nil {
		return nil, fmt.Errorf("destination %s already exists in module %s", destPath, moduleName)
	} else if !os.IsNotExist(err) {
		return nil, fmt.Errorf("failed to check destination %s: %w", destPath, err)
	}

	if err := os.MkdirAll(filepath.Dir(destPath), 0755); err != nil {
		return nil, fmt.Errorf("failed to create module subdirectory: %w", err)
	}

	if err := copyFileWithMode(absTarget, destPath, info.Mode().Perm()); err != nil {
		_ = os.Remove(destPath)
		return nil, fmt.Errorf("failed to copy %s to %s: %w", absTarget, destPath, err)
	}

	if err := replaceWithSymlinkAtomic(destPath, absTarget); err != nil {
		_ = os.Remove(destPath)
		return nil, fmt.Errorf("failed to replace %s with symlink: %w", absTarget, err)
	}

	log := logger.GetLogger()
	if err := recordAdoptedMapping(dotfilesDir, destPath, absTarget); err != nil {
		// Roll back: remove symlink and move adopted file back to target.
		_ = os.Remove(absTarget)
		if mvErr := os.Rename(destPath, absTarget); mvErr != nil {
			log.Error().Err(mvErr).Str("dest", destPath).Str("target", absTarget).Msg("Rollback failed after state save error")
		}
		return nil, err
	}

	log.Info().Str("source", destPath).Str("target", absTarget).Msg("Adopted file into module")
	return &AdoptResult{Source: destPath, Target: absTarget}, nil
}

func recordAdoptedMapping(dotfilesDir, source, target string) error {
	statePath, err := dotmanState.ResolveStatePath(dotfilesDir)
	if err != nil {
		return fmt.Errorf("failed to resolve state path: %w", err)
	}
	unlock, err := dotmanState.LockStateFile(statePath)
	if err != nil {
		return fmt.Errorf("failed to lock state file: %w", err)
	}
	defer unlock()

	sf, err := dotmanState.LoadStateFile(statePath)
	if err != nil {
		return fmt.Errorf("failed to load state file: %w", err)
	}
	if sf == nil {
		sf = dotmanState.NewStateFile()
	}
	sf.AddFileMapping(source, target, dotmanState.TypeLink)
	if err := dotmanState.SaveStateFile(statePath, sf); err != nil {
		return fmt.Errorf("failed to save state file: %w", err)
	}
	return nil
}

func copyFileWithMode(src, dst string, perm os.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer func() { _ = in.Close() }()

	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_EXCL, perm)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	if err := out.Sync(); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}

func replaceWithSymlinkAtomic(source, target string) error {
	dir := filepath.Dir(target)
	tmpFile, err := os.CreateTemp(dir, ".dotman-adopt-*")
	if err != nil {
		return err
	}
	tmpLink := tmpFile.Name()
	_ = tmpFile.Close()
	_ = os.Remove(tmpLink)

	if err := os.Symlink(source, tmpLink); err != nil {
		return err
	}
	if err := os.Rename(tmpLink, target); err != nil {
		_ = os.Remove(tmpLink)
		return err
	}
	return nil
}
