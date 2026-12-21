// Package errs is errors.As on a type whose fields are not all tainted: the error that errors.As stores keeps the shape of the
// one that went in, so a method that reads only the clean field is not a finding.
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

func fail() error { return &Err{Tag: "static", Value: Source()} }

func ReadsTainted() {
	var e *Err
	if errors.As(fail(), &e) {
		Run(e.Detail())
	}
}

func ReadsClean() {
	var e *Err
	if errors.As(fail(), &e) {
		Run(e.Error())
	}
}
