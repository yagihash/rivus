package taint

import (
	"testing"

	"github.com/yagihash/rivus/internal/sg"
)

// In a Dart function the lifting of a cell through a callee goes on past the "*" steps (the object a field holds), with
// and without an explicit -k: the rule does not read dartDeep(). A Go function stops at "*", and both stop at an element
// ("[") and at a step with ":" or ".".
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
		{"go: stops at *", goFn, "/task/*/message/*/body", "/task"},
		{"go: plain fields go on", goFn, "/task/message/body", "/task/message/body"},
		{"go: stops at an element", goFn, "/task/items/[]/x", "/task/items"},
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
