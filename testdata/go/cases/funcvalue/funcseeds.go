package funcvalue

import "example.com/cases/lib"

// Functions in a list that a callee is given: funcSeedsOf (funcspec.go) reads the function values above the place
// of a parameter too, and it does so for Dart only; a Go function is analysed once, and the callee of the call
// through the list is found from the call graph, as for any function value.

func runFirst(fs []func(string) string, s string) string { return fs[0](s) }

func ThroughList() {
	x := lib.Source()                                // @source(list)
	lib.Sink(runFirst([]func(string) string{id}, x)) // @sink(list)
}
