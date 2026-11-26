package filesystem

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUniqueBackupPath(t *testing.T) {
	tests := []struct {
		name     string
		existing []string // names created as regular files, "dangling:" prefix creates a dangling symlink
		want     string
	}{
		{name: "no backup yet", want: "f.bak"},
		{name: "bak exists", existing: []string{"f.bak"}, want: "f.bak.1"},
		{name: "several exist", existing: []string{"f.bak", "f.bak.1", "f.bak.2"}, want: "f.bak.3"},
		{name: "dangling bak link occupies the name", existing: []string{"dangling:f.bak"}, want: "f.bak.1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			for _, e := range tt.existing {
				if name, ok := strings.CutPrefix(e, "dangling:"); ok {
					require.NoError(t, os.Symlink(filepath.Join(dir, "missing"), filepath.Join(dir, name)))
				} else {
					require.NoError(t, os.WriteFile(filepath.Join(dir, e), nil, 0644))
				}
			}
			got, err := uniqueBackupPath(filepath.Join(dir, "f"))
			require.NoError(t, err)
			assert.Equal(t, filepath.Join(dir, tt.want), got)
		})
	}
}

func TestUniqueBackupPath_TooMany(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "f")
	require.NoError(t, os.WriteFile(target+".bak", nil, 0644))
	for i := 1; i <= 100; i++ {
		require.NoError(t, os.WriteFile(target+".bak."+strconv.Itoa(i), nil, 0644))
	}
	_, err := uniqueBackupPath(target)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "too many backup files")
}
