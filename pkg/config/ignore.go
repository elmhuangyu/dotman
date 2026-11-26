package config

import (
	"fmt"
	"path"
	"path/filepath"
	"strings"
)

// splitPattern normalizes an ignore pattern into path segments.
func splitPattern(pattern string) []string {
	pattern = filepath.ToSlash(pattern)
	pattern = strings.TrimPrefix(pattern, "./")
	pattern = strings.Trim(pattern, "/")
	return strings.Split(pattern, "/")
}

// validateIgnorePattern reports whether the glob pattern is well formed.
func validateIgnorePattern(pattern string) error {
	for _, seg := range splitPattern(pattern) {
		if seg == "" {
			return fmt.Errorf("invalid pattern %q: empty path component", pattern)
		}
		if _, err := path.Match(seg, ""); err != nil {
			return fmt.Errorf("invalid pattern %q: %w", pattern, err)
		}
	}
	return nil
}

// IsIgnored reports whether relPath (relative to the module directory) is
// matched by any of the module's ignore patterns. Patterns are globs matched
// against the whole relative path: "*" and "?" never cross a "/", and a "**"
// path component matches zero or more directories. A pattern matching a
// directory also ignores everything beneath it. A pattern without a "/" matches
// at any depth (like .gitignore); a pattern containing "/" is anchored at the
// module root.
func (config *ModuleConfig) IsIgnored(relPath string) bool {
	return IsIgnored(relPath, config.Ignores)
}

// IsIgnored reports whether relPath is matched by any of the glob patterns.
// See ModuleConfig.IsIgnored for the semantics.
func IsIgnored(relPath string, patterns []string) bool {
	relPath = strings.Trim(filepath.ToSlash(filepath.Clean(relPath)), "/")
	if relPath == "" || relPath == "." {
		return false
	}
	segs := strings.Split(relPath, "/")
	for _, p := range patterns {
		pat := splitPattern(p)
		// Like .gitignore, a pattern without a "/" matches at any depth.
		if len(pat) == 1 && pat[0] != "**" {
			pat = append([]string{"**"}, pat...)
		}
		if matchPrefix(pat, segs) {
			return true
		}
	}
	return false
}

// matchPrefix reports whether pat matches path or any leading directory of it.
func matchPrefix(pat, segs []string) bool {
	if len(pat) == 0 {
		return true
	}
	if pat[0] == "**" {
		for k := 0; k <= len(segs); k++ {
			if matchPrefix(pat[1:], segs[k:]) {
				return true
			}
		}
		return false
	}
	if len(segs) == 0 {
		return false
	}
	ok, err := path.Match(pat[0], segs[0])
	if err != nil || !ok {
		return false
	}
	return matchPrefix(pat[1:], segs[1:])
}
