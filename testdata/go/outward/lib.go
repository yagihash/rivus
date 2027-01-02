// Package outward is a library with a main beside it (cmd/tool). The switch of every case is off in all the calls the
// module has: a sink marked "found" is reached by code that imports the module, one marked "unreached" by none.
// (internal/taint/outward_test.go)
package outward

import (
	"net/http"
	"os/exec"

	"example.com/outward/internal/run"
)

// Opts is set by its constructor only: its field is private, the constructor is not.
type Opts struct{ raw bool }

func NewOpts(raw bool) *Opts { return &Opts{raw: raw} }

func Run(o *Opts, r *http.Request) { inner(o, r.FormValue("q")) }

func inner(o *Opts, s string) {
	if o.raw {
		exec.Command("sh", "-c", s).Run() // found: a constructor of the library
	}
}

// Public is a struct whose field the user of the library may set.
type Public struct{ Raw bool }

func RunPublic(o *Public, r *http.Request) { public(o, r.FormValue("q")) }

func public(o *Public, s string) {
	if o.Raw {
		exec.Command("sh", "-c", s).Run() // found: a field of the library
	}
}

// Level is set by a constructor that only the package can call.
type Level struct{ raw bool }

func newLevel(raw bool) *Level { return &Level{raw: raw} }

func level(o *Level, s string) {
	if o.raw {
		exec.Command("sh", "-c", s).Run() // unreached: an unexported constructor
	}
}

// Config hands the type of an internal package out.
type Config = run.Config

func Default(r *http.Request) {
	Run(NewOpts(false), r)
	RunPublic(&Public{}, r)
	level(newLevel(false), r.FormValue("q"))
	run.Run(run.NewOpts(false), r.FormValue("q"))
	run.Check(&Config{}, r)
	run.Keep(&run.Own{}, r.FormValue("q"))
}
