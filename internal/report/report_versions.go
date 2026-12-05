package report

// GoVersion is the comparison of the go lines of the modules that were read with the Go that this rivus was verified with (minor only).
type GoVersion struct {
	// Target is the go line of the module that was analysed (absent when it has none).
	Target string `json:"target,omitempty"`
	// Verified is the minor of the Go that this rivus was verified with.
	Verified string `json:"verified"`
	// Match is "yes", "newer" or "unknown" (GoYes, GoNewer, GoUnknown).
	Match string `json:"match"`
	// NewestModule and NewestVersion are the module that has the newest go line, and that line, when Match is "newer" (the target itself, when it
	// is the newest).
	NewestModule  string `json:"newest_module,omitempty"`
	NewestVersion string `json:"newest_version,omitempty"`
}

// DartVersion is the comparison of the sdk constraint of the Dart package that was read with the Dart that this rivus was verified with (minor only).
type DartVersion struct {
	// Target is the sdk constraint of the pubspec.yaml of the analysed package, as written (absent when it has none).
	Target string `json:"target,omitempty"`
	// Minimum is the lowest SDK that Target allows, the language version of the package (absent when Target has no lower bound).
	Minimum string `json:"minimum,omitempty"`
	// Verified is the minor of the Dart SDK that the extractor of this rivus was verified with.
	Verified string `json:"verified"`
	// Match is "yes", "newer" or "unknown" (DartYes, DartNewer, DartUnknown).
	Match string `json:"match"`
}
