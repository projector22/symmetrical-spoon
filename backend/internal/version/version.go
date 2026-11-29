// SPDX-License-Identifier: GPL-3.0-or-later

// Package version exposes build metadata injected at link time with
// -ldflags "-X github.com/projector22/symmetrical-spoon/backend/internal/version.Version=..."
// The values come from the VERSION file and the CI environment, never from
// git at runtime.
package version

// Build metadata. Overridden by the linker in release builds.
var (
	Version = "dev"
	Commit  = "none"
	Date    = "unknown"
)

// Info is the build metadata as a JSON-friendly struct.
type Info struct {
	Version string `json:"version"`
	Commit  string `json:"commit"`
	Date    string `json:"date"`
}

// Get returns the current build metadata.
func Get() Info {
	return Info{Version: Version, Commit: Commit, Date: Date}
}
