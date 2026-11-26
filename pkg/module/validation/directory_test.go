package validation

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/elmhuangyu/dotman/pkg/config"
)

func TestDirectoryValidator_ValidateTargetDirectories(t *testing.T) {
	tempDir := t.TempDir()

	validator := NewDirectoryValidator()

	t.Run("valid target directory", func(t *testing.T) {
		targetDir := filepath.Join(tempDir, "valid_target")
		err := os.MkdirAll(targetDir, 0755)
		require.NoError(t, err)

		moduleConfig := config.ModuleConfig{
			Dir:       filepath.Join(tempDir, "module"),
			TargetDir: targetDir,
		}

		errors := validator.ValidateTargetDirectories([]config.ModuleConfig{moduleConfig}, false)
		assert.Empty(t, errors)
	})

	t.Run("target directory does not exist", func(t *testing.T) {
		targetDir := filepath.Join(tempDir, "nonexistent_target")

		moduleConfig := config.ModuleConfig{
			Dir:       filepath.Join(tempDir, "module"),
			TargetDir: targetDir,
		}

		errors := validator.ValidateTargetDirectories([]config.ModuleConfig{moduleConfig}, false)
		assert.NotEmpty(t, errors) // Non-existent directories should fail
		assert.Contains(t, errors[0].Error(), "target directory does not exist")
	})

	t.Run("target is a symlink", func(t *testing.T) {
		realDir := filepath.Join(tempDir, "real_dir")
		linkDir := filepath.Join(tempDir, "link_dir")

		err := os.MkdirAll(realDir, 0755)
		require.NoError(t, err)

		// Remove the existing file if it exists
		os.RemoveAll(linkDir)

		err = os.Symlink(realDir, linkDir)
		require.NoError(t, err)

		moduleConfig := config.ModuleConfig{
			Dir:       filepath.Join(tempDir, "module"),
			TargetDir: linkDir,
		}

		errors := validator.ValidateTargetDirectories([]config.ModuleConfig{moduleConfig}, false)
		assert.NotEmpty(t, errors)
		assert.Contains(t, errors[0].Error(), "is a symlink")
	})

	t.Run("parent is a symlink", func(t *testing.T) {
		realDir := filepath.Join(tempDir, "real_dir")
		linkDir := filepath.Join(tempDir, "link_dir")
		targetDir := filepath.Join(linkDir, "subdir")

		err := os.MkdirAll(realDir, 0755)
		require.NoError(t, err)

		// Create the subdir in the real directory so the target exists
		subDir := filepath.Join(realDir, "subdir")
		err = os.MkdirAll(subDir, 0755)
		require.NoError(t, err)

		// Remove the existing file if it exists
		os.RemoveAll(linkDir)

		err = os.Symlink(realDir, linkDir)
		require.NoError(t, err)

		moduleConfig := config.ModuleConfig{
			Dir:       filepath.Join(tempDir, "module"),
			TargetDir: targetDir,
		}

		errors := validator.ValidateTargetDirectories([]config.ModuleConfig{moduleConfig}, false)
		assert.NotEmpty(t, errors)
		assert.Contains(t, errors[0].Error(), "is a symlink")
	})

	t.Run("target directory does not exist but mkdir is true", func(t *testing.T) {
		targetDir := filepath.Join(tempDir, "mkdir_target")

		moduleConfig := config.ModuleConfig{
			Dir:       filepath.Join(tempDir, "module"),
			TargetDir: targetDir,
		}

		errors := validator.ValidateTargetDirectories([]config.ModuleConfig{moduleConfig}, true)
		assert.Empty(t, errors) // Should not fail when mkdir is true
	})
}

func TestDirectoryValidator_ValidateDirectory(t *testing.T) {
	tempDir := t.TempDir()

	validator := NewDirectoryValidator()

	t.Run("valid directory structure", func(t *testing.T) {
		dir := filepath.Join(tempDir, "valid", "path")
		err := os.MkdirAll(dir, 0755)
		require.NoError(t, err)

		err = validator.ValidateDirectory(dir, false)
		assert.NoError(t, err)
	})

	errorTests := []struct {
		name    string
		setup   func(t *testing.T) string // returns the path to validate
		wantErr string
	}{
		{
			name: "non-existent directory",
			setup: func(t *testing.T) string {
				return filepath.Join(tempDir, "nonexistent", "path")
			},
			wantErr: "target directory does not exist",
		},
		{
			name: "directory is a symlink",
			setup: func(t *testing.T) string {
				realDir := filepath.Join(tempDir, "real")
				linkDir := filepath.Join(tempDir, "link")
				require.NoError(t, os.MkdirAll(realDir, 0755))
				require.NoError(t, os.Symlink(realDir, linkDir))
				return linkDir
			},
			wantErr: "is a symlink",
		},
		{
			name: "regular file instead of directory",
			setup: func(t *testing.T) string {
				file := filepath.Join(tempDir, "file")
				require.NoError(t, os.WriteFile(file, []byte("content"), 0644))
				return file
			},
			wantErr: "is not a directory",
		},
	}

	for _, tt := range errorTests {
		t.Run(tt.name, func(t *testing.T) {
			err := validator.ValidateDirectory(tt.setup(t), false)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.wantErr)
		})
	}

	t.Run("non-existent directory with mkdir true", func(t *testing.T) {
		nonExistent := filepath.Join(tempDir, "mkdir", "path")

		err := validator.ValidateDirectory(nonExistent, true)
		assert.NoError(t, err) // Should not fail when mkdir is true
	})
}

func TestDirectoryError(t *testing.T) {
	err := DirectoryError{
		Module:  "test-module",
		Path:    "/test/path",
		Message: "test error message",
	}

	assert.Equal(t, "test error message", err.Error())
	assert.Equal(t, "test-module", err.Module)
	assert.Equal(t, "/test/path", err.Path)
}
