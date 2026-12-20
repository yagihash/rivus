package main

import (
	"rivuslab/lab"
)

func main() {
	c, _, _ := lab.SourceBufReader().ReadRune()
	lab.SinkAny(c)
}
