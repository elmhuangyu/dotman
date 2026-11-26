package config

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/goccy/go-yaml"
)

// WhenConfig defines conditions under which a module is deployed.
type WhenConfig struct {
	OS       string            `yaml:"os,omitempty"`
	Arch     string            `yaml:"arch,omitempty"`
	Hostname string            `yaml:"hostname,omitempty"`
	Env      map[string]string `yaml:"env,omitempty"`
}

// UnmarshalYAML strictly decodes WhenConfig so typos in condition keys fail fast.
func (w *WhenConfig) UnmarshalYAML(b []byte) error {
	type rawWhenConfig WhenConfig
	var raw rawWhenConfig
	if err := yaml.UnmarshalWithOptions(b, &raw, yaml.DisallowUnknownField()); err != nil {
		return err
	}
	*w = WhenConfig(raw)
	return nil
}

func (w *WhenConfig) validate() error {
	if w == nil {
		return nil
	}
	if w.OS == "" && w.Arch == "" && w.Hostname == "" && len(w.Env) == 0 {
		return fmt.Errorf("when block must specify at least one condition (os, arch, hostname, or env)")
	}
	for k := range w.Env {
		if k == "" {
			return fmt.Errorf("when.env keys cannot be empty")
		}
	}
	return nil
}

// Matches reports whether the current environment satisfies all configured conditions.
func (w *WhenConfig) Matches() (bool, error) {
	if w == nil {
		return true, nil
	}
	if w.OS != "" && w.OS != runtime.GOOS {
		return false, nil
	}
	if w.Arch != "" && w.Arch != runtime.GOARCH {
		return false, nil
	}
	if w.Hostname != "" {
		host, err := os.Hostname()
		if err != nil {
			return false, fmt.Errorf("failed to resolve hostname for when.hostname: %w", err)
		}
		if w.Hostname != host {
			return false, nil
		}
	}
	for k, expected := range w.Env {
		if os.Getenv(k) != expected {
			return false, nil
		}
	}
	return true, nil
}

// ModuleConfig represents the structure of a Dotfile configuration
type ModuleConfig struct {
	Dir       string
	TargetDir string      `yaml:"target_dir"`
	Ignores   []string    `yaml:"ignores"`
	When      *WhenConfig `yaml:"when,omitempty"`
}

// ShouldDeploy reports whether this module should be deployed in the current environment.
func (c *ModuleConfig) ShouldDeploy() (bool, error) {
	return c.When.Matches()
}

// LoadConfig loads and parses a Dotfile configuration from the specified directory
func LoadConfig(moduleDir string) (*ModuleConfig, error) {
	configPath := filepath.Join(moduleDir, "Dotfile")

	// Check if config file exists
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return nil, nil // No config file is not an error
	}

	// Read the config file
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file %s: %w", configPath, err)
	}

	// Parse YAML
	var config ModuleConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config file %s: %w", configPath, err)
	}

	// Validate config
	if err := config.validate(); err != nil {
		return nil, fmt.Errorf("invalid config in %s: %w", configPath, err)
	}

	config.Dir = moduleDir

	return &config, nil
}

// validate validates the configuration structure and values
func (config *ModuleConfig) validate() error {
	if config.TargetDir == "" {
		return fmt.Errorf("target_dir field is required")
	}

	// Expand a leading ~, $HOME or ${HOME} path component
	if needsHome(config.TargetDir) {
		home, err := os.UserHomeDir()
		if err != nil {
			return fmt.Errorf("failed to get home directory: %w", err)
		}
		config.TargetDir = expandHome(config.TargetDir, home)
	}

	// Accept a trailing slash
	if len(config.TargetDir) > 1 {
		config.TargetDir = strings.TrimRight(config.TargetDir, "/")
		if config.TargetDir == "" {
			config.TargetDir = "/"
		}
	}

	// target_dir must be an absolute path
	if !filepath.IsAbs(config.TargetDir) {
		return fmt.Errorf("target_dir must be an absolute path")
	}

	// For absolute paths, ensure they're properly formatted
	if filepath.Clean(config.TargetDir) != config.TargetDir {
		return fmt.Errorf("target_dir contains invalid path components")
	}

	// Validate ignores list - ensure no empty strings
	for i, ignore := range config.Ignores {
		if ignore == "" {
			return fmt.Errorf("ignores[%d] cannot be empty", i)
		}
		if err := validateIgnorePattern(ignore); err != nil {
			return fmt.Errorf("ignores[%d]: %w", i, err)
		}
	}

	if err := config.When.validate(); err != nil {
		return err
	}

	return nil
}
