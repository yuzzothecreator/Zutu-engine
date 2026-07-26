// Package version holds build-time version and project identity metadata.
package version

// These variables are overridden via -ldflags at build/release time.
var (
	Version   = "0.1.1"
	Commit    = "none"
	BuildDate = "unknown"

	// Project identity — shown in CLI output and releases.
	Name      = "Zutu Engine"
	Author    = "Yuzzo The Creator"
	Copyright = "Copyright (c) 2026 Yuzzo The Creator"
	Homepage  = "https://github.com/yuzzothecreator/zutu-engine"
)

// String returns a human-readable version summary.
func String() string {
	return Name + " " + Version + " (commit=" + Commit + ", built=" + BuildDate + ")"
}

// Banner returns a short credit line for CLI startup/download output.
func Banner() string {
	return Name + " by " + Author + " · " + Homepage
}

// Full returns version + copyright for `zutu version`.
func Full() string {
	return String() + "\n" + Copyright + "\n" + Homepage
}
