package module

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"testing/quick"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/elmhuangyu/dotman/pkg/config"
	"github.com/elmhuangyu/dotman/pkg/module/filesystem"
	dotmanState "github.com/elmhuangyu/dotman/pkg/state"
)

// TestInstaller_PropertyBasedTests runs property-based tests for edge cases
func TestInstaller_PropertyBasedTests(t *testing.T) {
	// Test that installer handles empty module list gracefully
	t.Run("empty modules list", func(t *testing.T) {
		f := func(req InstallRequest) bool {
			// Ensure modules is empty for this test
			req.Modules = []config.ModuleConfig{}

			// Setup mocks
			mockFileOp := &MockFileOperator{}
			mockTemplateRenderer := &MockTemplateRenderer{}
			mockStateMgr := &MockStateManager{}

			installer := &Installer{
				fileOp:   mockFileOp,
				template: mockTemplateRenderer,
				stateMgr: mockStateMgr,
			}

			result, err := installer.Install(&req)

			// Should succeed with no operations
			return err == nil && result != nil && result.IsSuccess
		}

		require.NoError(t, quick.Check(f, nil))
	})

	// Test that installer handles very long paths
	t.Run("long paths", func(t *testing.T) {
		f := func(n uint16) bool {
			// Map arbitrary input into the valid range 1..1000 so every
			// generated case exercises the installer.
			length := int(n)%1000 + 1

			// Create long path
			longPath := ""
			for i := 0; i < length; i++ {
				longPath += "a"
			}

			req := &InstallRequest{
				Modules: []config.ModuleConfig{
					{
						Dir:       "/source/" + longPath,
						TargetDir: "/target/" + longPath,
						Ignores:   []string{},
					},
				},
				RootVars:    map[string]string{},
				Mkdir:       true,
				Force:       false,
				DotfilesDir: "/test",
			}

			// Setup mocks
			mockFileOp := &MockFileOperator{}
			mockTemplateRenderer := &MockTemplateRenderer{}
			mockStateMgr := &MockStateManager{}

			mockFileOp.EnsureDirectoryFunc = func(path string) error {
				return nil // Always succeed for directory creation
			}
			mockFileOp.FileExistsFunc = func(path string) bool {
				return true
			}
			mockFileOp.IsSymlinkFunc = func(path string) bool {
				return false
			}
			mockFileOp.CreateSymlinkFunc = func(source, target string) error {
				return nil
			}

			mockStateMgr.LoadFunc = func(path string) (*dotmanState.StateFile, error) {
				return dotmanState.NewStateFile(), nil
			}
			mockStateMgr.SaveFunc = func(path string, stateFile *dotmanState.StateFile) error {
				return nil
			}
			mockStateMgr.AddMappingFunc = func(stateFile *dotmanState.StateFile, source, target, fileType string) error {
				return nil
			}

			installer := &Installer{
				fileOp:   mockFileOp,
				template: mockTemplateRenderer,
				stateMgr: mockStateMgr,
			}

			result, err := installer.Install(req)

			// The source dir does not exist (and long components exceed
			// NAME_MAX), so installation must not panic, must not report
			// success, and must return exactly one of result or error.
			if err != nil {
				return result == nil
			}
			return result != nil && !result.IsSuccess
		}

		require.NoError(t, quick.Check(f, nil))
	})

	// Test that installer handles special characters in paths
	t.Run("special characters in paths", func(t *testing.T) {
		f := func(pathChars string) bool {
			// Create a path with special characters
			specialPath := "/tmp/test_" + pathChars + "_module"

			req := &InstallRequest{
				Modules: []config.ModuleConfig{
					{
						Dir:       specialPath,
						TargetDir: "/tmp/target_" + pathChars,
						Ignores:   []string{},
					},
				},
				RootVars:    map[string]string{},
				Mkdir:       true,
				Force:       false,
				DotfilesDir: "/tmp",
			}

			// Setup mocks
			mockFileOp := &MockFileOperator{}
			mockTemplateRenderer := &MockTemplateRenderer{}
			mockStateMgr := &MockStateManager{}

			mockFileOp.EnsureDirectoryFunc = func(path string) error {
				return nil // Always succeed for directory creation
			}
			mockFileOp.FileExistsFunc = func(path string) bool {
				return true
			}
			mockFileOp.IsSymlinkFunc = func(path string) bool {
				return false
			}
			mockFileOp.CreateSymlinkFunc = func(source, target string) error {
				return nil
			}

			mockStateMgr.LoadFunc = func(path string) (*dotmanState.StateFile, error) {
				return dotmanState.NewStateFile(), nil
			}
			mockStateMgr.SaveFunc = func(path string, stateFile *dotmanState.StateFile) error {
				return nil
			}
			mockStateMgr.AddMappingFunc = func(stateFile *dotmanState.StateFile, source, target, fileType string) error {
				return nil
			}

			installer := &Installer{
				fileOp:   mockFileOp,
				template: mockTemplateRenderer,
				stateMgr: mockStateMgr,
			}

			result, err := installer.Install(req)

			// Should handle special characters without panicking
			return err == nil && result != nil
		}

		// Test various special characters
		// All should fail validation (expected behavior)
		testCases := []string{
			"space test",
			"unicode-测试",
			"special!@#$%^&*()",
			"brackets[test]",
			"quotes'test\"",
		}

		for _, chars := range testCases {
			// Should fail validation (return false or error)
			assert.False(t, f(chars), "Expected validation to fail for special characters: %s", chars)
		}
	})
}

// TestUninstaller_PropertyBasedTests runs property-based tests for uninstaller edge cases
func TestUninstaller_PropertyBasedTests(t *testing.T) {
	// Test that uninstaller handles empty state file gracefully
	t.Run("empty state file", func(t *testing.T) {
		f := func(req UninstallRequest) bool {
			// Setup mocks
			mockFileOp := &MockFileOperator{}
			mockStateMgr := &MockStateManager{}

			mockStateMgr.LoadFunc = func(path string) (*dotmanState.StateFile, error) {
				return dotmanState.NewStateFile(), nil // Empty state file
			}

			uninstaller := &Uninstaller{
				fileOp:   mockFileOp,
				stateMgr: mockStateMgr,
			}

			result, err := uninstaller.Uninstall(&req)

			// Should succeed with no operations
			return err == nil && result != nil && result.IsSuccess &&
				len(result.RemovedLinks) == 0 && len(result.RemovedGenerated) == 0
		}

		require.NoError(t, quick.Check(f, nil))
	})

	// Test that uninstaller handles large number of files
	t.Run("large number of files", func(t *testing.T) {
		f := func(n uint8) bool {
			// Map arbitrary input into the valid range 1..100.
			fileCount := int(n)%100 + 1
			return uninstallRealFiles(t, fileCount, 0)
		}

		require.NoError(t, quick.Check(f, &quick.Config{MaxCount: 20}))
	})

	// Test that uninstaller handles mixed file types
	t.Run("mixed file types", func(t *testing.T) {
		f := func(l, g uint8) bool {
			// Map arbitrary input into the valid range 0..50.
			return uninstallRealFiles(t, int(l)%51, int(g)%51)
		}

		require.NoError(t, quick.Check(f, &quick.Config{MaxCount: 20}))
	})
}

// uninstallRealFiles creates linkCount real symlinks and generatedCount real
// generated files in a temp dir, runs the uninstaller (with a mock state
// manager) and reports whether every entry was removed and the files are gone.
// Symlink and generated-file validation hit the real filesystem, so real
// files are required for the properties to be meaningful.
func uninstallRealFiles(t *testing.T, linkCount, generatedCount int) bool {
	dir := t.TempDir()
	stateFile := dotmanState.NewStateFile()
	var targets []string

	for i := 0; i < linkCount; i++ {
		source := filepath.Join(dir, fmt.Sprintf("src%d.txt", i))
		target := filepath.Join(dir, fmt.Sprintf("link%d.txt", i))
		if err := os.WriteFile(source, []byte("x"), 0644); err != nil {
			return false
		}
		if err := os.Symlink(source, target); err != nil {
			return false
		}
		stateFile.AddFileMapping(source, target, dotmanState.TypeLink)
		targets = append(targets, target)
	}
	for i := 0; i < generatedCount; i++ {
		target := filepath.Join(dir, fmt.Sprintf("gen%d", i))
		if err := os.WriteFile(target, []byte("generated"), 0644); err != nil {
			return false
		}
		stateFile.AddFileMapping(filepath.Join(dir, fmt.Sprintf("gen%d.dot-tmpl", i)), target, dotmanState.TypeGenerated)
		targets = append(targets, target)
	}

	mockStateMgr := &MockStateManager{}
	mockStateMgr.LoadFunc = func(path string) (*dotmanState.StateFile, error) {
		return stateFile, nil
	}
	mockStateMgr.RemoveMappingsFunc = func(stateFile *dotmanState.StateFile, targets []string) error {
		return nil
	}
	mockStateMgr.SaveFunc = func(path string, stateFile *dotmanState.StateFile) error {
		return nil
	}

	uninstaller := &Uninstaller{
		fileOp:   filesystem.NewOperator(),
		stateMgr: mockStateMgr,
	}

	result, err := uninstaller.Uninstall(&UninstallRequest{DotfilesDir: dir})
	if err != nil || result == nil || !result.IsSuccess ||
		len(result.RemovedLinks) != linkCount ||
		len(result.RemovedGenerated) != generatedCount {
		return false
	}
	for _, target := range targets {
		if _, err := os.Lstat(target); !os.IsNotExist(err) {
			return false
		}
	}
	return true
}

// TestErrorHandling_PropertyBasedTests tests error handling edge cases
func TestErrorHandling_PropertyBasedTests(t *testing.T) {
	// Test that installer handles various error conditions gracefully
	t.Run("installer error handling", func(t *testing.T) {
		// Test state load error
		t.Run("state load error", func(t *testing.T) {
			req := &InstallRequest{
				Modules: []config.ModuleConfig{
					{
						Dir:       "/test/module",
						TargetDir: "/test/target",
						Ignores:   []string{},
					},
				},
				RootVars:    map[string]string{},
				Mkdir:       true,
				Force:       false,
				DotfilesDir: "/test",
			}

			// Setup mocks
			mockFileOp := &MockFileOperator{}
			mockTemplateRenderer := &MockTemplateRenderer{}
			mockStateMgr := &MockStateManager{}

			mockStateMgr.LoadFunc = func(path string) (*dotmanState.StateFile, error) {
				return nil, errors.New("state file corrupted")
			}

			installer := &Installer{
				fileOp:   mockFileOp,
				template: mockTemplateRenderer,
				stateMgr: mockStateMgr,
			}

			result, err := installer.Install(req)

			// Should handle error gracefully
			assert.Error(t, err)
			assert.Nil(t, result)
		})

		// Test template render error
		t.Run("template render error", func(t *testing.T) {
			tempDir := t.TempDir()

			req := &InstallRequest{
				Modules: []config.ModuleConfig{
					{
						Dir:       tempDir + "/module",
						TargetDir: tempDir + "/target",
						Ignores:   []string{},
					},
				},
				RootVars:    map[string]string{},
				Mkdir:       true,
				Force:       false,
				DotfilesDir: tempDir,
			}

			// Create module directory and template file
			require.NoError(t, os.MkdirAll(tempDir+"/module", 0755))
			templateContent := "Hello {{.USER}}"
			require.NoError(t, os.WriteFile(tempDir+"/module/config.dot-tmpl", []byte(templateContent), 0644))

			// Setup mocks
			mockFileOp := &MockFileOperator{}
			mockTemplateRenderer := &MockTemplateRenderer{}
			mockStateMgr := &MockStateManager{}

			mockStateMgr.LoadFunc = func(path string) (*dotmanState.StateFile, error) {
				return dotmanState.NewStateFile(), nil
			}
			mockTemplateRenderer.RenderFunc = func(templatePath string, vars map[string]string) ([]byte, error) {
				return nil, errors.New("template syntax error")
			}
			mockFileOp.FileExistsFunc = func(path string) bool {
				return true
			}
			mockFileOp.EnsureDirectoryFunc = func(path string) error {
				return os.MkdirAll(path, 0755)
			}

			installer := &Installer{
				fileOp:   mockFileOp,
				template: mockTemplateRenderer,
				stateMgr: mockStateMgr,
			}

			result, err := installer.Install(req)

			// Should handle error gracefully
			assert.NoError(t, err)
			assert.NotNil(t, result)
			assert.False(t, result.IsSuccess)
			assert.NotEmpty(t, result.Errors)
		})
	})

	// Test that uninstaller handles various error conditions gracefully
	t.Run("uninstaller error handling", func(t *testing.T) {
		f := func(errorType string) bool {
			var req *UninstallRequest

			switch errorType {
			case "state_load_error":
				req = &UninstallRequest{
					DotfilesDir: "/test",
				}

				// Setup mocks
				mockFileOp := &MockFileOperator{}
				mockStateMgr := &MockStateManager{}

				mockStateMgr.LoadFunc = func(path string) (*dotmanState.StateFile, error) {
					return nil, errors.New("state file corrupted")
				}

				uninstaller := &Uninstaller{
					fileOp:   mockFileOp,
					stateMgr: mockStateMgr,
				}

				result, err := uninstaller.Uninstall(req)

				// Should handle error gracefully
				return err != nil && result == nil

			case "empty_state":
				req = &UninstallRequest{
					DotfilesDir: "/test",
				}

				// Setup mocks
				mockFileOp := &MockFileOperator{}
				mockStateMgr := &MockStateManager{}

				mockStateMgr.LoadFunc = func(path string) (*dotmanState.StateFile, error) {
					return dotmanState.NewStateFile(), nil
				}

				uninstaller := &Uninstaller{
					fileOp:   mockFileOp,
					stateMgr: mockStateMgr,
				}

				result, err := uninstaller.Uninstall(req)

				// Should handle empty state gracefully
				return err == nil && result != nil && result.IsSuccess

			default:
				return false
			}
		}

		// Test various error types
		errorTypes := []string{
			"state_load_error",
			"empty_state",
		}

		for _, errorType := range errorTypes {
			assert.True(t, f(errorType), "Failed to handle error type: %s", errorType)
		}
	})
}
