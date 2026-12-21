// Package errs is errors.As on a type whose fields are not all tainted. When the error that goes in is of the target's type,
// errors.As stores it as it is, so a method that reads only the clean field is not a finding. When it looks through Unwrap
// (a wrapper goes in) what it stores is a part of the argument, and the whole argument is carried.
package errs

import (
	"errors"
	"os/exec"
)

func Source() string { return "x" }

func Run(s string) { _ = exec.Command(s) }

type Err struct {
	Tag   string
	Value string
}

func (e *Err) Error() string { return e.Tag }

func (e *Err) Detail() string { return e.Value }

type Wrap struct{ inner error }

func (w *Wrap) Error() string { return "wrap" }

func (w *Wrap) Unwrap() error { return w.inner }

func list() []*Err { return []*Err{{Tag: "static", Value: Source()}} }

func ReadsTainted() {
	for _, e := range list() {
		var t *Err
		if errors.As(e, &t) {
			Run(t.Detail())
		}
	}
}

func ReadsClean() {
	for _, e := range list() {
		var t *Err
		if errors.As(e, &t) {
			Run(t.Error())
		}
	}
}

func ThroughWrapper() {
	w := &Wrap{inner: list()[0]}
	var t *Err
	if errors.As(w, &t) {
		Run(t.Detail())
	}
}
