package ir

import "strings"

// Lang is the language a function is written in. It is a type so that a misspelt name cannot be compared.
type Lang string

const (
	LangGo   Lang = "go"
	LangDart Lang = "dart"
	LangRust Lang = "rust"
)

// LangOf tells the language of a function by its ID.
func LangOf(id FuncID) Lang {
	fid := string(id)
	switch {
	case strings.HasPrefix(fid, "package:"), strings.HasPrefix(fid, "file:"), strings.HasPrefix(fid, "dart:"):
		return LangDart
	case strings.Contains(fid, "::"):
		return LangRust
	}
	return LangGo
}
