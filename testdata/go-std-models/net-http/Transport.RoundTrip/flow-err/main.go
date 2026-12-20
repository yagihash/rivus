package main

import (
	"net/http"

	"rivuslab/lab"
)

func main() {
	_, err := (&http.Transport{}).RoundTrip(lab.SourceRequest())
	lab.Sink(err.Error())
}
