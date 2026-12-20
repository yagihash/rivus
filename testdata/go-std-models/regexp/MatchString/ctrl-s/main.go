package main

import (
	"regexp"

	"rivuslab/lab"
)

func main() {
	_, err := regexp.MatchString("a", lab.Source())
	lab.Sink(err.Error())
}
