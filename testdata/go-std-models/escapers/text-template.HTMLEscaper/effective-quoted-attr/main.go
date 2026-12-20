package main

import (
	"text/template"

	"rivuslab/lab"
)

func main() {
	e := template.HTMLEscaper(lab.Source())
	lab.SinkXSS("<p title=\"" + e + "\">")
}
