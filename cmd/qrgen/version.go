package main

import (
	"fmt"
	"regexp"
	"runtime/debug"
	"strings"
)

// releaseTag matches a published version such as v1.1.3. Pseudo-versions and
// "(devel)" don't match, so local builds keep reporting "dev".
var releaseTag = regexp.MustCompile(`^v\d+\.\d+\.\d+$`)

func init() {
	if info, ok := debug.ReadBuildInfo(); ok {
		version = resolveVersion(version, info.Main.Version)
	}
}

// resolveVersion returns the version set at build time. Binaries built with
// "go install" don't have one, so it falls back to the module version that Go
// records in the binary.
func resolveVersion(ldflagsVersion, moduleVersion string) string {
	if ldflagsVersion == "dev" && releaseTag.MatchString(moduleVersion) {
		return strings.TrimPrefix(moduleVersion, "v")
	}
	return ldflagsVersion
}

// versionLine is the text printed by "qrgen --version". Only release builds
// know their commit and build date.
func versionLine(version, commit, date string) string {
	if commit == "none" {
		return fmt.Sprintf("qrgen %s", version)
	}
	return fmt.Sprintf("qrgen %s (commit: %s, built: %s)", version, commit, date)
}
