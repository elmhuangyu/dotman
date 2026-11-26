package module

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/elmhuangyu/dotman/pkg/config"
	"github.com/elmhuangyu/dotman/pkg/module/filesystem"
	"github.com/elmhuangyu/dotman/pkg/module/template"
	"github.com/elmhuangyu/dotman/pkg/state"
)

func TestInstallWithStateLogging(t *testing.T) {
	t.Run("successful installation records state", func(t *testing.T) {
		tmpDir := t.TempDir()
		t.Setenv("XDG_STATE_HOME", t.TempDir())
		statePath, err := state.StateFilePath(tmpDir)
		require.NoError(t, err)

		// Override state path for testing
		t.Setenv("HOME", tmpDir)

		// Create test module
		sourceDir := filepath.Join(tmpDir, "source")
		targetDir := filepath.Join(tmpDir, "target")
		err = os.MkdirAll(sourceDir, 0755)
		require.NoError(t, err)
		err = os.MkdirAll(targetDir, 0755)
		require.NoError(t, err)

		// Create test file
		testFile := filepath.Join(sourceDir, "test.txt")
		err = os.WriteFile(testFile, []byte("test content"), 0644)
		require.NoError(t, err)

		module := config.ModuleConfig{
			Dir:       sourceDir,
			TargetDir: targetDir,
		}

		// Run install
		result, err := installForTest([]config.ModuleConfig{module}, map[string]string{}, true, false, tmpDir)
		require.NoError(t, err)
		assert.True(t, result.IsSuccess)
		assert.Len(t, result.CreatedLinks, 1)

		// Check state file was created and contains the mapping
		stateFile, err := state.LoadStateFile(statePath)
		require.NoError(t, err)
		require.NotNil(t, stateFile)

		assert.Equal(t, "1.0.0", stateFile.Version)
		assert.Len(t, stateFile.Files, 1)
		assert.Equal(t, testFile, stateFile.Files[0].Source)
		assert.Equal(t, filepath.Join(targetDir, "test.txt"), stateFile.Files[0].Target)
		assert.Equal(t, state.TypeLink, stateFile.Files[0].Type)
	})

	t.Run("installation with force mode records state", func(t *testing.T) {
		tmpDir := t.TempDir()
		t.Setenv("XDG_STATE_HOME", t.TempDir())
		statePath, err := state.StateFilePath(tmpDir)
		require.NoError(t, err)

		// Override state path for testing
		t.Setenv("HOME", tmpDir)

		// Create test module
		sourceDir := filepath.Join(tmpDir, "source")
		targetDir := filepath.Join(tmpDir, "target")
		err = os.MkdirAll(sourceDir, 0755)
		require.NoError(t, err)
		err = os.MkdirAll(targetDir, 0755)
		require.NoError(t, err)

		// Create test file
		testFile := filepath.Join(sourceDir, "test.txt")
		err = os.WriteFile(testFile, []byte("test content"), 0644)
		require.NoError(t, err)

		// Create existing target file
		targetFile := filepath.Join(targetDir, "test.txt")
		err = os.WriteFile(targetFile, []byte("existing content"), 0644)
		require.NoError(t, err)

		module := config.ModuleConfig{
			Dir:       sourceDir,
			TargetDir: targetDir,
		}

		// Run install with force
		result, err := installForTest([]config.ModuleConfig{module}, map[string]string{}, true, true, tmpDir)
		require.NoError(t, err)
		assert.True(t, result.IsSuccess)
		assert.Len(t, result.CreatedLinks, 1)

		// Check state file was created and contains the mapping
		stateFile, err := state.LoadStateFile(statePath)
		require.NoError(t, err)
		require.NotNil(t, stateFile)

		assert.Len(t, stateFile.Files, 1)
		assert.Equal(t, testFile, stateFile.Files[0].Source)
		assert.Equal(t, targetFile, stateFile.Files[0].Target)
		assert.Equal(t, state.TypeLink, stateFile.Files[0].Type)

		// Check backup file was created
		backupFile := targetFile + ".bak"
		_, err = os.Stat(backupFile)
		assert.NoError(t, err)
	})

	t.Run("failed installation does not record state for failed links", func(t *testing.T) {
		tmpDir := t.TempDir()
		t.Setenv("XDG_STATE_HOME", t.TempDir())
		statePath, err := state.StateFilePath(tmpDir)
		require.NoError(t, err)

		// Create test module with valid source but make target read-only to cause failure
		sourceDir := filepath.Join(tmpDir, "source")
		targetDir := filepath.Join(tmpDir, "target")
		err = os.MkdirAll(sourceDir, 0755)
		require.NoError(t, err)
		err = os.MkdirAll(targetDir, 0755)
		require.NoError(t, err)

		// Create test file
		testFile := filepath.Join(sourceDir, "test.txt")
		err = os.WriteFile(testFile, []byte("test content"), 0644)
		require.NoError(t, err)

		// Create target file with read-only permissions to cause symlink creation to fail
		targetFile := filepath.Join(targetDir, "test.txt")
		err = os.WriteFile(targetFile, []byte("existing content"), 0444) // read-only
		require.NoError(t, err)

		module := config.ModuleConfig{
			Dir:       sourceDir,
			TargetDir: targetDir,
		}

		// Run install without force (should fail due to conflict)
		result, err := installForTest([]config.ModuleConfig{module}, map[string]string{}, true, false, tmpDir)
		require.NoError(t, err)
		assert.False(t, result.IsSuccess)

		// State file should not exist or be empty
		stateFile, err := state.LoadStateFile(statePath)
		require.NoError(t, err)
		if stateFile != nil {
			assert.Len(t, stateFile.Files, 0)
		}
	})
}

func TestInstall_BatchSave(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	tmpDir := t.TempDir()
	sourceDir := filepath.Join(tmpDir, "source")
	targetDir := filepath.Join(tmpDir, "target")
	require.NoError(t, os.MkdirAll(sourceDir, 0755))
	require.NoError(t, os.MkdirAll(targetDir, 0755))

	for _, name := range []string{"a.txt", "b.txt", "c.txt"} {
		require.NoError(t, os.WriteFile(filepath.Join(sourceDir, name), []byte(name), 0644))
	}

	saveCount := 0
	mockSM := &MockStateManager{
		LoadFunc: func(path string) (*state.StateFile, error) {
			return state.NewStateFile(), nil
		},
		AddMappingFunc: func(sf *state.StateFile, src, tgt, ft string) error {
			sf.AddFileMapping(src, tgt, ft)
			return nil
		},
		SaveFunc: func(path string, sf *state.StateFile) error {
			saveCount++
			return nil
		},
	}

	inst := NewInstaller(filesystem.NewOperator(), template.NewRenderer(), mockSM)
	res, err := inst.Install(&InstallRequest{
		Modules:     []config.ModuleConfig{{Dir: sourceDir, TargetDir: targetDir}},
		DotfilesDir: tmpDir,
	})
	require.NoError(t, err)
	assert.True(t, res.IsSuccess)
	assert.Len(t, res.CreatedLinks, 3)
	assert.Equal(t, 1, saveCount, "Install should batch state saves into a single Save call")
}

func TestUninstall_CleansUpManuallyDeletedEntries(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	tmpDir := t.TempDir()
	dotfilesDir := filepath.Join(tmpDir, "dotfiles")
	moduleDir := filepath.Join(dotfilesDir, "m")
	targetDir := filepath.Join(tmpDir, "target")
	require.NoError(t, os.MkdirAll(moduleDir, 0755))
	require.NoError(t, os.MkdirAll(targetDir, 0755))

	require.NoError(t, os.WriteFile(filepath.Join(moduleDir, "a.txt"), []byte("a"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(moduleDir, "b.dot-tmpl"), []byte("b"), 0644))

	res, err := installForTest([]config.ModuleConfig{{Dir: moduleDir, TargetDir: targetDir}}, nil, false, false, dotfilesDir)
	require.NoError(t, err)
	require.True(t, res.IsSuccess)

	// User manually deletes both installed files
	require.NoError(t, os.Remove(filepath.Join(targetDir, "a.txt")))
	require.NoError(t, os.Remove(filepath.Join(targetDir, "b")))

	ures, err := Uninstall(dotfilesDir)
	require.NoError(t, err)
	assert.True(t, ures.IsSuccess)
	assert.Empty(t, ures.SkippedLinks)
	assert.Empty(t, ures.SkippedGenerated)

	statePath, err := state.StateFilePath(dotfilesDir)
	require.NoError(t, err)
	sf, err := state.LoadStateFile(statePath)
	require.NoError(t, err)
	require.NotNil(t, sf)
	assert.Empty(t, sf.Files, "stale entries for manually deleted files should be removed from state")
}
