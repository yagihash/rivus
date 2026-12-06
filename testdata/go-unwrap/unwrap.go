// Package unwrap is a call through an interface whose value a standard library function returned (errors.Unwrap): the library body is not
// read, so no type is known to flow into u, and u.Error() has no callee. A tainted error goes in; what Error() returns goes to a sink.
package unwrap

import (
	"errors"
	"fmt"
	"os/exec"
)

func Source() string { return "x" }

func Run(s string) { _ = exec.Command(s) }

func Handle() {
	w := fmt.Errorf("wrap: %w", errors.New(Source()))
	u := errors.Unwrap(w)
	Run(u.Error())
}
