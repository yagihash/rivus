package ir

import (
	"strings"

	"github.com/yagihash/rivus/internal/lang"
)

// Lang is the language a function is written in (see package lang).
type Lang = lang.Lang

const (
	LangGo   = lang.Go
	LangDart = lang.Dart
	LangRust = lang.Rust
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
