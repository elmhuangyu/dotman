package cmd

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetDotfilesDirErrorsWithoutHome(t *testing.T) {
	isolateHome(t)
	t.Setenv("HOME", "")

	dir, err := getDotfilesDir()
	require.Error(t, err)
	assert.Empty(t, dir)
	assert.Contains(t, err.Error(), "home directory")
}
