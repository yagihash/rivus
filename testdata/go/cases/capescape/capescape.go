// Package capescape holds closures that leave the function that made them (stored in the field of an argument, in a
// package variable) and are called by another function, where they write a captured variable. The flow must stay: a
// summary that drops the alias of a closure that does not escape must keep the alias of one that does. The control
// closure never leaves its function and only writes a clean value.
package capescape

import "example.com/cases/lib"

type holder struct{ fn func(string) }

// --- stored in the field of an argument ---

func install(h *holder, dst *string) {
	h.fn = func(s string) { *dst = s }
}

func invoke(h *holder, s string) { h.fn(s) }

func Field() {
	var v string
	h := &holder{}
	install(h, &v)
	invoke(h, lib.Source()) // @source(field)
	lib.Sink(v)             // @sink(field)
}

// --- stored in a package variable ---

var stored func(string)

func installGlobal(dst *string) {
	stored = func(s string) { *dst = s }
}

func invokeGlobal(s string) { stored(s) }

func Global() {
	var v string
	installGlobal(&v)
	invokeGlobal(lib.Source()) // @source(global)
	lib.Sink(v)                // @sink(global)
}

// --- stored in a package variable and called in the same function ---

func GlobalSame() {
	var v string
	stored = func(s string) { v = s }
	stored(lib.Source()) // @source(global-same)
	lib.Sink(v)          // @sink(global-same)
}

// --- control: the closure stays in its function and writes a clean value ---

func Local() {
	var v string
	set := func(s string) { v = s }
	set("clean")
	_ = lib.Source()
	lib.Sink(v) // @sink(local)
}
