// A program: nothing outside it sets the exported fields of its types, so a switch that no store turns on keeps its side
// from every sink, and one that a store turns on does not.
package main

import "example.com/cases/lib"

type Options struct{ Verbose, Alert bool }

func report(o Options, s, t string) {
	if o.Verbose {
		lib.Sink(s)
	}
	if o.Alert {
		lib.Sink(t) // @sink(alert)
	}
}

// Event is made by reflection for a handler that is given as a value: found.
type Event struct{ Debug bool }

func run(e Event, s string) {
	if e.Debug {
		lib.Sink(s) // @sink(handler)
	}
}

func handle(e Event) { run(e, lib.Source()) } // @source(handler)

// Args is made by reflection for a method of an object that is given as a value: found.
type Args struct{ Debug bool }

type Svc struct{}

func (Svc) Do(a *Args) { do(a, lib.Source()) } // @source(method)

func do(a *Args, s string) {
	if a.Debug {
		lib.Sink(s) // @sink(method)
	}
}

// start stands for a framework that calls what it is given by reflection.
func start(h any) {}

func main() {
	start(handle)
	start(Svc{})
	report(Options{Verbose: false}, lib.Source(), "")
	report(Options{Alert: true}, "", lib.Source()) // @source(alert)
}
