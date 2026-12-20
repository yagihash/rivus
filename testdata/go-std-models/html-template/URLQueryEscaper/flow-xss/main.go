package main

import (
	"html/template"

	"rivuslab/lab"
)

func main() {
	lab.SinkXSS(template.URLQueryEscaper(lab.Source()))
}
