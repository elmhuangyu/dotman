package cmd

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUnknownFlagErrorsAreNotPrintedByCobra(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{"root", []string{"--bogus"}},
		{"install", []string{"install", "--bogus"}},
		{"uninstall", []string{"uninstall", "--bogus"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isolateHome(t)
			out, errOut, err := runRoot(t, tt.args...)
			require.Error(t, err)
			assert.Contains(t, err.Error(), "unknown flag")
			assert.Empty(t, out)
			assert.Empty(t, errOut)
		})
	}
}
