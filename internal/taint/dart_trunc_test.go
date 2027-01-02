package taint

import (
	"testing"

	"github.com/yagihash/rivus/internal/sg"
)

// A Dart function of the project cuts the paths without closure-captured steps one step deeper than -k and does not count
// the "*" steps; a path with a /cap: step, the other languages, the dependencies and an explicit -k are cut as before.
func TestDartDeepTrunc(t *testing.T) {
	dartFn := &sg.Func{ID: "package:app/a.dart#f"}
	depFn := &sg.Func{ID: "package:dep/a.dart#f", Dep: true}
	goFn := &sg.Func{ID: "example.com/app.f"}
	for _, c := range []struct {
		name  string
		fn    *sg.Func
		given bool
		path  string
		want  string
	}{
		{"fld-4 is kept", dartFn, false, "/x/*/x/*/x/*/a", "/x/*/x/*/x/*/a"},
		{"a 5th field is cut", dartFn, false, "/a/*/b/*/c/*/d/*/e", "/a/*/b/*/c/*/d"},
		{"[] counts", dartFn, false, "/a/[]/b/[]/c", "/a/[]/b/[]"},
		{"no /cap: step: kept", dartFn, false, "/a/*/b/*/c", "/a/*/b/*/c"},
		{"a /cap: step: cut as before", dartFn, false, "/cap:x/a/*/b/*/c", "/cap:x/a/*"},
		{"-k given", dartFn, true, "/a/*/b/*/c", "/a/*/b"},
		{"dependency", depFn, false, "/a/*/b/*/c", "/a/*"},
		{"go", goFn, false, "/a/b/c/d/e", "/a/b/c"},
	} {
		s := &state{eng: &Engine{opts: Options{K: 3, KGiven: c.given}}, fn: c.fn}
		s.isGo = c.fn == goFn
		k := 3
		if c.fn.Dep {
			k = 2
		}
		got, _ := s.trunc(unknownRoot, c.path, k)
		if got != c.want {
			t.Errorf("%s: trunc(%q, %d) = %q, want %q", c.name, c.path, k, got, c.want)
		}
	}
}
