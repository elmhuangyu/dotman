package cmd

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func isolateHome(t *testing.T) {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	prev := dirFlag
	dirFlag = ""
	t.Cleanup(func() { dirFlag = prev })
}

func runRoot(t *testing.T, args ...string) (string, string, error) {
	t.Helper()
	var out, errOut bytes.Buffer
	rootCmd.SetOut(&out)
	rootCmd.SetErr(&errOut)
	rootCmd.SetArgs(args)
	t.Cleanup(func() {
		rootCmd.SetOut(nil)
		rootCmd.SetErr(nil)
		rootCmd.SetArgs(nil)
	})
	err := rootCmd.Execute()
	return out.String(), errOut.String(), err
}

func TestNoDotfilesDirNeeded(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{"help", []string{"help"}},
		{"completion", []string{"completion", "bash"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isolateHome(t)
			_, _, err := runRoot(t, tt.args...)
			assert.NoError(t, err)
		})
	}
}

func TestInstallUninstallRequireDotfilesDir(t *testing.T) {
	for _, name := range []string{"install", "uninstall"} {
		t.Run(name, func(t *testing.T) {
			isolateHome(t)
			_, _, err := runRoot(t, name)
			require.Error(t, err)
			assert.Contains(t, err.Error(), "no dotfiles directory")
		})
	}
}
