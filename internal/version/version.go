// Package version exposes build-time version metadata with a safe fallback
// for unversioned local builds.
package version

import "strings"

const defaultVersion = "dev"

// BuildVersion is populated at link time via -ldflags.
var BuildVersion = defaultVersion

// Get returns the trimmed BuildVersion, or "dev" when empty or whitespace-only.
func Get() string {
	v := strings.TrimSpace(BuildVersion)
	if v == "" {
		return defaultVersion
	}
	return v
}
