// Package lang names the languages rivus analyses. It is its own package so that ir and constcmp, which ir imports, can
// share one type.
package lang

// Lang is the language a function is written in. It is a type so that a misspelt name cannot be compared.
type Lang string

const (
	Go   Lang = "go"
	Dart Lang = "dart"
	Rust Lang = "rust"
)
