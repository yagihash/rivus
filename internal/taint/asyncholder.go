package taint

import "github.com/yagihash/rivus/internal/sg"

// asyncHolder reports whether v is an object of dart:async that takes values in or hands them out (a StreamController, a Stream,
// a Completer) and is not pointer-like in the IR: a load of a field, a top-level variable, a static field or an element of
// a list or a map that holds one is that place itself, and a copy of one (a variable that keeps `dl` or `dl.stream`) is the same object. What a call writes to
// the loaded value (`dl.add(x)`) is written to the place as well, and so is seen by the other loads of it
// (`dl.stream.listen(cb)` in another function) and, for a field, by the callers of the method that wrote it.
func asyncHolder(v *sg.Value) bool {
	switch string(v.Type) {
	case "dart:async#StreamController", "dart:async#Stream", "dart:async#Completer":
		return true
	}
	return false
}
