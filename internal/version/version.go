package version

import "fmt"

// Set via ldflags at release time, e.g.:
//
//	-X github.com/justinwilliams-io/stencil/internal/version.Version=0.1.0
var (
	Version = "0.2.0"
	Commit  = "none"
	Date    = "unknown"
)

// String returns a human-readable version line.
func String() string {
	return fmt.Sprintf("stencil v%s (commit %s, built %s)", Version, Commit, Date)
}

// Short returns just the version number (for cobra --version).
func Short() string {
	return Version
}
