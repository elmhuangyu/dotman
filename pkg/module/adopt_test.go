package module

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	dotmanState "github.com/elmhuangyu/dotman/pkg/state"
)

func TestAdopt(t *testing.T) {
	t.Run("adopts regular file, creates symlink, and updates state", func(t *testing.T) {
		t.Setenv("XDG_STATE_HOME", t.TempDir())
		tmp := t.TempDir()
		dotfilesDir := filepath.Join(tmp, "dotfiles")
		modDir := filepath.Join(dotfilesDir, "bash")
		targetDir := filepath.Join(tmp, "home")
		require.NoError(t, os.MkdirAll(modDir, 0755))
		require.NoError(t, os.MkdirAll(targetDir, 0755))
		require.NoError(t, os.WriteFile(filepath.Join(modDir, "Dotfile"), []byte("target_dir: "+targetDir+"\n"), 0644))

		targetFile := filepath.Join(targetDir, ".bashrc")
		require.NoError(t, os.WriteFile(targetFile, []byte("export FOO=bar\n"), 0640))

		res, err := Adopt(dotfilesDir, "bash", targetFile)
		require.NoError(t, err)
		assert.False(t, res.NoOp)

		expectedDest := filepath.Join(modDir, ".bashrc")
		assert.Equal(t, expectedDest, res.Source)
		assert.Equal(t, targetFile, res.Target)

		// Destination has original content
		content, err := os.ReadFile(expectedDest)
		require.NoError(t, err)
		assert.Equal(t, "export FOO=bar\n", string(content))

		// Target is now a symlink to destination
		link, err := os.Readlink(targetFile)
		require.NoError(t, err)
		assert.Equal(t, expectedDest, link)

		// State file records the link
		statePath, err := dotmanState.StateFilePath(dotfilesDir)
		require.NoError(t, err)
		sf, err := dotmanState.LoadStateFile(statePath)
		require.NoError(t, err)
		require.Len(t, sf.Files, 1)
		assert.Equal(t, expectedDest, sf.Files[0].Source)
		assert.Equal(t, targetFile, sf.Files[0].Target)

		// Adopting the same already-linked file again is a no-op
		res2, err := Adopt(dotfilesDir, "bash", targetFile)
		require.NoError(t, err)
		assert.True(t, res2.NoOp)
	})

	t.Run("error cases", func(t *testing.T) {
		t.Setenv("XDG_STATE_HOME", t.TempDir())
		tmp := t.TempDir()
		dotfilesDir := filepath.Join(tmp, "dotfiles")
		modDir := filepath.Join(dotfilesDir, "app")
		targetDir := filepath.Join(tmp, "home")
		require.NoError(t, os.MkdirAll(modDir, 0755))
		require.NoError(t, os.MkdirAll(targetDir, 0755))
		require.NoError(t, os.WriteFile(filepath.Join(modDir, "Dotfile"), []byte("target_dir: "+targetDir+"\n"), 0644))

		outsideFile := filepath.Join(tmp, "outside.txt")
		require.NoError(t, os.WriteFile(outsideFile, []byte("x"), 0644))

		otherLink := filepath.Join(targetDir, "other.link")
		require.NoError(t, os.Symlink(outsideFile, otherLink))

		existingRepoFile := filepath.Join(modDir, "dup.txt")
		require.NoError(t, os.WriteFile(existingRepoFile, []byte("repo"), 0644))
		dupTarget := filepath.Join(targetDir, "dup.txt")
		require.NoError(t, os.WriteFile(dupTarget, []byte("local"), 0644))

		subDir := filepath.Join(targetDir, "subdir")
		require.NoError(t, os.MkdirAll(subDir, 0755))

		tests := []struct {
			name    string
			module  string
			target  string
			wantErr string
		}{
			{name: "missing target", module: "app", target: filepath.Join(targetDir, "missing"), wantErr: "failed to stat target"},
			{name: "outside target_dir", module: "app", target: outsideFile, wantErr: "not inside module"},
			{name: "symlink to elsewhere", module: "app", target: otherLink, wantErr: "already a symlink"},
			{name: "destination already exists", module: "app", target: dupTarget, wantErr: "already exists in module"},
			{name: "target is directory", module: "app", target: subDir, wantErr: "not a regular file"},
			{name: "missing module Dotfile", module: "nomod", target: dupTarget, wantErr: "does not have a Dotfile"},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				_, err := Adopt(dotfilesDir, tt.module, tt.target)
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantErr)
			})
		}
	})
}
