package main

import (
	"text/template"

	"rivuslab/lab"
)

func main() {
	lab.SinkXSS(template.JSEscaper(lab.Source()))
}
