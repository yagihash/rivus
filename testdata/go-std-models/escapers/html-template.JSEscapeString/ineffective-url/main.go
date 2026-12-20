package main

import (
	"html/template"

	"rivuslab/lab"
)

func main() {
	e := template.JSEscapeString(lab.Source())
	lab.SinkXSS("<a href=\"" + e + "\">")
}
