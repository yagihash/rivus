package recheckwalk

import (
	"fmt"
	"runtime"
	"strings"

	"example.com/cases/lib"
)

func RealThroughPropagator() {
	v := lib.Source() // @walk
	lib.Sink(strings.ToUpper(v))
}

func RealThroughCallback() {
	v := lib.Source() // @walk
	runtime.SetFinalizer(&box{v: v}, func(b *box) { lib.Sink(b.v) })
}

type shown struct{}

var kept string

// What the method returns is not in the operand: only the walk of the method finds it.
func (shown) String() string { return kept }

func RealThroughImplicit() {
	kept = lib.Source() // @walk
	lib.Sink(fmt.Sprint(shown{}))
}
