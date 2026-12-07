package ir

import "strings"

// LangOf tells the language of a function by its ID: "dart", "rust" or "go".
func LangOf(id FuncID) string {
	fid := string(id)
	switch {
	case strings.HasPrefix(fid, "package:"), strings.HasPrefix(fid, "file:"), strings.HasPrefix(fid, "dart:"):
		return "dart"
	case strings.Contains(fid, "::"):
		return "rust"
	}
	return "go"
}
