package cmd

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/elmhuangyu/dotman/pkg/state"
)

func setupConflict(t *testing.T) (dotfilesDir, targetFile string) {
	t.Helper()
	root := t.TempDir()
	dotfilesDir = filepath.Join(root, "dotfiles")
	targetDir := filepath.Join(root, "target")
	moduleDir := filepath.Join(dotfilesDir, "module")
	require.NoError(t, os.MkdirAll(moduleDir, 0o755))
	require.NoError(t, os.MkdirAll(targetDir, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(moduleDir, "file.txt"), []byte("content"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(moduleDir, "Dotfile"),
		[]byte("target_dir: \""+targetDir+"\"\nignores: []"), 0o644))
	targetFile = filepath.Join(targetDir, "file.txt")
	require.NoError(t, os.WriteFile(targetFile, []byte("existing"), 0o644))
	return dotfilesDir, targetFile
}

func TestInstallDryRunWithForceChangesNothing(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	dotfilesDir, targetFile := setupConflict(t)

	require.NoError(t, install(dotfilesDir, true, true, false))

	data, err := os.ReadFile(targetFile)
	require.NoError(t, err)
	assert.Equal(t, "existing", string(data))
	info, err := os.Lstat(targetFile)
	require.NoError(t, err)
	assert.Zero(t, info.Mode()&os.ModeSymlink)
	statePath, err := state.StateFilePath(dotfilesDir)
	require.NoError(t, err)
	assert.NoFileExists(t, statePath)
}

func TestInstallConflictErrorListsFiles(t *testing.T) {
	dotfilesDir, targetFile := setupConflict(t)

	err := install(dotfilesDir, false, false, false)
	require.Error(t, err)
	assert.Contains(t, err.Error(), targetFile)
}

func TestInstallCommandAllowsDryRunAndForce(t *testing.T) {
	dotfilesDir, targetFile := setupConflict(t)
	prev := dirFlag
	t.Cleanup(func() {
		dirFlag = prev
		_ = installCmd.Flags().Set("dry-run", "false")
		_ = installCmd.Flags().Set("force", "false")
	})

	_, _, err := runRoot(t, "--dir", dotfilesDir, "install", "--dry-run", "--force")
	require.NoError(t, err)
	data, err := os.ReadFile(targetFile)
	require.NoError(t, err)
	assert.Equal(t, "existing", string(data))
}
