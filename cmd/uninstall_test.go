package cmd

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/elmhuangyu/dotman/pkg/state"
)

func TestUninstallCommandPaths(t *testing.T) {
	t.Run("no state file succeeds cleanly", func(t *testing.T) {
		t.Setenv("XDG_STATE_HOME", t.TempDir())
		dotfilesDir := t.TempDir()

		err := uninstall(dotfilesDir)
		require.NoError(t, err)
	})

	t.Run("uninstalls symlinks and generated files and cleans state", func(t *testing.T) {
		t.Setenv("XDG_STATE_HOME", t.TempDir())
		tmp := t.TempDir()
		dotfilesDir := filepath.Join(tmp, "dotfiles")
		moduleDir := filepath.Join(dotfilesDir, "app")
		targetDir := filepath.Join(tmp, "target")
		require.NoError(t, os.MkdirAll(moduleDir, 0755))
		require.NoError(t, os.MkdirAll(targetDir, 0755))

		require.NoError(t, os.WriteFile(filepath.Join(moduleDir, "rc"), []byte("rc"), 0644))
		require.NoError(t, os.WriteFile(filepath.Join(moduleDir, "cfg.dot-tmpl"), []byte("k={{.K}}"), 0644))
		require.NoError(t, os.WriteFile(filepath.Join(dotfilesDir, "DotRoot"), []byte("vars:\n  K: v\n"), 0644))
		require.NoError(t, os.WriteFile(filepath.Join(moduleDir, "Dotfile"), []byte("target_dir: "+targetDir+"\n"), 0644))

		require.NoError(t, install(dotfilesDir, false, false, false))
		assert.FileExists(t, filepath.Join(targetDir, "rc"))
		assert.FileExists(t, filepath.Join(targetDir, "cfg"))

		// Modify generated file so uninstall backs it up
		require.NoError(t, os.WriteFile(filepath.Join(targetDir, "cfg"), []byte("edited"), 0644))

		require.NoError(t, uninstall(dotfilesDir))
		assert.NoFileExists(t, filepath.Join(targetDir, "rc"))
		assert.NoFileExists(t, filepath.Join(targetDir, "cfg"))
		assert.FileExists(t, filepath.Join(targetDir, "cfg.bak"))

		statePath, err := state.StateFilePath(dotfilesDir)
		require.NoError(t, err)
		sf, err := state.LoadStateFile(statePath)
		require.NoError(t, err)
		require.NotNil(t, sf)
		assert.Empty(t, sf.Files)
	})

	t.Run("corrupted state file returns error", func(t *testing.T) {
		t.Setenv("XDG_STATE_HOME", t.TempDir())
		dotfilesDir := t.TempDir()
		statePath, err := state.StateFilePath(dotfilesDir)
		require.NoError(t, err)
		require.NoError(t, os.MkdirAll(filepath.Dir(statePath), 0755))
		require.NoError(t, os.WriteFile(statePath, []byte("bad: yaml: ["), 0644))

		err = uninstall(dotfilesDir)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "uninstall failed")
	})
}

func TestRootCmd_InstallAndUninstallCLI(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	tmp := t.TempDir()
	dotfilesDir := filepath.Join(tmp, "dotfiles")
	moduleDir := filepath.Join(dotfilesDir, "m")
	targetDir := filepath.Join(tmp, "target")
	require.NoError(t, os.MkdirAll(moduleDir, 0755))
	require.NoError(t, os.MkdirAll(targetDir, 0755))

	require.NoError(t, os.WriteFile(filepath.Join(moduleDir, "a.txt"), []byte("a"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(moduleDir, "Dotfile"), []byte("target_dir: "+targetDir+"\n"), 0644))

	t.Cleanup(func() {
		dirFlag = ""
		dryRunFlag = false
		forceFlag = false
		mkdirFlag = false
		ignoreStateFlag = false
	})

	// Dry-run via CLI
	rootCmd.SetArgs([]string{"install", "--dir", dotfilesDir, "--dry-run"})
	require.NoError(t, rootCmd.Execute())
	assert.NoFileExists(t, filepath.Join(targetDir, "a.txt"))

	// Install via CLI
	rootCmd.SetArgs([]string{"install", "--dir", dotfilesDir, "--dry-run=false"})
	require.NoError(t, rootCmd.Execute())
	assert.FileExists(t, filepath.Join(targetDir, "a.txt"))

	// Uninstall via CLI
	rootCmd.SetArgs([]string{"uninstall", "--dir", dotfilesDir})
	require.NoError(t, rootCmd.Execute())
	assert.NoFileExists(t, filepath.Join(targetDir, "a.txt"))
}
