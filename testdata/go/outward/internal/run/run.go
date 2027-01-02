// Package run is what only the module can import.
package run

import (
	"net/http"
	"os/exec"
)

// Opts is set by its constructor only.
type Opts struct{ raw bool }

func NewOpts(raw bool) *Opts { return &Opts{raw: raw} }

// Run is handed what comes from outside.
func Run(o *Opts, s string) {
	if o.raw {
		exec.Command("sh", "-c", s).Run() // unreached in a whole module: a constructor under internal/
	}
}

// Config is named by the library (an alias): its field is set by the user of the library.
type Config struct{ Raw bool }

func Check(c *Config, r *http.Request) { check(c, r.FormValue("q")) }

func check(c *Config, s string) {
	if c.Raw {
		exec.Command("sh", "-c", s).Run() // found: a field of a type that the library hands out
	}
}

// Own is handed to nothing outside the module: no one else can set its field.
type Own struct{ Raw bool }

func Keep(o *Own, s string) {
	if o.Raw {
		exec.Command("sh", "-c", s).Run() // unreached in a whole module: a field of a type that stays in the module
	}
}
