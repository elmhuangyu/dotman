package config

import "strings"

// splitFirst returns the first path component and the remainder (starting
// with "/" or empty).
func splitFirst(p string) (string, string) {
	if i := strings.Index(p, "/"); i >= 0 {
		return p[:i], p[i:]
	}
	return p, ""
}

// needsHome reports whether p starts with a home component.
func needsHome(p string) bool {
	first, _ := splitFirst(p)
	return first == "~" || first == "$HOME" || first == "${HOME}"
}

// expandHome replaces a leading "~", "$HOME" or "${HOME}" path component
// with home. Other occurrences (e.g. "$HOMEX", "~user") are left untouched.
func expandHome(p, home string) string {
	if !needsHome(p) {
		return p
	}
	_, rest := splitFirst(p)
	return strings.TrimRight(home, "/") + rest
}
