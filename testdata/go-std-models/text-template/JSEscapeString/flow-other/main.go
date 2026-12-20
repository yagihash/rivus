package main

import (
	"text/template"

	"rivuslab/lab"
)

func main() {
	lab.Sink(template.JSEscapeString(lab.Source()))
}
