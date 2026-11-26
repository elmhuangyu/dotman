package module

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidateFileMapping_RelativeSymlinkResolvedFromLinkDir(t *testing.T) {
	root := t.TempDir()
	srcDir := filepath.Join(root, "src")
	targetDir := filepath.Join(root, "target")
	require.NoError(t, os.MkdirAll(srcDir, 0755))
	require.NoError(t, os.MkdirAll(targetDir, 0755))
	source := filepath.Join(srcDir, "a.txt")
	require.NoError(t, os.WriteFile(source, []byte("x"), 0644))

	target := filepath.Join(targetDir, "a.txt")
	require.NoError(t, os.Symlink("../src/a.txt", target))

	// CWD differs from the link directory, so a CWD-relative resolution would mismatch.
	t.Chdir(t.TempDir())

	op, err := validateFileMappingOwned(source, target, false, nil, nil, nil)
	require.NoError(t, err)
	assert.Equal(t, OperationSkip, op.Type)
}
