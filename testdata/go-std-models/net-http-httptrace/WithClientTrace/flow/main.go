package main

import (
	"net/http/httptrace"

	"rivuslab/lab"
)

func main() {
	lab.SinkAny(httptrace.WithClientTrace(lab.SourceContext(), nil))
}
