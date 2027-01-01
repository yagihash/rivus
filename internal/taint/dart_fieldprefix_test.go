package taint

import (
	"testing"

	"github.com/yagihash/rivus/internal/sg"
)

// In a Dart function the lifting of a cell through a callee goes on past the "*" steps (the object a field holds), with
// and without an explicit -k: the rule does not read dartDeep(). It stops at an element ("[") and at a step with ":" or ".".
// A Go function goes on through "*" and elements to a field of a list element (an index becomes any element), not to a
// field behind a pointer alone, and stops at ":" and "." too.
func TestDartFieldPrefix(t *testing.T) {
	dartFn := &sg.Func{ID: "package:app/a.dart#f"}
	goFn := &sg.Func{ID: "example.com/app.f"}
	for _, c := range []struct {
		name string
		fn   *sg.Func
		rel  string
		want string
	}{
		{"dart: through two constructors", dartFn, "/task/*/message/*/body", "/task/*/message/*/body"},
		{"dart: ends on a *", dartFn, "/task/*/message/*", "/task/*/message/*"},
		{"dart: stops at an element", dartFn, "/task/*/items/[]/x", "/task/*/items"},
		{"dart: stops at a : step", dartFn, "/task/*/cap:x/y", "/task/*"},
		{"dart: stops at a . step", dartFn, "/task/*/a.b/y", "/task/*"},
		{"go: a field behind pointers alone", goFn, "/task/*/message/*/body", "/task"},
		{"go: a field of an element behind a pointer", goFn, "/task/*/items/[]/x", "/task/*/items/[]/x"},
		{"go: plain fields go on", goFn, "/task/message/body", "/task/message/body"},
		{"go: a field of an element", goFn, "/task/items/[]/x", "/task/items/[]/x"},
		{"go: an index is any element", goFn, "/task/items/[1]/x", "/task/items/[]/x"},
		{"go: no field below the element", goFn, "/task/items/[]", "/task/items"},
		{"go: a pointer to a list", goFn, "/*/[]/x", "/*/[]/x"},
		{"go: another leading *", goFn, "/*/o/x", ""},
		{"go: stops at a : step", goFn, "/task/cap:x/y", "/task"},
		{"go: stops at a . step", goFn, "/task/a.b/y", "/task"},
	} {
		for _, given := range []bool{false, true} {
			s := &state{eng: &Engine{opts: Options{K: 3, KGiven: given}}, fn: c.fn}
			s.isGo = c.fn == goFn
			if got := s.fieldPrefix(c.rel); got != c.want {
				t.Errorf("%s (KGiven=%v): fieldPrefix(%q) = %q, want %q", c.name, given, c.rel, got, c.want)
			}
		}
	}
}
