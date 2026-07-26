// Package version holds build-time version metadata for Zutu Engine.
package version

// These variables are overridden via -ldflags at build/release time.
var (
	Version   = "0.1.0"
	Commit    = "none"
	BuildDate = "unknown"
)

// String returns a human-readable version summary.
func String() string {
	return "zutu-engine " + Version + " (commit=" + Commit + ", built=" + BuildDate + ")"
}
