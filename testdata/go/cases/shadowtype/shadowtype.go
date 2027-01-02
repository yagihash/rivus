// Package shadowtype: a type that a function declares under the name of a type of the package is another type.
package shadowtype

type pair struct{ a string }

func outer() *pair { return &pair{} }

func local() {
	type pair struct{ b string }
	p := &pair{}
	p.b = "x"
	type alone struct{ c string }
	q := &alone{}
	q.c = "y"
}
