// Package foldpipe holds a pipeline built by a fold over a list of decorators: each decorator returns a closure that captures the
// next one, so the closure that the fold returns is reached through any sequence of the decorators' closures. The paths of what
// the closures captured must not grow with every sequence (internal/taint/foldpipe_test.go runs it with a small budget): the
// analysis of the fold finishes, and the flow through the pipeline is found.
package foldpipe

import "example.com/cases/lib"

type Entry struct{ Name string }

type Visit func(e Entry)

type Decorator func(next Visit) Visit

type Out interface{ Audit(s string) }

type out struct{}

func (out) Audit(s string) { lib.Sink(s) } // @sink(fold)

// Build wraps base in the decorators, the first of the list outermost.
func Build(base Visit, ds []Decorator) Visit {
	v := base
	for i := len(ds) - 1; i >= 0; i-- {
		v = ds[i](v)
	}
	return v
}

func Filter() Decorator {
	return func(next Visit) Visit {
		return func(e Entry) {
			if e.Name != "" {
				next(e)
			}
		}
	}
}

func Count(n *int) Decorator {
	return func(next Visit) Visit {
		return func(e Entry) {
			*n++
			next(e)
		}
	}
}

func Gate(skip string) Decorator {
	return func(next Visit) Visit {
		return func(e Entry) {
			if e.Name != skip {
				next(e)
			}
		}
	}
}

func Tag(prefix string) Decorator {
	return func(next Visit) Visit {
		return func(e Entry) {
			e.Name = prefix + e.Name
			next(e)
		}
	}
}

// Label writes the label and the name of each entry to the audit line.
func Label(o Out, label string) Decorator {
	return func(next Visit) Visit {
		return func(e Entry) {
			o.Audit(label + ":" + e.Name)
			next(e)
		}
	}
}

func Walk(es []Entry, v Visit) {
	for _, e := range es {
		v(e)
	}
}

// Run builds three pipelines of the same decorators; the label of the first is the source.
func Run() {
	var o Out = out{}
	n := 0
	base := func(e Entry) {}
	es := []Entry{{Name: "a"}}
	v1 := Build(base, []Decorator{Filter(), Count(&n), Gate("zz"), Tag("t"), Label(o, lib.Source())}) // @source(fold)
	v2 := Build(base, []Decorator{Filter(), Count(&n), Gate("zz"), Tag("t"), Label(o, "fixed")})
	v3 := Build(base, []Decorator{Tag("t"), Gate("zz"), Count(&n), Filter()})
	Walk(es, v1)
	Walk(es, v2)
	Walk(es, v3)
}
