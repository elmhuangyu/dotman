package cmd

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/elmhuangyu/dotman/pkg/state"
)

// setupModule writes a module with the given files (path -> content).
func setupModule(t *testing.T, dotfilesDir, name, targetDir string, files map[string]string) {
	t.Helper()
	moduleDir := filepath.Join(dotfilesDir, name)
	require.NoError(t, os.MkdirAll(moduleDir, 0755))
	require.NoError(t, os.WriteFile(filepath.Join(moduleDir, "Dotfile"), []byte("target_dir: \""+targetDir+"\"\nignores: []\n"), 0644))
	for rel, content := range files {
		p := filepath.Join(moduleDir, rel)
		require.NoError(t, os.MkdirAll(filepath.Dir(p), 0755))
		require.NoError(t, os.WriteFile(p, []byte(content), 0644))
	}
}

func TestInstall_FailedValidationKeepsExistingInstallation(t *testing.T) {
	tests := []struct {
		name        string
		breakConfig func(t *testing.T, dotfilesDir, targetDir string)
	}{
		{
			name: "new module conflicts with existing file",
			breakConfig: func(t *testing.T, dotfilesDir, targetDir string) {
				require.NoError(t, os.WriteFile(filepath.Join(targetDir, "new.txt"), []byte("mine"), 0644))
				setupModule(t, dotfilesDir, "newmod", targetDir, map[string]string{"new.txt": "x"})
			},
		},
		{
			name: "template with missing variable",
			breakConfig: func(t *testing.T, dotfilesDir, targetDir string) {
				setupModule(t, dotfilesDir, "newmod", targetDir, map[string]string{"t.conf.dot-tmpl": "{{.MISSING}}"})
			},
		},
		{
			name: "module subdirectory target missing without mkdir",
			breakConfig: func(t *testing.T, dotfilesDir, targetDir string) {
				setupModule(t, dotfilesDir, "newmod", targetDir, map[string]string{"sub/deep.txt": "x"})
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("XDG_STATE_HOME", t.TempDir())
			tmp := t.TempDir()
			dotfilesDir := filepath.Join(tmp, "dotfiles")
			targetDir := filepath.Join(tmp, "target")
			require.NoError(t, os.MkdirAll(targetDir, 0755))
			setupModule(t, dotfilesDir, "old", targetDir, map[string]string{"old.txt": "old"})

			require.NoError(t, install(dotfilesDir, false, false, false))
			statePath, err := state.StateFilePath(dotfilesDir)
			require.NoError(t, err)
			stateBefore, err := os.ReadFile(statePath)
			require.NoError(t, err)
			require.Contains(t, string(stateBefore), "old.txt")

			tt.breakConfig(t, dotfilesDir, targetDir)

			require.Error(t, install(dotfilesDir, false, false, false))

			link, err := os.Readlink(filepath.Join(targetDir, "old.txt"))
			require.NoError(t, err, "existing link must survive failed install")
			assert.Equal(t, filepath.Join(dotfilesDir, "old", "old.txt"), link)
			stateAfter, err := os.ReadFile(statePath)
			require.NoError(t, err)
			assert.Equal(t, string(stateBefore), string(stateAfter))
		})
	}
}

func TestInstall_DifferentialApply(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	tmp := t.TempDir()
	dotfilesDir := filepath.Join(tmp, "dotfiles")
	targetDir := filepath.Join(tmp, "target")
	require.NoError(t, os.MkdirAll(targetDir, 0755))
	setupModule(t, dotfilesDir, "m", targetDir, map[string]string{"keep.txt": "k", "drop.txt": "d", "gen.dot-tmpl": "v={{.V}}"})
	require.NoError(t, os.WriteFile(filepath.Join(dotfilesDir, "DotRoot"), []byte("vars:\n  V: one\n"), 0644))

	require.NoError(t, install(dotfilesDir, false, false, false))
	keepLink := filepath.Join(dotfilesDir, "m", "keep.txt")
	got, err := os.Readlink(filepath.Join(targetDir, "keep.txt"))
	require.NoError(t, err)
	assert.Equal(t, keepLink, got)

	// Re-install unchanged: generated file (SHA matches state) must not be a conflict, dry-run included.
	require.NoError(t, install(dotfilesDir, true, false, false))
	require.NoError(t, install(dotfilesDir, false, false, false))

	// Drop a file and change a var: stale link removed, generated file regenerated.
	require.NoError(t, os.Remove(filepath.Join(dotfilesDir, "m", "drop.txt")))
	require.NoError(t, os.WriteFile(filepath.Join(dotfilesDir, "DotRoot"), []byte("vars:\n  V: two\n"), 0644))
	require.NoError(t, install(dotfilesDir, false, false, false))

	_, err = os.Lstat(filepath.Join(targetDir, "drop.txt"))
	assert.True(t, os.IsNotExist(err))
	got, err = os.Readlink(filepath.Join(targetDir, "keep.txt"))
	require.NoError(t, err)
	assert.Equal(t, keepLink, got)
	content, err := os.ReadFile(filepath.Join(targetDir, "gen"))
	require.NoError(t, err)
	assert.Equal(t, "v=two", string(content))

	statePath, err := state.StateFilePath(dotfilesDir)
	require.NoError(t, err)
	st, err := os.ReadFile(statePath)
	require.NoError(t, err)
	assert.NotContains(t, string(st), "drop.txt")
	assert.Contains(t, string(st), "keep.txt")
	assert.Contains(t, string(st), "type: generated")
}
