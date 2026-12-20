package main

import (
	"log"

	"rivuslab/lab"
)

func main() {
	b := []byte("x")
	if lab.Cond() {
		log.Fatalln(lab.Source(), b)
	}
	lab.SinkBytes(b)
}
