package main

import (
	"unicode"

	"rivuslab/lab"
)

func main() {
	var out []rune
	for _, c := range lab.Source() {
		out = append(out, unicode.ToUpper(c))
	}
	lab.Sink(string(out))
}
