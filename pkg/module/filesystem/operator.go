package filesystem

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// FileOperator interface for file system operations
type FileOperator interface {
	CreateSymlink(source, target string) error
	RemoveFile(path string) error
	CreateBackup(path string) (string, error)
	EnsureDirectory(path string) error
	CopyFile(src, dst string) error
	FileExists(path string) bool
	IsSymlink(path string) bool
	Readlink(path string) (string, error)
}

// Operator implements the FileOperator interface
type Operator struct{}

// NewOperator creates a new FileOperator instance
func NewOperator() FileOperator {
	return &Operator{}
}

// CreateSymlink creates a symlink from source to target
func (op *Operator) CreateSymlink(source, target string) error {
	return os.Symlink(source, target)
}

// RemoveFile removes a file or symlink
func (op *Operator) RemoveFile(path string) error {
	return os.Remove(path)
}

// EnsureDirectory ensures that a directory exists, creating it if necessary
func (op *Operator) EnsureDirectory(path string) error {
	return os.MkdirAll(path, 0755)
}

// CopyFile copies a file from src to dst
func (op *Operator) CopyFile(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("failed to open source file: %w", err)
	}
	defer func() { _ = sourceFile.Close() }() // read-only handle

	destFile, err := os.Create(dst)
	if err != nil {
		return fmt.Errorf("failed to create destination file: %w", err)
	}

	if _, err := io.Copy(destFile, sourceFile); err != nil {
		_ = destFile.Close()
		_ = os.Remove(dst) // Clean up on failure
		return fmt.Errorf("failed to copy file content: %w", err)
	}

	// Ensure data is written
	if err := destFile.Sync(); err != nil {
		_ = destFile.Close()
		_ = os.Remove(dst) // Clean up on failure
		return fmt.Errorf("failed to sync destination file: %w", err)
	}

	if err := destFile.Close(); err != nil {
		_ = os.Remove(dst) // Clean up on failure
		return fmt.Errorf("failed to close destination file: %w", err)
	}

	return nil
}

// FileExists checks if a path exists. It does not follow symlinks, so a dangling
// symlink counts as existing.
func (op *Operator) FileExists(path string) bool {
	_, err := os.Lstat(path)
	return !os.IsNotExist(err)
}

// IsSymlink checks if a path is a symlink
func (op *Operator) IsSymlink(path string) bool {
	info, err := os.Lstat(path)
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeSymlink != 0
}

// Readlink reads the target of a symlink
func (op *Operator) Readlink(path string) (string, error) {
	return os.Readlink(path)
}

// CreateBackup creates a backup of a file with .bak extension
func (op *Operator) CreateBackup(target string) (string, error) {
	backupPath, err := uniqueBackupPath(target)
	if err != nil {
		return "", err
	}

	// Copy the file
	if err := op.CopyFile(target, backupPath); err != nil {
		return "", fmt.Errorf("failed to create backup: %w", err)
	}

	return backupPath, nil
}

// WriteFileAtomic writes data to path atomically: the content goes to a temporary
// file in the same directory with the given permissions, which is then renamed over path.
func WriteFileAtomic(path string, data []byte, perm os.FileMode) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".tmp-*")
	if err != nil {
		return fmt.Errorf("failed to create temp file: %w", err)
	}
	tmpName := tmp.Name()
	cleanup := func() { _ = os.Remove(tmpName) }

	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		cleanup()
		return fmt.Errorf("failed to write temp file: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		cleanup()
		return fmt.Errorf("failed to sync temp file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		cleanup()
		return fmt.Errorf("failed to close temp file: %w", err)
	}
	// CreateTemp uses 0600; Chmod sets the exact mode regardless of umask.
	if err := os.Chmod(tmpName, perm); err != nil {
		cleanup()
		return fmt.Errorf("failed to set permissions: %w", err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		cleanup()
		return fmt.Errorf("failed to rename temp file: %w", err)
	}
	return nil
}
