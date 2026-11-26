package cmd

import "runtime/debug"

// Version is the dotman version. It can be set at build time with
// -ldflags "-X github.com/elmhuangyu/dotman/cmd.Version=1.2.3".
// When empty, it is derived from the module build info.
var Version = ""

// resolveVersion returns v if set, else the main module version from info,
// else "dev".
func resolveVersion(v string, info *debug.BuildInfo, ok bool) string {
	if v != "" {
		return v
	}
	if ok && info != nil && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return "dev"
}

func currentVersion() string {
	info, ok := debug.ReadBuildInfo()
	return resolveVersion(Version, info, ok)
}
