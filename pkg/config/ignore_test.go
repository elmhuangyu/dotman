package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIsIgnored(t *testing.T) {
	tests := []struct {
		name     string
		patterns []string
		path     string
		want     bool
	}{
		{"NoSubstringMatch", []string{"a"}, "banana.txt", false},
		{"NoSubstringMatchDir", []string{"a"}, "dir/a.txt", false},
		{"BasenameAnyDepth", []string{"a.txt"}, "dir/sub/a.txt", true},
		{"ExactFile", []string{"a.txt"}, "a.txt", true},
		{"Star", []string{"*.log"}, "x.log", true},
		{"StarAnyDepth", []string{"*.log"}, "d/x.log", true},
		{"StarNoCrossSlash", []string{"d/*.log"}, "d/e/x.log", false},
		{"Question", []string{"?.txt"}, "a.txt", true},
		{"QuestionTooLong", []string{"?.txt"}, "ab.txt", false},
		{"DoubleStarAnyDepth", []string{"**/*.log"}, "a/b/c.log", true},
		{"DoubleStarZeroDepth", []string{"**/*.log"}, "c.log", true},
		{"DoubleStarMismatch", []string{"**/*.log"}, "a/b/c.txt", false},
		{"DirIgnoresChildren", []string{"build"}, "build/out/x.bin", true},
		{"DirTrailingSlash", []string{"build/"}, "build/x", true},
		{"DirNotSibling", []string{"build"}, "build2/x", false},
		{"GlobDir", []string{"cache*"}, "cache1/x", true},
		{"NestedPattern", []string{"lua/plugins"}, "lua/plugins/a.lua", true},
		{"NestedPatternOtherRoot", []string{"lua/plugins"}, "x/lua/plugins/a.lua", false},
		{"LeadingDotSlash", []string{"./a.txt"}, "a.txt", true},
		{"NoPatterns", nil, "a.txt", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, IsIgnored(filepath.FromSlash(tt.path), tt.patterns))
			c := &ModuleConfig{Ignores: tt.patterns}
			assert.Equal(t, tt.want, c.IsIgnored(filepath.FromSlash(tt.path)))
		})
	}
}

func TestLoadConfigInvalidIgnorePattern(t *testing.T) {
	tests := []struct {
		name    string
		ignores string
	}{
		{"BadBracket", `["[abc"]`},
		{"EmptyComponent", `["a//b"]`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			content := "target_dir: /tmp/x\nignores: " + tt.ignores + "\n"
			require.NoError(t, os.WriteFile(filepath.Join(dir, "Dotfile"), []byte(content), 0644))
			_, err := LoadConfig(dir)
			require.Error(t, err)
			assert.Contains(t, err.Error(), "ignores[0]")
		})
	}
}
