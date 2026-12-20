package main

import (
	"html/template"

	"rivuslab/lab"
)

func main() {
	e := template.JSEscaper(lab.Source())
	lab.SinkXSS("<script>var s = '" + e + "';</script>")
}
