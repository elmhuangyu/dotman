package filesystem

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOperator_FileExists(t *testing.T) {
	tempDir := t.TempDir()
	op := NewOperator()

	t.Run("existing file returns true", func(t *testing.T) {
		testFile := filepath.Join(tempDir, "test.txt")
		err := os.WriteFile(testFile, []byte("content"), 0644)
		require.NoError(t, err)

		assert.True(t, op.FileExists(testFile))
	})

	t.Run("non-existing file returns false", func(t *testing.T) {
		nonExistentFile := filepath.Join(tempDir, "nonexistent.txt")
		assert.False(t, op.FileExists(nonExistentFile))
	})

	t.Run("existing directory returns true", func(t *testing.T) {
		testDir := filepath.Join(tempDir, "testdir")
		err := os.Mkdir(testDir, 0755)
		require.NoError(t, err)

		assert.True(t, op.FileExists(testDir))
	})
}

func TestOperator_IsSymlink(t *testing.T) {
	tempDir := t.TempDir()
	op := NewOperator()

	t.Run("regular file returns false", func(t *testing.T) {
		testFile := filepath.Join(tempDir, "test.txt")
		err := os.WriteFile(testFile, []byte("content"), 0644)
		require.NoError(t, err)

		assert.False(t, op.IsSymlink(testFile))
	})

	t.Run("symlink returns true", func(t *testing.T) {
		targetFile := filepath.Join(tempDir, "target.txt")
		sourceFile := filepath.Join(tempDir, "source.txt")
		err := os.WriteFile(sourceFile, []byte("content"), 0644)
		require.NoError(t, err)

		err = os.Symlink(sourceFile, targetFile)
		require.NoError(t, err)

		assert.True(t, op.IsSymlink(targetFile))
	})

	t.Run("non-existing file returns false", func(t *testing.T) {
		nonExistentFile := filepath.Join(tempDir, "nonexistent.txt")
		assert.False(t, op.IsSymlink(nonExistentFile))
	})
}

func TestOperator_EnsureDirectory(t *testing.T) {
	tempDir := t.TempDir()
	op := NewOperator()

	t.Run("creates new directory", func(t *testing.T) {
		newDir := filepath.Join(tempDir, "new", "nested", "dir")

		err := op.EnsureDirectory(newDir)
		require.NoError(t, err)

		assert.DirExists(t, newDir)
	})

	t.Run("handles existing directory", func(t *testing.T) {
		existingDir := filepath.Join(tempDir, "existing")
		err := os.Mkdir(existingDir, 0755)
		require.NoError(t, err)

		err = op.EnsureDirectory(existingDir)
		assert.NoError(t, err)

		assert.DirExists(t, existingDir)
	})
}

func TestOperator_CreateSymlink(t *testing.T) {
	tempDir := t.TempDir()
	op := NewOperator()

	t.Run("creates symlink successfully", func(t *testing.T) {
		targetFile := filepath.Join(tempDir, "target.txt")
		sourceFile := filepath.Join(tempDir, "source.txt")
		err := os.WriteFile(sourceFile, []byte("content"), 0644)
		require.NoError(t, err)

		err = op.CreateSymlink(sourceFile, targetFile)
		require.NoError(t, err)

		assert.FileExists(t, targetFile)
		assert.True(t, op.IsSymlink(targetFile))

		linkTarget, err := op.Readlink(targetFile)
		require.NoError(t, err)
		assert.Equal(t, sourceFile, linkTarget)
	})
}

func TestOperator_RemoveFile(t *testing.T) {
	tempDir := t.TempDir()
	op := NewOperator()

	t.Run("removes existing file", func(t *testing.T) {
		testFile := filepath.Join(tempDir, "test.txt")
		err := os.WriteFile(testFile, []byte("content"), 0644)
		require.NoError(t, err)

		err = op.RemoveFile(testFile)
		assert.NoError(t, err)
		assert.NoFileExists(t, testFile)
	})

	t.Run("removes existing symlink", func(t *testing.T) {
		targetFile := filepath.Join(tempDir, "target.txt")
		sourceFile := filepath.Join(tempDir, "source.txt")
		err := os.WriteFile(sourceFile, []byte("content"), 0644)
		require.NoError(t, err)
		err = os.Symlink(sourceFile, targetFile)
		require.NoError(t, err)

		err = op.RemoveFile(targetFile)
		assert.NoError(t, err)
		assert.NoFileExists(t, targetFile)
	})
}

func TestOperator_CopyFile(t *testing.T) {
	tempDir := t.TempDir()
	op := NewOperator()

	t.Run("copies file successfully", func(t *testing.T) {
		sourceFile := filepath.Join(tempDir, "source.txt")
		destFile := filepath.Join(tempDir, "dest.txt")
		content := "test content"

		err := os.WriteFile(sourceFile, []byte(content), 0644)
		require.NoError(t, err)

		err = op.CopyFile(sourceFile, destFile)
		require.NoError(t, err)

		assert.FileExists(t, destFile)

		destContent, err := os.ReadFile(destFile)
		require.NoError(t, err)
		assert.Equal(t, content, string(destContent))
	})
}

func TestOperator_Readlink(t *testing.T) {
	tempDir := t.TempDir()
	op := NewOperator()

	t.Run("reads symlink target", func(t *testing.T) {
		targetFile := filepath.Join(tempDir, "target.txt")
		sourceFile := filepath.Join(tempDir, "source.txt")
		err := os.WriteFile(sourceFile, []byte("content"), 0644)
		require.NoError(t, err)
		err = os.Symlink(sourceFile, targetFile)
		require.NoError(t, err)

		linkTarget, err := op.Readlink(targetFile)
		require.NoError(t, err)
		assert.Equal(t, sourceFile, linkTarget)
	})
}

func TestOperator_ErrorCases(t *testing.T) {
	tests := []struct {
		name string
		// run performs the operation under test in dir and returns its error.
		run func(op FileOperator, dir string) error
		// leaves lists paths (relative to dir) that must not exist afterwards.
		leaves []string
	}{
		{
			name: "RemoveFile on non-existing file",
			run: func(op FileOperator, dir string) error {
				return op.RemoveFile(filepath.Join(dir, "nonexistent.txt"))
			},
		},
		{
			name: "CopyFile with non-existing source",
			run: func(op FileOperator, dir string) error {
				return op.CopyFile(filepath.Join(dir, "nonexistent.txt"), filepath.Join(dir, "dest.txt"))
			},
			leaves: []string{"dest.txt"},
		},
		{
			name: "Readlink on non-symlink",
			run: func(op FileOperator, dir string) error {
				regular := filepath.Join(dir, "regular.txt")
				if err := os.WriteFile(regular, []byte("content"), 0644); err != nil {
					return fmt.Errorf("setup: %w", err)
				}
				_, err := op.Readlink(regular)
				return err
			},
		},
		{
			name: "Readlink on non-existing file",
			run: func(op FileOperator, dir string) error {
				_, err := op.Readlink(filepath.Join(dir, "nonexistent.txt"))
				return err
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			err := tt.run(NewOperator(), dir)
			require.Error(t, err)
			assert.NotContains(t, err.Error(), "setup:")
			for _, leaf := range tt.leaves {
				assert.NoFileExists(t, filepath.Join(dir, leaf))
			}
		})
	}
}
