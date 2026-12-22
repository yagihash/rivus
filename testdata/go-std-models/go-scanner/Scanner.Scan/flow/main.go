package main

import (
	"rivuslab/lab"
)

func main() {
	_, _, lit := lab.SourceGoScanner().Scan()
	lab.Sink(lit)
}
