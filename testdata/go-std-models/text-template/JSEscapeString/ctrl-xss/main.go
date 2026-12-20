package main

import (
	"text/template"

	"rivuslab/lab"
)

func main() {
	lab.SinkXSS(template.JSEscapeString(lab.Source()))
}
