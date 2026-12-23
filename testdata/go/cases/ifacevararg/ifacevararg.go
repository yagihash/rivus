package ifacevararg

import (
	"database/sql"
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

// the other ways to write through the asserted pointer: a callee, a field, an element of an array

func set(p *string, s string) { *p = s }

func passed(s string, v ...any) { set(v[0].(*string), s) }

func Passed() {
	var x, other string
	passed(lib.Source(), &x) // @source(passed)
	lib.Sink(x)              // @sink(passed)
	lib.Sink(other)
}

type box struct{ v string }

func field(s string, v ...any) { v[0].(*box).v = s }

func Field() {
	var b box
	field(lib.Source(), &b) // @source(field)
	lib.Sink(b.v)           // @sink(field)
}

func array(s string, v ...any) { v[0].(*[2]string)[0] = s }

func Array() {
	var a [2]string
	array(lib.Source(), &a) // @source(array)
	lib.Sink(a[0])          // @sink(array)
}

func decodeAsserted(s string, v ...any) { json.Unmarshal([]byte(s), v[0].(*string)) }

func DecodeAsserted() {
	var x string
	decodeAsserted(lib.Source(), &x) // @source(asserted)
	lib.Sink(x)                      // @sink(asserted)
}

func switched(s string, v ...any) {
	switch p := v[0].(type) {
	case *string:
		*p = s
	}
}

func Switched() {
	var x string
	switched(lib.Source(), &x) // @source(switched)
	lib.Sink(x)                // @sink(switched)
}

// the asserted pointer is merged with another one

func merged(s string, c bool, v ...any) {
	var z string
	p := &z
	if c {
		p = v[0].(*string)
	}
	*p = s
}

func Merged() {
	var x, other string
	merged(lib.Source(), true, &x) // @source(merged)
	lib.Sink(x)                    // @sink(merged)
	lib.Sink(other)
}

// the interface is loaded from a struct field, or from an array

type holder struct{ d any }

func held(s string, h *holder) { *(h.d.(*string)) = s }

func Held() {
	var x string
	held(lib.Source(), &holder{&x}) // @source(held)
	lib.Sink(x)                     // @sink(held)
}

func inArray(s string, a *[2]any) { *(a[0].(*string)) = s }

func InArray() {
	var x string
	inArray(lib.Source(), &[2]any{&x}) // @source(inarray)
	lib.Sink(x)                        // @sink(inarray)
}

// wrappers of a source that fills its arguments

func scanRows(r *sql.Rows, dst ...any) { r.Scan(dst...) } // @source(rows)

func ScanRows(r *sql.Rows) {
	var x, other string
	scanRows(r, &x)
	lib.Sink(x) // @sink(rows)
	lib.Sink(other)
}

func scanRow(r *sql.Rows, dst ...any) { r.Scan(dst[0]) } // @source(row)

func ScanRow(r *sql.Rows) {
	var x string
	scanRow(r, &x)
	lib.Sink(x) // @sink(row)
}
