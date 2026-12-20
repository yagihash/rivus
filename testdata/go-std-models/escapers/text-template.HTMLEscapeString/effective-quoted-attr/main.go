package main

import (
	"text/template"

	"rivuslab/lab"
)

func main() {
	e := template.HTMLEscapeString(lab.Source())
	lab.SinkXSS("<p title=\"" + e + "\">")
}
