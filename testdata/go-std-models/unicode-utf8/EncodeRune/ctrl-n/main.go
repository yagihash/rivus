package main

import (
	"unicode/utf8"

	"rivuslab/lab"
)

func main() {
	lab.SinkAny(utf8.EncodeRune(make([]byte, 4), []rune(lab.Source())[0]))
}
