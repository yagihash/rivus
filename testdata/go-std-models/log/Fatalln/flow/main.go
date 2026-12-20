package main

import (
	"log"

	"rivuslab/lab"
)

func main() {
	s := lab.Source()
	if lab.Cond() {
		log.Fatalln(s)
	}
	lab.Sink(s)
}
