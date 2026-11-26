package state

import (
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadStateFile(t *testing.T) {
	t.Run("nonexistent file returns nil", func(t *testing.T) {
		stateFile, err := LoadStateFile("/nonexistent/path/state.yaml")
		assert.NoError(t, err)
		assert.Nil(t, stateFile)
	})

	t.Run("valid file loads correctly", func(t *testing.T) {
		tmpDir := t.TempDir()
		statePath := filepath.Join(tmpDir, "state.yaml")

		// Create a test state file
		testState := &StateFile{
			Version: "1.0.0",
			Files: []FileMapping{
				{
					Source: "/source/file1",
					Target: "/target/file1",
					Type:   TypeLink,
				},
				{
					Source: "/source/template1",
					Target: "/target/template1",
					Type:   TypeGenerated,
					SHA1:   "abc123def456",
				},
			},
		}

		err := SaveStateFile(statePath, testState)
		require.NoError(t, err)

		// Load the file
		loadedState, err := LoadStateFile(statePath)
		require.NoError(t, err)
		require.NotNil(t, loadedState)

		assert.Equal(t, testState.Version, loadedState.Version)
		assert.Len(t, loadedState.Files, 2)

		// Check link mapping
		assert.Equal(t, testState.Files[0].Source, loadedState.Files[0].Source)
		assert.Equal(t, testState.Files[0].Target, loadedState.Files[0].Target)
		assert.Equal(t, testState.Files[0].Type, loadedState.Files[0].Type)
		assert.Empty(t, loadedState.Files[0].SHA1)

		// Check generated mapping
		assert.Equal(t, testState.Files[1].Source, loadedState.Files[1].Source)
		assert.Equal(t, testState.Files[1].Target, loadedState.Files[1].Target)
		assert.Equal(t, testState.Files[1].Type, loadedState.Files[1].Type)
		assert.Equal(t, testState.Files[1].SHA1, loadedState.Files[1].SHA1)
	})
}

func TestSaveStateFile(t *testing.T) {
	t.Run("saves state file correctly", func(t *testing.T) {
		tmpDir := t.TempDir()
		statePath := filepath.Join(tmpDir, "state.yaml")

		testState := &StateFile{
			Version: "1.0.0",
			Files: []FileMapping{
				{
					Source: "/source/file1",
					Target: "/target/file1",
					Type:   TypeLink,
				},
			},
		}

		err := SaveStateFile(statePath, testState)
		require.NoError(t, err)

		// Verify file exists
		_, err = os.Stat(statePath)
		assert.NoError(t, err)

		// Load and verify content
		loadedState, err := LoadStateFile(statePath)
		require.NoError(t, err)
		assert.Equal(t, testState.Version, loadedState.Version)
		assert.Len(t, loadedState.Files, 1)
	})

	t.Run("creates directory if needed", func(t *testing.T) {
		tmpDir := t.TempDir()
		statePath := filepath.Join(tmpDir, "nested", "dir", "state.yaml")

		testState := NewStateFile()

		err := SaveStateFile(statePath, testState)
		require.NoError(t, err)

		// Verify file exists
		_, err = os.Stat(statePath)
		assert.NoError(t, err)
	})
}

func TestNewStateFile(t *testing.T) {
	stateFile := NewStateFile()

	assert.Equal(t, version, stateFile.Version)
	assert.NotNil(t, stateFile.Files)
	assert.Len(t, stateFile.Files, 0)
}

func TestCalculateSHA1(t *testing.T) {
	t.Run("calculates SHA1 for existing file", func(t *testing.T) {
		tmpDir := t.TempDir()
		testFile := filepath.Join(tmpDir, "test.txt")

		// Create a test file with known content
		content := []byte("Hello, World!")
		err := os.WriteFile(testFile, content, 0644)
		require.NoError(t, err)

		// Calculate SHA1
		hash, err := calculateSHA1(testFile)
		require.NoError(t, err)

		// Expected SHA1 for "Hello, World!" (calculated manually)
		expected := "0a0a9f2a6772942557ab5355d76af442f8f65e01"
		assert.Equal(t, expected, hash)
	})
}

func TestStateFile_ErrorCases(t *testing.T) {
	tests := []struct {
		name string
		// run performs the operation in dir and returns its error plus
		// whether the result value was empty (nil state / empty hash).
		run func(t *testing.T, dir string) (resultEmpty bool, err error)
	}{
		{
			name: "LoadStateFile with invalid YAML",
			run: func(t *testing.T, dir string) (bool, error) {
				statePath := filepath.Join(dir, "state.yaml")
				require.NoError(t, os.WriteFile(statePath, []byte("invalid: yaml: content:"), 0644))
				stateFile, err := LoadStateFile(statePath)
				return stateFile == nil, err
			},
		},
		{
			name: "calculateSHA1 for nonexistent file",
			run: func(t *testing.T, dir string) (bool, error) {
				hash, err := calculateSHA1(filepath.Join(dir, "nonexistent"))
				return hash == "", err
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resultEmpty, err := tt.run(t, t.TempDir())
			require.Error(t, err)
			assert.True(t, resultEmpty, "result must be empty on error")
		})
	}
}

func TestAddFileMapping(t *testing.T) {
	t.Run("adds link mapping without SHA1", func(t *testing.T) {
		stateFile := NewStateFile()

		stateFile.AddFileMapping("/source/file1", "/target/file1", TypeLink)

		assert.Len(t, stateFile.Files, 1)
		assert.Equal(t, "/source/file1", stateFile.Files[0].Source)
		assert.Equal(t, "/target/file1", stateFile.Files[0].Target)
		assert.Equal(t, TypeLink, stateFile.Files[0].Type)
		assert.Empty(t, stateFile.Files[0].SHA1)
	})

	t.Run("adds generated mapping with SHA1", func(t *testing.T) {
		tmpDir := t.TempDir()
		testFile := filepath.Join(tmpDir, "generated.txt")

		// Create a test file
		content := []byte("test content")
		err := os.WriteFile(testFile, content, 0644)
		require.NoError(t, err)

		stateFile := NewStateFile()
		stateFile.AddFileMapping("/source/template", testFile, TypeGenerated)

		assert.Len(t, stateFile.Files, 1)
		assert.Equal(t, "/source/template", stateFile.Files[0].Source)
		assert.Equal(t, testFile, stateFile.Files[0].Target)
		assert.Equal(t, TypeGenerated, stateFile.Files[0].Type)
		assert.NotEmpty(t, stateFile.Files[0].SHA1)
	})

	t.Run("handles SHA1 calculation error gracefully", func(t *testing.T) {
		stateFile := NewStateFile()

		// Try to add mapping for nonexistent file
		stateFile.AddFileMapping("/source/template", "/nonexistent/file", TypeGenerated)

		assert.Len(t, stateFile.Files, 1)
		assert.Equal(t, "/source/template", stateFile.Files[0].Source)
		assert.Equal(t, "/nonexistent/file", stateFile.Files[0].Target)
		assert.Equal(t, TypeGenerated, stateFile.Files[0].Type)
		assert.Empty(t, stateFile.Files[0].SHA1) // SHA1 should be empty on error
	})
}

func TestStateFilePath_MultipleRepos(t *testing.T) {
	xdgState := t.TempDir()
	t.Setenv("XDG_STATE_HOME", xdgState)

	repoA := filepath.Join(t.TempDir(), "dotfiles-a")
	repoB := filepath.Join(t.TempDir(), "dotfiles-b")
	require.NoError(t, os.MkdirAll(repoA, 0755))
	require.NoError(t, os.MkdirAll(repoB, 0755))

	pathA, err := StateFilePath(repoA)
	require.NoError(t, err)
	pathB, err := StateFilePath(repoB)
	require.NoError(t, err)

	assert.NotEqual(t, pathA, pathB)
	assert.Contains(t, pathA, filepath.Join(xdgState, "dotman"))
	assert.Contains(t, pathB, filepath.Join(xdgState, "dotman"))

	// Calling again for the same repo is deterministic
	pathA2, err := StateFilePath(repoA)
	require.NoError(t, err)
	assert.Equal(t, pathA, pathA2)
}

func TestResolveStatePath_Migration(t *testing.T) {
	xdgState := t.TempDir()
	t.Setenv("XDG_STATE_HOME", xdgState)

	dotfilesDir := t.TempDir()
	legacyPath := filepath.Join(dotfilesDir, "state.yaml")

	sf := NewStateFile()
	sf.AddFileMapping("/src/a", "/tgt/a", TypeLink)
	require.NoError(t, SaveStateFile(legacyPath, sf))

	resolvedPath, err := ResolveStatePath(dotfilesDir)
	require.NoError(t, err)

	expectedPath, err := StateFilePath(dotfilesDir)
	require.NoError(t, err)
	assert.Equal(t, expectedPath, resolvedPath)

	// New path exists with migrated content; legacy path was removed.
	assert.NoFileExists(t, legacyPath)
	migrated, err := LoadStateFile(resolvedPath)
	require.NoError(t, err)
	require.NotNil(t, migrated)
	require.Len(t, migrated.Files, 1)
	assert.Equal(t, "/tgt/a", migrated.Files[0].Target)

	// Subsequent call does not fail or overwrite when new path already exists.
	resolvedPath2, err := ResolveStatePath(dotfilesDir)
	require.NoError(t, err)
	assert.Equal(t, resolvedPath, resolvedPath2)
}

func TestSaveStateFile_ConcurrentWithLock(t *testing.T) {
	statePath := filepath.Join(t.TempDir(), "state.yaml")

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			unlock, err := LockStateFile(statePath)
			require.NoError(t, err)
			defer unlock()

			sf := NewStateFile()
			sf.AddFileMapping("/src/file", "/tgt/file", TypeLink)
			require.NoError(t, SaveStateFile(statePath, sf))
		}()
	}
	wg.Wait()

	loaded, err := LoadStateFile(statePath)
	require.NoError(t, err)
	require.NotNil(t, loaded)
	assert.Len(t, loaded.Files, 1)
}
