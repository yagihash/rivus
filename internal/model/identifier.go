package model

import "unicode"

// IdentifierRune reports whether a name of a model (a method, a field, a parameter of a position) can have r, as its
// first character or after it. It is what Go takes in an identifier.
func IdentifierRune(r rune, first bool) bool {
	return r == '_' || unicode.IsLetter(r) || !first && unicode.IsDigit(r)
}
