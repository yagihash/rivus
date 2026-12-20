package main

import (
	"text/template"

	"rivuslab/lab"
)

func main() {
	e := template.JSEscapeString(lab.Source())
	lab.SinkXSS("<a href=\"" + e + "\">")
}
