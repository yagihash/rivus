package main

import (
	"text/template"

	"rivuslab/lab"
)

func main() {
	lab.Sink(template.JSEscaper(lab.Source()))
}
