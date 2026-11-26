package module

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/elmhuangyu/dotman/pkg/module/filesystem"
	"github.com/elmhuangyu/dotman/pkg/module/template"
)

func TestCreateTemplateFile_PreservesModeAndIsAtomic(t *testing.T) {
	tests := []struct {
		name string
		mode os.FileMode
	}{
		{name: "executable", mode: 0755},
		{name: "regular", mode: 0644},
		{name: "private", mode: 0600},
		{name: "private executable", mode: 0700},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			source := filepath.Join(dir, "script.sh")
			target := filepath.Join(dir, "out", "script.sh")
			require.NoError(t, os.WriteFile(source, []byte("echo {{.name}}\n"), 0644))
			require.NoError(t, os.Chmod(source, tt.mode))

			inst := NewInstaller(filesystem.NewOperator(), template.NewRenderer(), nil)
			require.NoError(t, inst.createTemplateFile(source, target, map[string]string{"name": "hi"}, true))

			info, err := os.Stat(target)
			require.NoError(t, err)
			assert.Equal(t, tt.mode, info.Mode().Perm())

			content, err := os.ReadFile(target)
			require.NoError(t, err)
			assert.Equal(t, "echo hi\n", string(content))

			// No temp files left behind next to the target.
			entries, err := os.ReadDir(filepath.Dir(target))
			require.NoError(t, err)
			assert.Len(t, entries, 1)
		})
	}
}

func TestCreateTemplateFile_OverwriteKeepsOldContentOnFailure(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "bad.tmpl")
	target := filepath.Join(dir, "target")
	require.NoError(t, os.WriteFile(source, []byte("{{.missing"), 0644))
	require.NoError(t, os.WriteFile(target, []byte("old"), 0644))

	inst := NewInstaller(filesystem.NewOperator(), template.NewRenderer(), nil)
	require.Error(t, inst.createTemplateFile(source, target, nil, false))

	content, err := os.ReadFile(target)
	require.NoError(t, err)
	assert.Equal(t, "old", string(content))
}
