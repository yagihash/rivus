package numrune

import (
	"unicode"

	"example.com/cases/lib"
)

// PerRune reads the text one rune at a time: the rune is a number, so the data stops there.
func PerRune(s string) []byte {
	var out []byte
	for _, r := range s {
		out = append(out, byte(r))
	}
	return out
}

func Use() {
	lib.Sink(string(PerRune(lib.Source())))
}

// validRune checks one character and gives nothing back: the data of the caller does not get out through it.
func validRune(r rune) {
	if !unicode.IsLetter(r) {
		panic("not a letter")
	}
}

// Validate hands each character to a check only: it carries nothing out, so its callers are not told of a character read.
func Validate(s string) {
	for _, r := range s {
		validRune(r)
	}
}

// leakRune gives the character to a sink: what it hands on is not a check.
func leakRune(r rune) {
	lib.Sink(string(r))
}

// Leak hands each character to a function that takes it out: callers are told.
func Leak(s string) {
	for _, r := range s {
		leakRune(r)
	}
}
