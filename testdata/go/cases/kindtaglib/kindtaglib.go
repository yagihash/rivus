// Package kindtaglib is a library (no main): code that uses it may write an exported field, so a kind field that is exported
// tells no values apart (internal/taint/kindtag.go). A function whose name ends in F has a flow that must be found.
package kindtaglib

import "example.com/cases/lib"

type Frame struct {
	Kind int
	T    string
}

// the caller's function may change the kind
func CallbackF(change func(*Frame)) {
	c := make(chan Frame, 2)
	c <- Frame{Kind: 1, T: lib.Source()}
	f := <-c
	change(&f)
	c <- f
	g := <-c
	switch g.Kind {
	case 1:
	case 2:
		lib.Sink(g.T)
	}
}
