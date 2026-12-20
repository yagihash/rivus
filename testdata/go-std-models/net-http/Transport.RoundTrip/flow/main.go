package main

import (
	"net/http"

	"rivuslab/lab"
)

func main() {
	resp, _ := (&http.Transport{}).RoundTrip(lab.SourceRequest())
	lab.SinkAny(resp)
}
