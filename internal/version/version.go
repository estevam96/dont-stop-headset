package version

import "strings"

// Version is injected at build time via -ldflags "-X dont-stop-headset/internal/version.Version=...".
var Version = "dev"

// Display returns a normalized human-readable version string (e.g. "v0.1.0" or "dev").
func Display() string {
	v := strings.TrimSpace(Version)
	if v == "" || v == "dev" {
		return "dev"
	}
	return "v" + strings.TrimPrefix(v, "v")
}
