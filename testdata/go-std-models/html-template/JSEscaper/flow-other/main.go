package main

import (
	"html/template"

	"rivuslab/lab"
)

func main() {
	lab.Sink(template.JSEscaper(lab.Source()))
}
