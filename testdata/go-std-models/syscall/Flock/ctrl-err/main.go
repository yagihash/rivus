package main

import (
	"syscall"

	"rivuslab/lab"
)

func main() {
	err := syscall.Flock(lab.SourceInt(), syscall.LOCK_EX)
	lab.Sink(err.Error())
}
