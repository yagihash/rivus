// The program beside the library: nothing can import it.
package main

import (
	"net/http"
	"os/exec"

	"example.com/outward"
)

type Options struct{ Raw bool }

type Level struct{ raw bool }

func NewLevel(raw bool) *Level { return &Level{raw: raw} }

func Field(o *Options, s string) {
	if o.Raw {
		exec.Command("sh", "-c", s).Run() // unreached: a field of a program
	}
}

func Constructed(o *Level, s string) {
	if o.raw {
		exec.Command("sh", "-c", s).Run() // unreached: a constructor of a program
	}
}

func main() {
	r := &http.Request{}
	outward.Default(r)
	Field(&Options{}, r.FormValue("q"))
	Constructed(NewLevel(false), r.FormValue("q"))
}
