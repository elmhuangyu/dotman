package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func loadTarget(t *testing.T, target string) (*ModuleConfig, error) {
	t.Helper()
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "Dotfile"), []byte("target_dir: \""+target+"\"\n"), 0644))
	return LoadConfig(dir)
}

func TestTargetDirHomeExpansion(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	tests := []struct {
		name   string
		target string
		want   string
	}{
		{"Tilde", "~", home},
		{"TildeSlash", "~/", home},
		{"TildePath", "~/.config/nvim", home + "/.config/nvim"},
		{"DollarHome", "$HOME", home},
		{"DollarHomePath", "$HOME/.config", home + "/.config"},
		{"BraceHome", "${HOME}", home},
		{"BraceHomePath", "${HOME}/.config", home + "/.config"},
		{"TrailingSlash", "/etc/foo/", "/etc/foo"},
		{"TrailingSlashHome", "$HOME/.config/", home + "/.config"},
		{"Root", "/", "/"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := loadTarget(t, tt.target)
			require.NoError(t, err)
			assert.Equal(t, tt.want, cfg.TargetDir)
		})
	}
}

func TestTargetDirHomeErrors(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	tests := []struct {
		name   string
		target string
	}{
		{"HomeX", "$HOMEX/foo"},
		{"HomeXBare", "$HOMEX"},
		{"TildeUser", "~root/foo"},
		{"BraceSuffix", "${HOME}x"},
		{"RelativeHome", "a/$HOME"},
		{"DotDot", "/a/../b"},
		{"DoubleSlash", "/a//b"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := loadTarget(t, tt.target)
			require.Error(t, err)
		})
	}
}
