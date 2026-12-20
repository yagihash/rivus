package main

import (
	"html/template"

	"rivuslab/lab"
)

func main() {
	e := template.JSEscaper(lab.Source())
	lab.SinkXSS("<a href=\"" + e + "\">")
}
