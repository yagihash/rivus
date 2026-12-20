package main

import (
	"unicode/utf8"

	"rivuslab/lab"
)

func main() {
	b := make([]byte, 4)
	utf8.EncodeRune(b, []rune(lab.Source())[0])
	lab.SinkBytes(b)
}
