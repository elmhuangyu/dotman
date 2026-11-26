package cmd

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAdoptCommand(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	tmp := t.TempDir()
	dotfilesDir := filepath.Join(tmp, "dotfiles")
	modDir := filepath.Join(dotfilesDir, "zsh")
	targetDir := filepath.Join(tmp, "home")
	require.NoError(t, os.MkdirAll(modDir, 0755))
	require.NoError(t, os.MkdirAll(targetDir, 0755))
	require.NoError(t, os.WriteFile(filepath.Join(modDir, "Dotfile"), []byte("target_dir: "+targetDir+"\n"), 0644))

	zshrc := filepath.Join(targetDir, ".zshrc")
	require.NoError(t, os.WriteFile(zshrc, []byte("setopt autocd\n"), 0644))

	t.Cleanup(func() {
		dirFlag = ""
		adoptModuleFlag = ""
	})

	rootCmd.SetArgs([]string{"adopt", "--dir", dotfilesDir, "--module", "zsh", zshrc})
	require.NoError(t, rootCmd.Execute())

	link, err := os.Readlink(zshrc)
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(modDir, ".zshrc"), link)
}
