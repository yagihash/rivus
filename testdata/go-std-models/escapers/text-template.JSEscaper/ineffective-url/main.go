package main

import (
	"text/template"

	"rivuslab/lab"
)

func main() {
	e := template.JSEscaper(lab.Source())
	lab.SinkXSS("<a href=\"" + e + "\">")
}
