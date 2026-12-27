// Package capnested holds a closure that is read as a value beside a call through it, in a closure that is solved more
// than once (it is in a call cycle): the value of the captured closure does not read what that one captured, so a
// summary must keep both.
package capnested

import (
	"fmt"

	"example.com/cases/lib"
)

func build(v string, n int) func() string {
	leaf := func() string { return v }
	mid := func() string { return fmt.Sprint(leaf) + leaf() }
	return func() string {
		if n > 0 {
			build("", n-1)()
		}
		return mid()
	}
}

func ThroughTheCaptured() {
	x := lib.Source()       // @source(nested)
	lib.Sink(build(x, 1)()) // @sink(nested)
}
