package module

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/elmhuangyu/dotman/pkg/config"
)

func TestValidate_SubdirectoryTargets(t *testing.T) {
	tests := []struct {
		name      string
		mkdir     bool
		wantValid bool
		wantError string
	}{
		{name: "missing target subdirectory without mkdir fails", mkdir: false, wantValid: false, wantError: "target directory does not exist"},
		{name: "missing target subdirectory with mkdir passes", mkdir: true, wantValid: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmp := t.TempDir()
			src := filepath.Join(tmp, "a")
			target := filepath.Join(tmp, "target")
			require.NoError(t, os.MkdirAll(filepath.Join(src, "sub"), 0755))
			require.NoError(t, os.MkdirAll(target, 0755))
			require.NoError(t, os.WriteFile(filepath.Join(src, "1.txt"), []byte("1"), 0644))
			require.NoError(t, os.WriteFile(filepath.Join(src, "sub", "2.txt"), []byte("2"), 0644))

			result, err := Validate([]config.ModuleConfig{{Dir: src, TargetDir: target}}, map[string]string{}, tt.mkdir, false)
			require.NoError(t, err)
			assert.Equal(t, tt.wantValid, result.IsValid)
			if tt.wantError != "" {
				require.NotEmpty(t, result.Errors)
				assert.Contains(t, result.Errors[0], tt.wantError)
			} else {
				assert.Empty(t, result.Errors)
			}
		})
	}
}
