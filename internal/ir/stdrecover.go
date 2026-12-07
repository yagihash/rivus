package ir

import "strings"

// StdCallRecoversPanic says whether the function of the standard library at symbol (go/types FullName) recovers the
// panic of a method that it calls on what it is given. It is the one table that the call graph (goir/stdcalls.go) and
// the analysis (taint/implicitcalls.go) read, so that they do not disagree. It sits here, not in goir, because the
// analysis does not import the extractor.
//
// fmt recovers: handleMethods (fmt/print.go) defers catchPanic for Format, GoString, Error and String, and prints
// "%!v(PANIC=String method: ...)" instead of passing the panic on. The others do not: errors.Is, As and Unwrap
// (errors/wrap.go, errors.go) call Is, As and Unwrap with no defer; sort.Sort, Stable and IsSorted (sort/sort.go)
// call Len, Less and Swap with no defer. A panic of a method they call comes out of the call, as if the call had
// thrown it. A function that is not in the table of stdRules is not asked about.
func StdCallRecoversPanic(symbol string) bool {
	return strings.HasPrefix(symbol, "fmt.")
}
