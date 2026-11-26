package config

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadConfig(t *testing.T) {
	tmpDir := t.TempDir()

	tests := []struct {
		name          string
		configContent string
		setupFunc     func(t *testing.T, dir string) string
		wantConfig    *ModuleConfig
		wantErr       bool
		errContains   string
	}{
		{
			name:          "ValidConfig",
			configContent: `target_dir: "/home/user/.config/nvim"`,
			setupFunc: func(t *testing.T, dir string) string {
				configPath := filepath.Join(dir, "Dotfile")
				err := os.WriteFile(configPath, []byte(`target_dir: "/home/user/.config/nvim"`), 0644)
				require.NoError(t, err)
				return dir
			},
			wantConfig: &ModuleConfig{
				Dir:       filepath.Join(tmpDir, "ValidConfig"),
				TargetDir: "/home/user/.config/nvim",
				Ignores:   nil,
			},
			wantErr: false,
		},
		{
			name:          "NoConfigFile",
			configContent: "",
			setupFunc: func(t *testing.T, dir string) string {
				emptyDir := filepath.Join(dir, "empty")
				err := os.Mkdir(emptyDir, 0755)
				require.NoError(t, err)
				return emptyDir
			},
			wantConfig: nil,
			wantErr:    false,
		},
		{
			name:          "InvalidYAML",
			configContent: `target_dir: "/home/user/.config/nvim`,
			setupFunc: func(t *testing.T, dir string) string {
				configPath := filepath.Join(dir, "Dotfile")
				err := os.WriteFile(configPath, []byte(`target_dir: "/home/user/.config/nvim`), 0644)
				require.NoError(t, err)
				return dir
			},
			wantConfig:  nil,
			wantErr:     true,
			errContains: "failed to parse config file",
		},
		{
			name:          "MissingTargetDir",
			configContent: `other_field: "value"`,
			setupFunc: func(t *testing.T, dir string) string {
				configPath := filepath.Join(dir, "Dotfile")
				err := os.WriteFile(configPath, []byte(`other_field: "value"`), 0644)
				require.NoError(t, err)
				return dir
			},
			wantConfig:  nil,
			wantErr:     true,
			errContains: "target_dir field is required",
		},
		{
			name:          "RelativePathTargetDir",
			configContent: `target_dir: ".config/nvim"`,
			setupFunc: func(t *testing.T, dir string) string {
				configPath := filepath.Join(dir, "Dotfile")
				err := os.WriteFile(configPath, []byte(`target_dir: ".config/nvim"`), 0644)
				require.NoError(t, err)
				return dir
			},
			wantConfig:  nil,
			wantErr:     true,
			errContains: "target_dir must be an absolute path",
		},
		{
			name: "ValidConfigWithIgnores",
			setupFunc: func(t *testing.T, dir string) string {
				configPath := filepath.Join(dir, "Dotfile")
				err := os.WriteFile(configPath, []byte(`target_dir: "/home/user/.config/nvim"
ignores:
  - "*.log"
  - "temp/"
  - ".env"`), 0644)
				require.NoError(t, err)
				return dir
			},
			wantConfig: &ModuleConfig{
				Dir:       filepath.Join(tmpDir, "ValidConfigWithIgnores"),
				TargetDir: "/home/user/.config/nvim",
				Ignores:   []string{"*.log", "temp/", ".env"},
			},
			wantErr: false,
		},
		{
			name: "ValidConfigWithEmptyIgnores",
			setupFunc: func(t *testing.T, dir string) string {
				configPath := filepath.Join(dir, "Dotfile")
				err := os.WriteFile(configPath, []byte(`target_dir: "/home/user/.config/nvim"
ignores: []`), 0644)
				require.NoError(t, err)
				return dir
			},
			wantConfig: &ModuleConfig{
				Dir:       filepath.Join(tmpDir, "ValidConfigWithEmptyIgnores"),
				TargetDir: "/home/user/.config/nvim",
				Ignores:   []string{},
			},
			wantErr: false,
		},
		{
			name: "InvalidIgnoresWithEmptyString",
			setupFunc: func(t *testing.T, dir string) string {
				configPath := filepath.Join(dir, "Dotfile")
				err := os.WriteFile(configPath, []byte(`target_dir: "/home/user/.config/nvim"
ignores:
  - "*.log"
  - ""
  - "temp/"`), 0644)
				require.NoError(t, err)
				return dir
			},
			wantConfig:  nil,
			wantErr:     true,
			errContains: "ignores[1] cannot be empty",
		},
		{
			name: "ValidConfigWithHomeExpansion",
			setupFunc: func(t *testing.T, dir string) string {
				configPath := filepath.Join(dir, "Dotfile")
				err := os.WriteFile(configPath, []byte(`target_dir: "$HOME/.config/nvim"`), 0644)
				require.NoError(t, err)
				return dir
			},
			wantConfig: func() *ModuleConfig {
				home, err := os.UserHomeDir()
				require.NoError(t, err)
				return &ModuleConfig{
					Dir:       filepath.Join(tmpDir, "ValidConfigWithHomeExpansion"),
					TargetDir: filepath.Join(home, ".config", "nvim"),
					Ignores:   nil,
				}
			}(),
			wantErr: false,
		},
		{
			name: "ValidConfigWithHomeOnly",
			setupFunc: func(t *testing.T, dir string) string {
				configPath := filepath.Join(dir, "Dotfile")
				err := os.WriteFile(configPath, []byte(`target_dir: "$HOME"`), 0644)
				require.NoError(t, err)
				return dir
			},
			wantConfig: func() *ModuleConfig {
				home, err := os.UserHomeDir()
				require.NoError(t, err)
				return &ModuleConfig{
					Dir:       filepath.Join(tmpDir, "ValidConfigWithHomeOnly"),
					TargetDir: home,
					Ignores:   nil,
				}
			}(),
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			testDir := filepath.Join(tmpDir, tt.name)
			err := os.Mkdir(testDir, 0755)
			require.NoError(t, err)

			configDir := tt.setupFunc(t, testDir)

			config, err := LoadConfig(configDir)

			if tt.wantErr {
				require.Error(t, err)
				if tt.errContains != "" {
					assert.Contains(t, err.Error(), tt.errContains)
				}
				assert.Nil(t, config)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.wantConfig, config)
			}
		})
	}
}

func TestWhenConfig_ValidationErrors(t *testing.T) {
	tests := []struct {
		name    string
		dotfile string
		wantErr string
	}{
		{
			name:    "empty when block",
			dotfile: "target_dir: /tmp/target\nwhen: {}\n",
			wantErr: "when block must specify at least one condition",
		},
		{
			name:    "unknown field in when",
			dotfile: "target_dir: /tmp/target\nwhen:\n  oss: linux\n",
			wantErr: "unknown field",
		},
		{
			name:    "empty env key in when",
			dotfile: "target_dir: /tmp/target\nwhen:\n  env:\n    \"\": val\n",
			wantErr: "when.env keys cannot be empty",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			require.NoError(t, os.WriteFile(filepath.Join(dir, "Dotfile"), []byte(tt.dotfile), 0644))

			_, err := LoadConfig(dir)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.wantErr)
		})
	}
}

func TestLoadDir_ConditionalWhen(t *testing.T) {
	root := t.TempDir()
	targetDir := t.TempDir()

	// Module that matches current OS and env
	modMatch := filepath.Join(root, "match")
	require.NoError(t, os.MkdirAll(modMatch, 0755))
	require.NoError(t, os.WriteFile(filepath.Join(modMatch, "Dotfile"), []byte(
		"target_dir: "+targetDir+"\nwhen:\n  os: "+runtime.GOOS+"\n  arch: "+runtime.GOARCH+"\n  env:\n    DOTMAN_WHEN_TEST: \"yes\"\n",
	), 0644))

	// Module that does not match OS
	modSkip := filepath.Join(root, "skip")
	require.NoError(t, os.MkdirAll(modSkip, 0755))
	otherOS := "darwin"
	if runtime.GOOS == "darwin" {
		otherOS = "linux"
	}
	require.NoError(t, os.WriteFile(filepath.Join(modSkip, "Dotfile"), []byte(
		"target_dir: "+targetDir+"\nwhen:\n  os: "+otherOS+"\n",
	), 0644))

	t.Setenv("DOTMAN_WHEN_TEST", "yes")
	cfg, err := LoadDir(root)
	require.NoError(t, err)
	require.Len(t, cfg.Modules, 1)
	assert.Equal(t, modMatch, cfg.Modules[0].Dir)
}
