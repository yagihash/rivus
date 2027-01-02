// A search through a function value (keyindex.go): the slice that is searched and the key are the operands at the places of
// its parameters. Read one off, they are the slice `a` and the key "x", and the element of b that is written is not found.

package valuecalloperands

import "example.com/cases/lib"

type elem struct{ tag, v string }

func find(a, b []elem, other, tag string) int {
	for i := 0; i < len(b); i++ {
		if b[i].tag == tag {
			return i
		}
	}
	return -1
}

func Search() {
	f := find
	a := []elem{{tag: "x"}, {tag: "y"}}
	a[f(a, a, "x", "y")].v = lib.Source() // @source(search)
	lib.Sink(a[find(a, a, "x", "y")].v)   // @sink(search)
}
