package main

import (
	"html/template"

	"rivuslab/lab"
)

func main() {
	lab.SinkXSS(template.JSEscaper(lab.Source()))
}
