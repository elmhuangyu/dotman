package filesystem

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOperator_FileExists_DanglingSymlink(t *testing.T) {
	dir := t.TempDir()
	link := filepath.Join(dir, "dangling")
	require.NoError(t, os.Symlink(filepath.Join(dir, "missing"), link))

	op := NewOperator()
	assert.True(t, op.FileExists(link), "a dangling symlink is still an existing path")
	assert.False(t, op.FileExists(filepath.Join(dir, "nothing")))
}

func TestBackupAndReplace_DanglingSymlink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target")
	source := filepath.Join(dir, "source")
	require.NoError(t, os.WriteFile(source, []byte("src"), 0644))
	require.NoError(t, os.Symlink(filepath.Join(dir, "missing"), target))

	op := NewOperator()
	sm := NewSymlinkManager(op)
	bm := NewBackupManager(op)

	backupPath, err := bm.BackupAndReplace(target, func() error {
		return sm.CreateSymlinkWithMkdir(source, target, false)
	})
	require.NoError(t, err)
	assert.Equal(t, target+".bak", backupPath)

	// The old dangling link was moved to the backup and the new link points at source.
	dest, err := os.Readlink(backupPath)
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(dir, "missing"), dest)
	dest, err = os.Readlink(target)
	require.NoError(t, err)
	assert.Equal(t, source, dest)
}
