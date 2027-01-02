// Package reach reaches a function by each way that is not a plain call.
package reach

import "fmt"

func leaf(s string) string { return s }

func apply(f func(string) string, s string) string { return f(s) }

// Value reaches leaf as a function value that it hands on.
func Value(s string) string { return apply(leaf, s) }

// Closure reaches leaf through a closure that it makes.
func Closure(s string) func() string {
	return func() string { return leaf(s) }
}

type named string

func (n named) String() string { return leaf(string(n)) }

// Printed reaches leaf through the method that fmt calls on what it is given.
func Printed(s string) string { return fmt.Sprint(named(s)) }

// Other reaches no leaf.
func Other(s string) string { return s }
