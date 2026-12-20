package main

import (
	"regexp"

	"rivuslab/lab"
)

func main() {
	_, err := regexp.MatchString(lab.Source(), "a")
	lab.Sink(err.Error())
}
