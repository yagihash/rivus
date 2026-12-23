package ifacevararg

import (
	"encoding/json"
	"fmt"

	"example.com/cases/lib"
)

// A callee writes through a pointer that it takes out of `...any` (or another container of interfaces): the caller's
// variable is written.

func first(s string, v ...any) { *(v[0].(*string)) = s }

func First() {
	var x, other string
	first(lib.Source(), &x) // @source(first)
	lib.Sink(x)             // @sink(first)
	lib.Sink(other)
}

func each(s string, v ...any) {
	for _, d := range v {
		if p, ok := d.(*string); ok {
			*p = s
		}
	}
}

func Each() {
	var x string
	each(lib.Source(), &x) // @source(each)
	lib.Sink(x)            // @sink(each)
}

func keyed(s string, m map[string]any) { *(m["k"].(*string)) = s }

func Keyed() {
	var x string
	keyed(lib.Source(), map[string]any{"k": &x}) // @source(keyed)
	lib.Sink(x)                                  // @sink(keyed)
}

// wrappers of the models that write through their arguments

func scan(s string, dst ...any) { fmt.Sscanf(s, "%s", dst...) }

func scanTwice(s string, dst ...any) { scan(s, dst...) }

func scanSlice(s string, dst []any) { fmt.Sscanf(s, "%s", dst...) }

func scanOne(s string, dst ...any) { fmt.Sscanf(s, "%s", dst[0]) }

func decodeOne(s string, dst ...any) { json.Unmarshal([]byte(s), dst[0]) }

func Scan() {
	var x, other string
	scan(lib.Source(), &x) // @source(scan)
	lib.Sink(x)            // @sink(scan)
	lib.Sink(other)
}

func ScanTwice() {
	var x string
	scanTwice(lib.Source(), &x) // @source(twice)
	lib.Sink(x)                 // @sink(twice)
}

func ScanSlice() {
	var x string
	scanSlice(lib.Source(), []any{&x}) // @source(slice)
	lib.Sink(x)                        // @sink(slice)
}

func ScanOne() {
	var x string
	scanOne(lib.Source(), &x) // @source(one)
	lib.Sink(x)               // @sink(one)
}

func DecodeOne() {
	var x string
	decodeOne(lib.Source(), &x) // @source(decode)
	lib.Sink(x)                 // @sink(decode)
}

func Appended() {
	var x, other string
	p := []any{}
	p = append(p, &x)
	fmt.Sscanf(lib.Source(), "%s", p...) // @source(appended)
	lib.Sink(x)                          // @sink(appended)
	lib.Sink(other)
}

// the value goes where the first argument points, not where the second does
func OtherPosition() {
	var x, y string
	first(lib.Source(), &x, &y) // @source(position)
	lib.Sink(x)                 // @sink(position)
}
