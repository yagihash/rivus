// Package absorbchar (-char-taint): the summary of a function has, in one result, a whole of a parameter that is not a
// character (fmt.Sprint) and a part that is one (b.L[0]). Only the part enters a number, so the whole does not stand for it.
// The function calls itself, so that it is solved twice; CharPartInline does the same in the caller.
package absorbchar

import (
	"fmt"

	"example.com/cases/lib"
)

var again bool

type box struct{ L string }

func charPart(b box) []any {
	if again {
		return charPart(b)
	}
	var r []any
	r = append(r, fmt.Sprint(b))
	return append(r, b.L[0])
}

func CharPart() {
	b := box{L: lib.Source()} // @source(char)
	c := charPart(b)[1].(byte)
	lib.SinkBytes([]byte{c}) // @sink(char)
}

func CharPartInline() {
	b := box{L: lib.Source()} // @source(charinline)
	var r []any
	r = append(r, fmt.Sprint(b))
	r = append(r, b.L[0])
	lib.SinkBytes([]byte{r[1].(byte)}) // @sink(charinline)
}
