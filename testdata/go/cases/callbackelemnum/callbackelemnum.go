// Package callbackelemnum is callbackelem for a field that holds a number, which carries a value with -numeric-taint.
package callbackelemnum

import (
	"slices"
	"strconv"

	"example.com/cases/lib"
)

type T struct{ N, M int }

func ContainsFunc() {
	n, _ := strconv.Atoi(lib.Source()) // @source(num)
	s := []T{{N: n}}
	slices.ContainsFunc(s, func(v T) bool {
		lib.Sink(strconv.Itoa(v.N)) // @sink(num)
		lib.Sink(strconv.Itoa(v.M)) // @sink(none)
		return false
	})
}
