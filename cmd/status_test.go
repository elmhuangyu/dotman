package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStatusCommand(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	tmp := t.TempDir()
	dotfilesDir := filepath.Join(tmp, "dotfiles")
	moduleDir := filepath.Join(dotfilesDir, "app")
	targetDir := filepath.Join(tmp, "target")
	require.NoError(t, os.MkdirAll(moduleDir, 0755))
	require.NoError(t, os.MkdirAll(targetDir, 0755))

	require.NoError(t, os.WriteFile(filepath.Join(moduleDir, "rc"), []byte("rc"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(moduleDir, "Dotfile"), []byte("target_dir: "+targetDir+"\n"), 0644))

	t.Cleanup(func() {
		dirFlag = ""
	})

	// Before install: unlinked -> non-zero error
	var out bytes.Buffer
	err := runStatus(dotfilesDir, &out)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "drift detected")
	assert.Contains(t, out.String(), "[unlinked]")

	// After install: linked -> exit 0
	require.NoError(t, install(dotfilesDir, false, false, false))
	out.Reset()
	require.NoError(t, runStatus(dotfilesDir, &out))
	assert.Contains(t, out.String(), "[linked  ]")

	// Via rootCmd CLI
	var cliOut bytes.Buffer
	rootCmd.SetOut(&cliOut)
	t.Cleanup(func() { rootCmd.SetOut(nil) })
	rootCmd.SetArgs([]string{"status", "--dir", dotfilesDir})
	require.NoError(t, rootCmd.Execute())
	assert.Contains(t, cliOut.String(), "[linked  ]")
}
