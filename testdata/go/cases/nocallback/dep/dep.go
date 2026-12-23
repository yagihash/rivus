// Package dep stands for libraries that take a function that may be left out (nil). The bodies say nothing: rules.yaml of
// the case does. The package is not among the loaded patterns, so it is a dependency.
package dep

// Scope is what the callback of Send is given.
type Scope struct{ Tag string }

// Option is a named function type.
type Option func(string)

// Send calls scope, when there is one, with a scope of its own.
func Send(m string, scope func(*Scope)) {}

// Map returns what f makes of m, when there is an f.
func Map(m string, f Option) string { return "" }

// Any takes the function as an interface.
func Any(m string, f any) string { return "" }
