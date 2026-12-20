package main

import (
	"rivuslab/lab"
)

func main() {
	err := lab.SourceForm().RemoveAll()
	lab.Sink(err.Error())
}
