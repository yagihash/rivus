// Package trimreads: the summary of a function that goes down into its parameter has, in one result, a bare whole of the
// parameter, a bare part of it and a part below that one that neither of them reads (the value of a named part), so the
// repeated parts that are dropped must leave the last one. A test reads the summary: the package variables that carry the
// values out of the writers give the caller the same flows by another way, so the findings do not show it.
package trimreads

import "example.com/cases/lib"

var again bool
var n int
var whole, short, long string

// The read of a package variable in a callee has no note of it, so what it reads keeps the shape of what was written.
func deref(p *string) string { return *p }

func setWhole(es lib.PartErrs) {
	var err error = es
	whole = err.Error()
}

func setShort(es lib.PartErrs) { short = es[0].Msg() }

func setLong(es lib.PartErrs) { long = es[0].Value() }

func rec(es lib.PartErrs) string {
	if again {
		return rec(lib.PartErrs{es[0]})
	}
	setWhole(es)
	setShort(es)
	setLong(es)
	if n == 0 {
		return deref(&whole)
	}
	if n == 1 {
		return deref(&short)
	}
	return deref(&long)
}
