package main

import (
	"runtime"

	"rivuslab/lab"
)

func main() {
	_, file, _, _ := runtime.Caller(lab.SourceInt())
	lab.Sink(file)
}
