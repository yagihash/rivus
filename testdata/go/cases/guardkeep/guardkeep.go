// Package guardkeep returns a source only when a parameter is true: the summary of pick keeps the guard.
package guardkeep

import "example.com/cases/lib"

func get() string { return lib.Source() } // @source(x)

func pick(flag bool) string {
	if flag {
		return get()
	}
	return ""
}

func Caller(flag bool) {
	lib.Sink(pick(flag)) // @sink(x)
}
