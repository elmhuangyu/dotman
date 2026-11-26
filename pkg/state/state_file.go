package state

import (
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"syscall"

	"github.com/goccy/go-yaml"

	"github.com/elmhuangyu/dotman/pkg/logger"
)

const (
	// version of the state file, not the program, it used to check complibilty.
	version = "1.0.0"

	TypeLink      = "link"
	TypeGenerated = "generated"
)

type FileMapping struct {
	Source string `yaml:"source"`
	Target string `yaml:"target"`
	Type   string `yaml:"type"`           // link, generated
	SHA1   string `yaml:"sha1,omitempty"` // only for generated file
}

type StateFile struct {
	Version string        `yaml:"version"`
	Files   []FileMapping `yaml:"files"`
}

// LoadStateFile loads the state file from the given path
func LoadStateFile(path string) (*StateFile, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil // State file doesn't exist, return nil
		}
		return nil, fmt.Errorf("failed to read state file: %w", err)
	}

	var stateFile StateFile
	if err := yaml.Unmarshal(data, &stateFile); err != nil {
		return nil, fmt.Errorf("failed to parse state file: %w", err)
	}

	return &stateFile, nil
}

// StateFilePath returns the XDG state file path for a given dotfiles directory.
// Each dotfiles directory gets a distinct subdirectory keyed by a SHA-256 hash
// of its canonical path so multiple dotfiles repositories do not collide.
func StateFilePath(dotfilesDir string) (string, error) {
	baseDir := os.Getenv("XDG_STATE_HOME")
	if baseDir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("failed to resolve home directory for state path: %w", err)
		}
		baseDir = filepath.Join(home, ".local", "state")
	}

	absDir, err := filepath.Abs(dotfilesDir)
	if err != nil {
		return "", fmt.Errorf("failed to resolve dotfiles directory %s: %w", dotfilesDir, err)
	}
	if resolved, err := filepath.EvalSymlinks(absDir); err == nil {
		absDir = resolved
	}

	sum := sha256.Sum256([]byte(absDir))
	key := hex.EncodeToString(sum[:])[:16]
	return filepath.Join(baseDir, "dotman", key, "state.yaml"), nil
}

// ResolveStatePath returns the XDG state file path for dotfilesDir and performs
// a one-time migration from a legacy <dotfilesDir>/state.yaml if present.
func ResolveStatePath(dotfilesDir string) (string, error) {
	newPath, err := StateFilePath(dotfilesDir)
	if err != nil {
		return "", err
	}

	if _, err := os.Stat(newPath); err == nil {
		return newPath, nil
	} else if !os.IsNotExist(err) {
		return "", fmt.Errorf("failed to stat state file %s: %w", newPath, err)
	}

	legacyPath := filepath.Join(dotfilesDir, "state.yaml")
	if _, err := os.Stat(legacyPath); err != nil {
		if os.IsNotExist(err) {
			return newPath, nil
		}
		return "", fmt.Errorf("failed to stat legacy state file %s: %w", legacyPath, err)
	}

	data, err := os.ReadFile(legacyPath)
	if err != nil {
		return "", fmt.Errorf("failed to read legacy state file %s: %w", legacyPath, err)
	}

	if err := writeFileAtomic(newPath, data, 0644); err != nil {
		return "", fmt.Errorf("failed to migrate state file to %s: %w", newPath, err)
	}
	if err := os.Remove(legacyPath); err != nil {
		return "", fmt.Errorf("migrated state file to %s but failed to remove legacy file %s: %w", newPath, legacyPath, err)
	}

	log := logger.GetLogger()
	log.Info().Str("from", legacyPath).Str("to", newPath).Msg("Migrated state file to XDG state directory")
	return newPath, nil
}

// LockStateFile acquires an exclusive advisory lock on <statePath>.lock and
// returns an unlock function.
func LockStateFile(statePath string) (func(), error) {
	dir := filepath.Dir(statePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create state directory for lock: %w", err)
	}

	lockPath := statePath + ".lock"
	f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		return nil, fmt.Errorf("failed to open state lock file %s: %w", lockPath, err)
	}

	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		_ = f.Close()
		return nil, fmt.Errorf("failed to lock state file %s: %w", lockPath, err)
	}

	return func() {
		_ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
		_ = f.Close()
	}, nil
}

func writeFileAtomic(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create state directory: %w", err)
	}

	tmp, err := os.CreateTemp(dir, ".state-*.yaml.tmp")
	if err != nil {
		return fmt.Errorf("failed to create temporary state file: %w", err)
	}
	tempPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tempPath)
		}
	}()

	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("failed to write temporary state file: %w", err)
	}
	if err := tmp.Chmod(perm); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("failed to chmod temporary state file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("failed to close temporary state file: %w", err)
	}

	if err := os.Rename(tempPath, path); err != nil {
		return fmt.Errorf("failed to rename state file: %w", err)
	}
	cleanup = false
	return nil
}

// SaveStateFile saves the state file to the given path atomically
func SaveStateFile(path string, stateFile *StateFile) error {
	// Marshal to YAML
	data, err := yaml.Marshal(stateFile)
	if err != nil {
		return fmt.Errorf("failed to marshal state file: %w", err)
	}

	return writeFileAtomic(path, data, 0644)
}

// NewStateFile creates a new state file with the current version
func NewStateFile() *StateFile {
	return &StateFile{
		Version: version,
		Files:   []FileMapping{},
	}
}

// AddFileMapping adds a file mapping to the state file
func (sf *StateFile) AddFileMapping(source, target, fileType string) {
	// Convert to absolute paths
	absSource, err := filepath.Abs(source)
	if err != nil {
		absSource = source // fallback to original if conversion fails
	}

	absTarget, err := filepath.Abs(target)
	if err != nil {
		absTarget = target // fallback to original if conversion fails
	}

	// Check if mapping already exists
	for _, existing := range sf.Files {
		if existing.Source == absSource && existing.Target == absTarget {
			return // Already exists, don't add duplicate
		}
	}

	mapping := FileMapping{
		Source: absSource,
		Target: absTarget,
		Type:   fileType,
	}

	// Calculate SHA1 for generated files
	if fileType == TypeGenerated {
		if sha1, err := calculateSHA1(absTarget); err != nil {
			// Log warning but continue - SHA1 failure shouldn't break installation
			log := logger.GetLogger()
			log.Warn().Err(err).Str("target", absTarget).Msg("Failed to calculate SHA1")
		} else {
			mapping.SHA1 = sha1
		}
	}

	sf.Files = append(sf.Files, mapping)
}

// AddMapping adds a file mapping to the state file (package-level function)
func AddMapping(stateFile *StateFile, source, target, fileType string) error {
	stateFile.AddFileMapping(source, target, fileType)
	return nil
}

// RemoveMappings removes file mappings from the state file by target paths
func RemoveMappings(stateFile *StateFile, targets []string) error {
	// Create a set of targets to remove for efficient lookup
	targetSet := make(map[string]bool)
	for _, target := range targets {
		// Convert to absolute path for comparison
		absTarget, err := filepath.Abs(target)
		if err != nil {
			absTarget = target // fallback to original if conversion fails
		}
		targetSet[absTarget] = true
	}

	// Filter out mappings that match the targets
	var remainingFiles []FileMapping
	for _, mapping := range stateFile.Files {
		// Convert mapping target to absolute path for comparison
		absMappingTarget, err := filepath.Abs(mapping.Target)
		if err != nil {
			absMappingTarget = mapping.Target // fallback to original if conversion fails
		}

		if !targetSet[absMappingTarget] {
			remainingFiles = append(remainingFiles, mapping)
		}
	}

	stateFile.Files = remainingFiles
	return nil
}

// CalculateSHA1 computes the SHA1 hash of a file's content.
func CalculateSHA1(filePath string) (string, error) {
	return calculateSHA1(filePath)
}

// calculateSHA1 computes the SHA1 hash of a file's content
func calculateSHA1(filePath string) (string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to open file for SHA1 calculation: %w", err)
	}
	defer func() { _ = file.Close() }() // read-only handle

	hasher := sha1.New()
	if _, err := io.Copy(hasher, file); err != nil {
		return "", fmt.Errorf("failed to read file for SHA1 calculation: %w", err)
	}

	hash := hasher.Sum(nil)
	return fmt.Sprintf("%x", hash), nil
}
