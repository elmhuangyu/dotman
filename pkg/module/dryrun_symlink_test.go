package module

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/elmhuangyu/dotman/pkg/config"
)

func TestValidateDirectoryStructure(t *testing.T) {
	root := t.TempDir()
	realRoot, err := filepath.EvalSymlinks(root)
	require.NoError(t, err)

	repo := filepath.Join(realRoot, "repo", "mod")
	realHome := filepath.Join(realRoot, "var", "home")
	require.NoError(t, os.MkdirAll(repo, 0755))
	require.NoError(t, os.MkdirAll(filepath.Join(realHome, "user", ".config"), 0755))
	require.NoError(t, os.Symlink(realHome, filepath.Join(realRoot, "home")))
	require.NoError(t, os.Symlink(repo, filepath.Join(realRoot, "repolink")))
	file := filepath.Join(realRoot, "file")
	require.NoError(t, os.WriteFile(file, []byte("x"), 0644))

	tests := []struct {
		name    string
		dir     string
		mkdir   bool
		wantErr string
	}{
		{name: "ancestor symlink allowed", dir: filepath.Join(realRoot, "home", "user", ".config")},
		{name: "missing child under symlinked ancestor with mkdir", dir: filepath.Join(realRoot, "home", "user", "new", "deep"), mkdir: true},
		{name: "missing target without mkdir", dir: filepath.Join(realRoot, "home", "nope"), wantErr: "does not exist"},
		{name: "symlink into repo rejected", dir: filepath.Join(realRoot, "repolink"), wantErr: "inside the dotfiles"},
		{name: "repo directory itself rejected", dir: repo, wantErr: "inside the dotfiles"},
		{name: "file is not a directory", dir: file, wantErr: "not a directory"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateDirectoryStructure(tt.dir, tt.mkdir, repo)
			if tt.wantErr == "" {
				assert.NoError(t, err)
				return
			}
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.wantErr)
		})
	}
}

func TestValidate_SymlinkedTargetAncestor(t *testing.T) {
	root := t.TempDir()
	realTarget := filepath.Join(root, "real", "target")
	srcDir := filepath.Join(root, "src")
	require.NoError(t, os.MkdirAll(realTarget, 0755))
	require.NoError(t, os.MkdirAll(srcDir, 0755))
	require.NoError(t, os.WriteFile(filepath.Join(srcDir, "f.txt"), []byte("x"), 0644))
	require.NoError(t, os.Symlink(filepath.Join(root, "real"), filepath.Join(root, "alias")))

	result, err := Validate([]config.ModuleConfig{{Dir: srcDir, TargetDir: filepath.Join(root, "alias", "target")}}, nil, false, false)
	require.NoError(t, err)
	assert.True(t, result.IsValid, "errors: %v", result.Errors)
}
