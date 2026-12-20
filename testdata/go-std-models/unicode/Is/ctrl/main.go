package main

import (
	"unicode"

	"rivuslab/lab"
)

func main() {
	lab.SinkAny(unicode.Is(unicode.Han, []rune(lab.Source())[0]))
}
